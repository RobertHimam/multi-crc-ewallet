package repository

import (
	"context"
	"errors"

	"github.com/roberthimam/multi-crc-ewallet/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrDuplicateIdempotencyKey = errors.New("duplicate idempotency key")

type WalletRepository interface {
	CreateWallet(ctx context.Context, wallet *model.Wallet) error
	GetWalletByID(ctx context.Context, id string) (*model.Wallet, error)
	UpdateWalletStatus(ctx context.Context, id string, status model.WalletStatus) error
	ListLedgers(ctx context.Context, walletID string, limit, offset int) ([]model.Ledger, error)

	UpdateWalletAndAddLedger(ctx context.Context, wallet *model.Wallet, ledger *model.Ledger) error
	TransferFunds(ctx context.Context, fromWallet, toWallet *model.Wallet, fromLedger, toLedger *model.Ledger) error
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletRepository{db: db}
}

func (r *walletRepository) CreateWallet(ctx context.Context, wallet *model.Wallet) error {
	return r.db.Create(wallet).Error
}

func (r *walletRepository) GetWalletByID(ctx context.Context, id string) (*model.Wallet, error) {
	var wallet model.Wallet
	err := r.db.First(&wallet, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) UpdateWalletStatus(ctx context.Context, id string, status model.WalletStatus) error {
	return r.db.Model(&model.Wallet{}).Where("id = ?", id).Update("status", status).Error
}

func (r *walletRepository) ListLedgers(ctx context.Context, walletID string, limit, offset int) ([]model.Ledger, error) {
	var ledgers []model.Ledger
	err := r.db.Where("wallet_id = ?", walletID).Order("created_at desc").Limit(limit).Offset(offset).Find(&ledgers).Error
	return ledgers, err
}

func handlePgError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrDuplicateIdempotencyKey
	}
	return err
}

func (r *walletRepository) UpdateWalletAndAddLedger(ctx context.Context, wallet *model.Wallet, ledger *model.Ledger) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var lockedWallet model.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedWallet, "id = ?", wallet.ID).Error; err != nil {
			return err
		}

		if err := tx.Model(wallet).Updates(map[string]interface{}{
			"balance":    wallet.Balance,
			"updated_at": wallet.UpdatedAt,
		}).Error; err != nil {
			return err
		}

		if err := tx.Create(ledger).Error; err != nil {
			return handlePgError(err)
		}

		return nil
	})
}

func (r *walletRepository) TransferFunds(ctx context.Context, fromWallet, toWallet *model.Wallet, fromLedger, toLedger *model.Ledger) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var firstID, secondID string
		var firstWallet, secondWallet *model.Wallet

		if fromWallet.ID.String() < toWallet.ID.String() {
			firstID, secondID = fromWallet.ID.String(), toWallet.ID.String()
			firstWallet, secondWallet = fromWallet, toWallet
		} else {
			firstID, secondID = toWallet.ID.String(), fromWallet.ID.String()
			firstWallet, secondWallet = toWallet, fromWallet
		}

		var w1 model.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&w1, "id = ?", firstID).Error; err != nil {
			return err
		}

		var w2 model.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&w2, "id = ?", secondID).Error; err != nil {
			return err
		}

		if err := tx.Model(firstWallet).Updates(map[string]interface{}{
			"balance":    firstWallet.Balance,
			"updated_at": firstWallet.UpdatedAt,
		}).Error; err != nil {
			return err
		}

		if err := tx.Model(secondWallet).Updates(map[string]interface{}{
			"balance":    secondWallet.Balance,
			"updated_at": secondWallet.UpdatedAt,
		}).Error; err != nil {
			return err
		}

		if err := tx.Create(fromLedger).Error; err != nil {
			return handlePgError(err)
		}
		if err := tx.Create(toLedger).Error; err != nil {
			return handlePgError(err)
		}

		return nil
	})
}
