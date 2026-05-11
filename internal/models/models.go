package models

import "time"

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Account struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Currency  string    `json:"currency"`
	Balance   int64     `json:"balance"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type Card struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"user_id"`
	AccountID       int64     `json:"account_id"`
	EncryptedNumber []byte    `json:"-"`
	EncryptedExpiry []byte    `json:"-"`
	CVVHash         string    `json:"-"`
	NumberHMAC      []byte    `json:"-"`
	ExpiryHMAC      []byte    `json:"-"`
	Last4           string    `json:"last4"`
	CreatedAt       time.Time `json:"created_at"`
	NumberPlaintext string    `json:"number,omitempty"`
	ExpiryPlaintext string    `json:"expiry,omitempty"`
}

type Transaction struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	FromAccount *int64    `json:"from_account,omitempty"`
	ToAccount   *int64    `json:"to_account,omitempty"`
	Kind        string    `json:"kind"`
	Amount      int64     `json:"amount"`
	Currency    string    `json:"currency"`
	Status      string    `json:"status"`
	Comment     string    `json:"comment,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Credit struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	AccountID      int64     `json:"account_id"`
	Principal      int64     `json:"principal"`
	Rate           float64   `json:"rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment int64     `json:"monthly_payment"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaymentSchedule struct {
	ID       int64      `json:"id"`
	CreditID int64      `json:"credit_id"`
	DueDate  time.Time  `json:"due_date"`
	Amount   int64      `json:"amount"`
	Penalty  int64      `json:"penalty"`
	Status   string     `json:"status"`
	PaidAt   *time.Time `json:"paid_at,omitempty"`
}

type Analytics struct {
	IncomeMonth      int64                  `json:"income_month"`
	ExpenseMonth     int64                  `json:"expense_month"`
	CreditBurden     int64                  `json:"credit_burden"`
	PredictedBalance []BalanceForecastPoint `json:"predicted_balance"`
}

type BalanceForecastPoint struct {
	Day     int   `json:"day"`
	Balance int64 `json:"balance"`
}
