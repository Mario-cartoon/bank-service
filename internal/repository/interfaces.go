package repository

import (
	"context"
	"database/sql"
	"time"

	"bankapi/internal/models"
)

type UserRepository interface {
	Create(ctx context.Context, u *models.User) error
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	GetByID(ctx context.Context, id int64) (*models.User, error)
}

type AccountRepository interface {
	Create(ctx context.Context, a *models.Account) error
	GetByID(ctx context.Context, id int64) (*models.Account, error)
	ListByUser(ctx context.Context, userID int64) ([]models.Account, error)
	AdjustBalanceTx(ctx context.Context, tx *sql.Tx, accountID int64, delta int64) error
}

type CardRepository interface {
	Create(ctx context.Context, c *models.Card) error
	GetByID(ctx context.Context, id int64) (*models.Card, error)
	ListByUser(ctx context.Context, userID int64) ([]models.Card, error)
}

type TransactionRepository interface {
	Create(ctx context.Context, t *models.Transaction) error
	CreateTx(ctx context.Context, tx *sql.Tx, t *models.Transaction) error
	ListByUser(ctx context.Context, userID int64, limit int) ([]models.Transaction, error)
}

type CreditRepository interface {
	Create(ctx context.Context, c *models.Credit) error
	GetByID(ctx context.Context, id int64) (*models.Credit, error)
	ListByUser(ctx context.Context, userID int64) ([]models.Credit, error)
	CreateScheduleBatch(ctx context.Context, items []models.PaymentSchedule) error
	ListSchedule(ctx context.Context, creditID int64) ([]models.PaymentSchedule, error)
	OverdueSchedules(ctx context.Context, before time.Time) ([]models.PaymentSchedule, error)
	MarkSchedulePaidTx(ctx context.Context, tx *sql.Tx, scheduleID int64) error
}

type Repositories struct {
	DB           *sql.DB
	Users        UserRepository
	Accounts     AccountRepository
	Cards        CardRepository
	Transactions TransactionRepository
	Credits      CreditRepository
}
