package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"bankapi/internal/models"
)

var ErrNotFound = errors.New("not found")

type postgresRepos struct {
	db *sql.DB
}

func NewPostgresRepositories(db *sql.DB) Repositories {
	return Repositories{
		DB:           db,
		Users:        &userRepo{db: db},
		Accounts:     &accountRepo{db: db},
		Cards:        &cardRepo{db: db},
		Transactions: &txRepo{db: db},
		Credits:      &creditRepo{db: db},
	}
}

type userRepo struct{ db *sql.DB }

func (r *userRepo) Create(ctx context.Context, u *models.User) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO users (email, username, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`, u.Email, u.Username, u.PasswordHash).Scan(&u.ID, &u.CreatedAt)
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return r.getOne(ctx, `WHERE email = $1`, email)
}

func (r *userRepo) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	return r.getOne(ctx, `WHERE username = $1`, username)
}

func (r *userRepo) GetByID(ctx context.Context, id int64) (*models.User, error) {
	return r.getOne(ctx, `WHERE id = $1`, id)
}

func (r *userRepo) getOne(ctx context.Context, clause string, arg interface{}) (*models.User, error) {
	u := models.User{}
	err := r.db.QueryRowContext(ctx, `SELECT id, email, username, password_hash, created_at FROM users `+clause, arg).
		Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

type accountRepo struct{ db *sql.DB }

func (r *accountRepo) Create(ctx context.Context, a *models.Account) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO accounts (user_id, currency, balance, status)
		VALUES ($1, $2, $3, COALESCE($4, 'active'))
		RETURNING id, created_at`, a.UserID, a.Currency, a.Balance, a.Status).
		Scan(&a.ID, &a.CreatedAt)
}

func (r *accountRepo) GetByID(ctx context.Context, id int64) (*models.Account, error) {
	a := models.Account{}
	err := r.db.QueryRowContext(ctx, `SELECT id, user_id, currency, balance, status, created_at FROM accounts WHERE id = $1`, id).
		Scan(&a.ID, &a.UserID, &a.Currency, &a.Balance, &a.Status, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &a, err
}

func (r *accountRepo) ListByUser(ctx context.Context, userID int64) ([]models.Account, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, user_id, currency, balance, status, created_at FROM accounts WHERE user_id = $1 ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Currency, &a.Balance, &a.Status, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *accountRepo) AdjustBalanceTx(ctx context.Context, tx *sql.Tx, accountID int64, delta int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET balance = balance + $2 WHERE id = $1`, accountID, delta)
	return err
}

type cardRepo struct{ db *sql.DB }

func (r *cardRepo) Create(ctx context.Context, c *models.Card) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO cards (user_id, account_id, encrypted_number, encrypted_expiry, cvv_hash, number_hmac, expiry_hmac, last4)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at`, c.UserID, c.AccountID, c.EncryptedNumber, c.EncryptedExpiry, c.CVVHash, c.NumberHMAC, c.ExpiryHMAC, c.Last4).
		Scan(&c.ID, &c.CreatedAt)
}

func (r *cardRepo) GetByID(ctx context.Context, id int64) (*models.Card, error) {
	c := models.Card{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, account_id, encrypted_number, encrypted_expiry, cvv_hash, number_hmac, expiry_hmac, last4, created_at
		FROM cards WHERE id = $1`, id).
		Scan(&c.ID, &c.UserID, &c.AccountID, &c.EncryptedNumber, &c.EncryptedExpiry, &c.CVVHash, &c.NumberHMAC, &c.ExpiryHMAC, &c.Last4, &c.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (r *cardRepo) ListByUser(ctx context.Context, userID int64) ([]models.Card, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, account_id, encrypted_number, encrypted_expiry, cvv_hash, number_hmac, expiry_hmac, last4, created_at
		FROM cards WHERE user_id = $1 ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.EncryptedNumber, &c.EncryptedExpiry, &c.CVVHash, &c.NumberHMAC, &c.ExpiryHMAC, &c.Last4, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type txRepo struct{ db *sql.DB }

func (r *txRepo) Create(ctx context.Context, t *models.Transaction) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO transactions (user_id, from_account, to_account, kind, amount, currency, status, comment)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at`, t.UserID, t.FromAccount, t.ToAccount, t.Kind, t.Amount, t.Currency, t.Status, t.Comment).
		Scan(&t.ID, &t.CreatedAt)
}

func (r *txRepo) CreateTx(ctx context.Context, tx *sql.Tx, t *models.Transaction) error {
	return tx.QueryRowContext(ctx, `
		INSERT INTO transactions (user_id, from_account, to_account, kind, amount, currency, status, comment)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at`, t.UserID, t.FromAccount, t.ToAccount, t.Kind, t.Amount, t.Currency, t.Status, t.Comment).
		Scan(&t.ID, &t.CreatedAt)
}

func (r *txRepo) ListByUser(ctx context.Context, userID int64, limit int) ([]models.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, from_account, to_account, kind, amount, currency, status, comment, created_at
		FROM transactions WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.FromAccount, &t.ToAccount, &t.Kind, &t.Amount, &t.Currency, &t.Status, &t.Comment, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

type creditRepo struct{ db *sql.DB }

func (r *creditRepo) Create(ctx context.Context, c *models.Credit) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO credits (user_id, account_id, principal, rate, term_months, monthly_payment, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`, c.UserID, c.AccountID, c.Principal, c.Rate, c.TermMonths, c.MonthlyPayment, c.Status).
		Scan(&c.ID, &c.CreatedAt)
}

func (r *creditRepo) GetByID(ctx context.Context, id int64) (*models.Credit, error) {
	c := models.Credit{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, account_id, principal, rate, term_months, monthly_payment, status, created_at
		FROM credits WHERE id = $1`, id).
		Scan(&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.Rate, &c.TermMonths, &c.MonthlyPayment, &c.Status, &c.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (r *creditRepo) ListByUser(ctx context.Context, userID int64) ([]models.Credit, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, user_id, account_id, principal, rate, term_months, monthly_payment, status, created_at FROM credits WHERE user_id = $1 ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Principal, &c.Rate, &c.TermMonths, &c.MonthlyPayment, &c.Status, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *creditRepo) CreateScheduleBatch(ctx context.Context, items []models.PaymentSchedule) error {
	if len(items) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO payment_schedules (credit_id, due_date, amount, penalty, status) VALUES ($1, $2, $3, $4, $5)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, item := range items {
		if _, err := stmt.ExecContext(ctx, item.CreditID, item.DueDate, item.Amount, item.Penalty, item.Status); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *creditRepo) ListSchedule(ctx context.Context, creditID int64) ([]models.PaymentSchedule, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, credit_id, due_date, amount, penalty, status, paid_at
		FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date ASC`, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PaymentSchedule
	for rows.Next() {
		var p models.PaymentSchedule
		if err := rows.Scan(&p.ID, &p.CreditID, &p.DueDate, &p.Amount, &p.Penalty, &p.Status, &p.PaidAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *creditRepo) OverdueSchedules(ctx context.Context, before time.Time) ([]models.PaymentSchedule, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, credit_id, due_date, amount, penalty, status, paid_at
		FROM payment_schedules
		WHERE status = 'pending' AND due_date < $1`, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PaymentSchedule
	for rows.Next() {
		var p models.PaymentSchedule
		if err := rows.Scan(&p.ID, &p.CreditID, &p.DueDate, &p.Amount, &p.Penalty, &p.Status, &p.PaidAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *creditRepo) MarkSchedulePaidTx(ctx context.Context, tx *sql.Tx, scheduleID int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE payment_schedules SET status = 'paid', paid_at = NOW() WHERE id = $1`, scheduleID)
	return err
}

func TimePtr(t time.Time) *time.Time { return &t }
