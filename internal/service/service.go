package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"

	"bankapi/internal/config"
	"bankapi/internal/integration"
	"bankapi/internal/models"
	"bankapi/internal/repository"
	"bankapi/internal/security"
)

type Services struct {
	Users     *AuthService
	Accounts  *AccountService
	Cards     *CardService
	Credits   *CreditService
	Analytics *AnalyticsService
}

func NewServices(cfg config.Config, repos repository.Repositories, cbr *integration.CBRClient, mailer *integration.Mailer, logger *logrus.Logger) Services {
	base := baseDeps{cfg: cfg, repos: repos, cbr: cbr, mailer: mailer, logger: logger}
	return Services{
		Users:     &AuthService{base: base},
		Accounts:  &AccountService{base: base},
		Cards:     &CardService{base: base},
		Credits:   &CreditService{base: base},
		Analytics: &AnalyticsService{base: base},
	}
}

type baseDeps struct {
	cfg    config.Config
	repos  repository.Repositories
	cbr    *integration.CBRClient
	mailer *integration.Mailer
	logger *logrus.Logger
}

type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

type AuthService struct{ base baseDeps }

func (s *AuthService) Register(ctx context.Context, email, username, password string) (*models.User, error) {
	if !security.ValidateEmail(email) {
		return nil, errors.New("invalid email")
	}
	if len(password) < 8 {
		return nil, errors.New("password too short")
	}
	if _, err := s.base.repos.Users.GetByEmail(ctx, email); err == nil {
		return nil, errors.New("email already exists")
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if _, err := s.base.repos.Users.GetByUsername(ctx, username); err == nil {
		return nil, errors.New("username already exists")
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &models.User{Email: email, Username: username, PasswordHash: hash}
	if err := s.base.repos.Users.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *AuthService) Login(ctx context.Context, login, password string) (string, *models.User, error) {
	u, err := s.base.repos.Users.GetByEmail(ctx, login)
	if err == nil {
		if err := security.CheckPassword(u.PasswordHash, password); err != nil {
			return "", nil, errors.New("invalid credentials")
		}
		return s.issueToken(u.ID)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return "", nil, err
	}
	u, err = s.base.repos.Users.GetByUsername(ctx, login)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", nil, errors.New("invalid credentials")
		}
		return "", nil, err
	}
	if err := security.CheckPassword(u.PasswordHash, password); err != nil {
		return "", nil, errors.New("invalid credentials")
	}
	token, user, err := s.issueToken(u.ID)
	return token, user, err
}

func (s *AuthService) issueToken(userID int64) (string, *models.User, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.base.cfg.JWTSecret))
	if err != nil {
		return "", nil, err
	}
	user, err := s.base.repos.Users.GetByID(context.Background(), userID)
	if err != nil {
		return "", nil, err
	}
	return signed, user, nil
}

type AccountService struct{ base baseDeps }

func (s *AccountService) Create(ctx context.Context, userID int64) (*models.Account, error) {
	a := &models.Account{UserID: userID, Currency: "RUB", Balance: 0, Status: "active"}
	if err := s.base.repos.Accounts.Create(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *AccountService) List(ctx context.Context, userID int64) ([]models.Account, error) {
	return s.base.repos.Accounts.ListByUser(ctx, userID)
}

func (s *AccountService) TopUp(ctx context.Context, userID, accountID, amount int64) (*models.Transaction, error) {
	a, err := s.base.repos.Accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if a.UserID != userID {
		return nil, errors.New("forbidden")
	}
	if amount <= 0 {
		return nil, errors.New("invalid amount")
	}
	txDB, err := s.base.repos.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer txDB.Rollback()
	if err := s.base.repos.Accounts.AdjustBalanceTx(ctx, txDB, accountID, amount); err != nil {
		return nil, err
	}
	tx := &models.Transaction{UserID: userID, ToAccount: &accountID, Kind: "topup", Amount: amount, Currency: "RUB", Status: "done"}
	if err := s.base.repos.Transactions.CreateTx(ctx, txDB, tx); err != nil {
		return nil, err
	}
	if err := txDB.Commit(); err != nil {
		return nil, err
	}
	return tx, nil
}

func (s *AccountService) Transfer(ctx context.Context, userID, fromAccountID, toAccountID, amount int64) error {
	from, err := s.base.repos.Accounts.GetByID(ctx, fromAccountID)
	if err != nil {
		return err
	}
	if from.UserID != userID {
		return errors.New("forbidden")
	}
	if amount <= 0 || from.Balance < amount {
		return errors.New("insufficient funds")
	}
	if _, err := s.base.repos.Accounts.GetByID(ctx, toAccountID); err != nil {
		return err
	}
	tx, err := s.base.repos.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.adjustBalanceTx(ctx, tx, fromAccountID, -amount); err != nil {
		return err
	}
	if err := s.adjustBalanceTx(ctx, tx, toAccountID, amount); err != nil {
		return err
	}
	fromTx := &models.Transaction{UserID: userID, FromAccount: &fromAccountID, ToAccount: &toAccountID, Kind: "transfer", Amount: amount, Currency: "RUB", Status: "done"}
	if err := s.base.repos.Transactions.CreateTx(ctx, tx, fromTx); err != nil {
		return err
	}
	return tx.Commit()
}

type CardService struct{ base baseDeps }

func (s *CardService) Issue(ctx context.Context, userID, accountID int64, cvv string) (*models.Card, error) {
	account, err := s.base.repos.Accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, errors.New("forbidden")
	}
	number, err := security.LuhnGenerate("4", 16)
	if err != nil {
		return nil, err
	}
	expiry := time.Now().AddDate(3, 0, 0).Format("01/06")
	encNum, err := security.EncryptPGP(number, s.base.cfg.PGPKey)
	if err != nil {
		return nil, err
	}
	encExp, err := security.EncryptPGP(expiry, s.base.cfg.PGPKey)
	if err != nil {
		return nil, err
	}
	cvvHash, err := security.CVVHash(cvv)
	if err != nil {
		return nil, err
	}
	card := &models.Card{
		UserID:          userID,
		AccountID:       accountID,
		EncryptedNumber: encNum,
		EncryptedExpiry: encExp,
		CVVHash:         cvvHash,
		NumberHMAC:      security.HMACSHA256(s.base.cfg.HMACSecret, encNum),
		ExpiryHMAC:      security.HMACSHA256(s.base.cfg.HMACSecret, encExp),
		Last4:           number[len(number)-4:],
	}
	if err := s.base.repos.Cards.Create(ctx, card); err != nil {
		return nil, err
	}
	card.NumberPlaintext = number
	card.ExpiryPlaintext = expiry
	return card, nil
}

func (s *CardService) List(ctx context.Context, userID int64) ([]models.Card, error) {
	cards, err := s.base.repos.Cards.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range cards {
		num, err := security.DecryptPGP(cards[i].EncryptedNumber, s.base.cfg.PGPKey)
		if err == nil {
			cards[i].NumberPlaintext = num
		}
		exp, err := security.DecryptPGP(cards[i].EncryptedExpiry, s.base.cfg.PGPKey)
		if err == nil {
			cards[i].ExpiryPlaintext = exp
		}
	}
	return cards, nil
}

type CreditService struct{ base baseDeps }

func (s *CreditService) Create(ctx context.Context, userID, accountID, principal int64, termMonths int) (*models.Credit, error) {
	account, err := s.base.repos.Accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, errors.New("forbidden")
	}
	rate, err := s.base.cbr.KeyRate(ctx)
	if err != nil || rate == 0 {
		rate = 16.0
	}
	monthly := annuityPayment(principal, rate/100.0/12.0, termMonths)
	credit := &models.Credit{
		UserID: userID, AccountID: accountID, Principal: principal, Rate: rate,
		TermMonths: termMonths, MonthlyPayment: monthly, Status: "active",
	}
	if err := s.base.repos.Credits.Create(ctx, credit); err != nil {
		return nil, err
	}
	schedule := make([]models.PaymentSchedule, 0, termMonths)
	for i := 1; i <= termMonths; i++ {
		schedule = append(schedule, models.PaymentSchedule{
			CreditID: credit.ID, DueDate: time.Now().AddDate(0, i, 0), Amount: monthly, Penalty: monthly / 10, Status: "pending",
		})
	}
	if err := s.base.repos.Credits.CreateScheduleBatch(ctx, schedule); err != nil {
		return nil, err
	}
	return credit, nil
}

func (s *CreditService) Schedule(ctx context.Context, userID, creditID int64) ([]models.PaymentSchedule, error) {
	credit, err := s.base.repos.Credits.GetByID(ctx, creditID)
	if err != nil {
		return nil, err
	}
	if credit.UserID != userID {
		return nil, errors.New("forbidden")
	}
	return s.base.repos.Credits.ListSchedule(ctx, creditID)
}

func (s *CreditService) ForecastBalance(ctx context.Context, userID, accountID int64, days int) ([]models.BalanceForecastPoint, error) {
	if days < 0 || days > 365 {
		return nil, errors.New("forecast horizon must be between 0 and 365 days")
	}
	account, err := s.base.repos.Accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, errors.New("forbidden")
	}
	forecast := make([]models.BalanceForecastPoint, 0, days)
	current := account.Balance
	for i := 1; i <= days; i++ {
		forecast = append(forecast, models.BalanceForecastPoint{Day: i, Balance: current})
	}
	return forecast, nil
}

func (s *CreditService) ProcessOverdue(ctx context.Context) error {
	schedules, err := s.base.repos.Credits.OverdueSchedules(ctx, time.Now())
	if err != nil {
		return err
	}
	for _, schedule := range schedules {
		credit, err := s.base.repos.Credits.GetByID(ctx, schedule.CreditID)
		if err != nil {
			continue
		}
		account, err := s.base.repos.Accounts.GetByID(ctx, credit.AccountID)
		if err != nil {
			continue
		}
		tx, err := s.base.repos.DB.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if account.Balance >= schedule.Amount {
			if err := s.base.repos.Accounts.AdjustBalanceTx(ctx, tx, account.ID, -schedule.Amount); err != nil {
				tx.Rollback()
				return err
			}
			if err := s.base.repos.Credits.MarkSchedulePaidTx(ctx, tx, schedule.ID); err != nil {
				tx.Rollback()
				return err
			}
			if err := tx.Commit(); err != nil {
				return err
			}
		} else {
			penalty := schedule.Amount / 10
			if err := s.base.repos.Accounts.AdjustBalanceTx(ctx, tx, account.ID, -penalty); err != nil {
				tx.Rollback()
				return err
			}
			if err := tx.Commit(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *AccountService) adjustBalanceTx(ctx context.Context, tx *sql.Tx, accountID int64, delta int64) error {
	return s.base.repos.Accounts.AdjustBalanceTx(ctx, tx, accountID, delta)
}

type AnalyticsService struct{ base baseDeps }

func (s *AnalyticsService) Get(ctx context.Context, userID int64) (*models.Analytics, error) {
	txs, err := s.base.repos.Transactions.ListByUser(ctx, userID, 500)
	if err != nil {
		return nil, err
	}
	var income, expense int64
	for _, tx := range txs {
		switch tx.Kind {
		case "topup", "salary", "incoming_transfer":
			income += tx.Amount
		default:
			expense += tx.Amount
		}
	}
	return &models.Analytics{
		IncomeMonth: income, ExpenseMonth: expense, CreditBurden: 0,
		PredictedBalance: []models.BalanceForecastPoint{},
	}, nil
}

func annuityPayment(principal int64, monthlyRate float64, months int) int64 {
	if months <= 0 {
		return principal
	}
	if monthlyRate == 0 {
		return int64(math.Ceil(float64(principal) / float64(months)))
	}
	n := float64(months)
	p := float64(principal)
	payment := p * (monthlyRate * math.Pow(1+monthlyRate, n)) / (math.Pow(1+monthlyRate, n) - 1)
	return int64(math.Ceil(payment))
}
