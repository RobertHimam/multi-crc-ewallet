package service

import (
	"context"
	"errors"
	"time"

	"github.com/roberthimam/multi-crc-ewallet/internal/model"
	"github.com/roberthimam/multi-crc-ewallet/internal/repository"
	"github.com/shopspring/decimal"
)

var (
	ErrWalletSuspended        = errors.New("wallet is suspended")
	ErrInsufficientFunds      = errors.New("insufficient funds")
	ErrInvalidAmount          = errors.New("amount must be greater than zero")
	ErrCurrencyMismatch       = errors.New("currency mismatch")
	ErrSelfTransfer           = errors.New("cannot transfer to the same wallet")
	ErrIdempotencyKeyRequired = errors.New("X-Idempotency-Key header is required")
)

type WalletService interface {
	CreateWallet(ctx context.Context, req model.CreateWalletRequest) (*model.Wallet, error)
	GetWallet(ctx context.Context, id string) (*model.Wallet, error)
	Topup(ctx context.Context, id string, req model.TopupRequest, idempotencyKey *string) (*model.Wallet, error)
	Payment(ctx context.Context, id string, req model.PaymentRequest, idempotencyKey *string) (*model.Wallet, error)
	Transfer(ctx context.Context, fromID string, req model.TransferRequest, idempotencyKey *string) error
	SuspendWallet(ctx context.Context, id string) error
	GetLedgers(ctx context.Context, id string, limit, offset int) ([]model.Ledger, error)
}

type walletService struct {
	repo repository.WalletRepository
}

func NewWalletService(repo repository.WalletRepository) WalletService {
	return &walletService{repo: repo}
}

func (s *walletService) CreateWallet(ctx context.Context, req model.CreateWalletRequest) (*model.Wallet, error) {
	wallet := &model.Wallet{
		OwnerID:  req.OwnerID,
		Currency: req.Currency,
		Balance:  decimal.Zero,
		Status:   model.StatusActive,
	}

	err := s.repo.CreateWallet(ctx, wallet)
	if err != nil {
		return nil, err
	}
	return wallet, nil
}

func (s *walletService) GetWallet(ctx context.Context, id string) (*model.Wallet, error) {
	return s.repo.GetWalletByID(ctx, id)
}

func (s *walletService) Topup(ctx context.Context, id string, req model.TopupRequest, idempotencyKey *string) (*model.Wallet, error) {
	if idempotencyKey == nil || *idempotencyKey == "" {
		return nil, ErrIdempotencyKeyRequired
	}

	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidAmount
	}

	amount := req.Amount.Round(2)

	wallet, err := s.repo.GetWalletByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if wallet.Status == model.StatusSuspended {
		return nil, ErrWalletSuspended
	}

	wallet.Balance = wallet.Balance.Add(amount)
	wallet.UpdatedAt = time.Now()

	ledger := &model.Ledger{
		WalletID:        wallet.ID,
		TransactionType: model.TxTypeTopup,
		Amount:          amount,
		Currency:        wallet.Currency,
		BalanceAfter:    wallet.Balance,
		IdempotencyKey:  idempotencyKey,
	}

	err = s.repo.UpdateWalletAndAddLedger(ctx, wallet, ledger)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateIdempotencyKey) {
			return s.repo.GetWalletByID(ctx, id)
		}
		return nil, err
	}

	return wallet, nil
}

func (s *walletService) Payment(ctx context.Context, id string, req model.PaymentRequest, idempotencyKey *string) (*model.Wallet, error) {
	if idempotencyKey == nil || *idempotencyKey == "" {
		return nil, ErrIdempotencyKeyRequired
	}

	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidAmount
	}

	amount := req.Amount.Round(2)

	wallet, err := s.repo.GetWalletByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if wallet.Status == model.StatusSuspended {
		return nil, ErrWalletSuspended
	}

	if wallet.Balance.LessThan(amount) {
		return nil, ErrInsufficientFunds
	}

	wallet.Balance = wallet.Balance.Sub(amount)
	wallet.UpdatedAt = time.Now()

	ledger := &model.Ledger{
		WalletID:        wallet.ID,
		TransactionType: model.TxTypePayment,
		Amount:          amount.Neg(),
		Currency:        wallet.Currency,
		BalanceAfter:    wallet.Balance,
		IdempotencyKey:  idempotencyKey,
	}

	err = s.repo.UpdateWalletAndAddLedger(ctx, wallet, ledger)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateIdempotencyKey) {
			return s.repo.GetWalletByID(ctx, id)
		}
		return nil, err
	}

	return wallet, nil
}

func (s *walletService) Transfer(ctx context.Context, fromID string, req model.TransferRequest, idempotencyKey *string) error {
	if idempotencyKey == nil || *idempotencyKey == "" {
		return ErrIdempotencyKeyRequired
	}

	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidAmount
	}

	if fromID == req.ToWalletID {
		return ErrSelfTransfer
	}

	amount := req.Amount.Round(2)

	fromWallet, err := s.repo.GetWalletByID(ctx, fromID)
	if err != nil {
		return err
	}

	toWallet, err := s.repo.GetWalletByID(ctx, req.ToWalletID)
	if err != nil {
		return err
	}

	if fromWallet.Status == model.StatusSuspended || toWallet.Status == model.StatusSuspended {
		return ErrWalletSuspended
	}

	if fromWallet.Currency != toWallet.Currency {
		return ErrCurrencyMismatch
	}

	if fromWallet.Balance.LessThan(amount) {
		return ErrInsufficientFunds
	}

	fromWallet.Balance = fromWallet.Balance.Sub(amount)
	fromWallet.UpdatedAt = time.Now()

	toWallet.Balance = toWallet.Balance.Add(amount)
	toWallet.UpdatedAt = time.Now()

	fromLedger := &model.Ledger{
		WalletID:        fromWallet.ID,
		TransactionType: model.TxTypeTransferOut,
		Amount:          amount.Neg(),
		Currency:        fromWallet.Currency,
		BalanceAfter:    fromWallet.Balance,
		IdempotencyKey:  idempotencyKey,
	}

	toLedger := &model.Ledger{
		WalletID:        toWallet.ID,
		TransactionType: model.TxTypeTransferIn,
		Amount:          amount,
		Currency:        toWallet.Currency,
		BalanceAfter:    toWallet.Balance,
	}

	err = s.repo.TransferFunds(ctx, fromWallet, toWallet, fromLedger, toLedger)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateIdempotencyKey) {
			return nil
		}
		return err
	}
	return nil
}

func (s *walletService) SuspendWallet(ctx context.Context, id string) error {
	return s.repo.UpdateWalletStatus(ctx, id, model.StatusSuspended)
}

func (s *walletService) GetLedgers(ctx context.Context, id string, limit, offset int) ([]model.Ledger, error) {
	return s.repo.ListLedgers(ctx, id, limit, offset)
}
