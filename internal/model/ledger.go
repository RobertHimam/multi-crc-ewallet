package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionType string

const (
	TxTypeTopup       TransactionType = "TOPUP"
	TxTypePayment     TransactionType = "PAYMENT"
	TxTypeTransferIn  TransactionType = "TRANSFER_IN"
	TxTypeTransferOut TransactionType = "TRANSFER_OUT"
)

type Ledger struct {
	ID              uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	WalletID        uuid.UUID       `gorm:"type:uuid;not null;index" json:"wallet_id"`
	TransactionType TransactionType `gorm:"type:varchar(20);not null" json:"transaction_type"`
	Amount          decimal.Decimal `gorm:"type:numeric(20,4);not null" json:"amount"`
	Currency        string          `gorm:"type:varchar(3);not null" json:"currency"`
	BalanceAfter    decimal.Decimal `gorm:"type:numeric(20,4);not null" json:"balance_after"`
	ReferenceID     *string         `gorm:"type:varchar(255);index" json:"reference_id,omitempty"`
	IdempotencyKey  *string         `gorm:"type:varchar(255);uniqueIndex" json:"idempotency_key,omitempty"`
	CreatedAt       time.Time       `gorm:"autoCreateTime" json:"created_at"`
}
