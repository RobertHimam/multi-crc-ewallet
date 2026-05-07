package model

import "github.com/shopspring/decimal"

type CreateWalletRequest struct {
	OwnerID  string `json:"owner_id" binding:"required"`
	Currency string `json:"currency" binding:"required,len=3"`
}

type TopupRequest struct {
	Amount decimal.Decimal `json:"amount" binding:"required"`
}

type PaymentRequest struct {
	Amount decimal.Decimal `json:"amount" binding:"required"`
}

type TransferRequest struct {
	ToWalletID string          `json:"to_wallet_id" binding:"required"`
	Amount     decimal.Decimal `json:"amount" binding:"required"`
}

type PaginationRequest struct {
	Limit  int `form:"limit,default=10"`
	Offset int `form:"offset,default=0"`
}
