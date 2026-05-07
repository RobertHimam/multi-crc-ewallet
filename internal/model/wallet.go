package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type WalletStatus string

const (
	StatusActive    WalletStatus = "ACTIVE"
	StatusSuspended WalletStatus = "SUSPENDED"
)

type Wallet struct {
	ID        uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	OwnerID   string          `gorm:"type:varchar(255);not null;uniqueIndex:idx_owner_currency" json:"owner_id"`
	Currency  string          `gorm:"type:varchar(3);not null;uniqueIndex:idx_owner_currency" json:"currency"`
	Balance   decimal.Decimal `gorm:"type:numeric(20,4);not null;default:0" json:"balance"`
	Status    WalletStatus    `gorm:"type:varchar(20);not null;default:'ACTIVE'" json:"status"`
	CreatedAt time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
}
