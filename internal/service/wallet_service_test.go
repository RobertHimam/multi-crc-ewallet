package service_test

import (
	"context"
	"testing"

	"github.com/roberthimam/multi-crc-ewallet/internal/model"
	"github.com/roberthimam/multi-crc-ewallet/internal/repository"
	"github.com/roberthimam/multi-crc-ewallet/internal/service"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockWalletRepository struct {
	mock.Mock
}

func (m *MockWalletRepository) CreateWallet(ctx context.Context, wallet *model.Wallet) error {
	args := m.Called(ctx, wallet)
	return args.Error(0)
}

func (m *MockWalletRepository) GetWalletByID(ctx context.Context, id string) (*model.Wallet, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Wallet), args.Error(1)
}

func (m *MockWalletRepository) UpdateWalletStatus(ctx context.Context, id string, status model.WalletStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockWalletRepository) ListLedgers(ctx context.Context, walletID string, limit, offset int) ([]model.Ledger, error) {
	args := m.Called(ctx, walletID, limit, offset)
	return args.Get(0).([]model.Ledger), args.Error(1)
}

func (m *MockWalletRepository) UpdateWalletAndAddLedger(ctx context.Context, wallet *model.Wallet, ledger *model.Ledger) error {
	args := m.Called(ctx, wallet, ledger)
	return args.Error(0)
}

func (m *MockWalletRepository) TransferFunds(ctx context.Context, fromWallet, toWallet *model.Wallet, fromLedger, toLedger *model.Ledger) error {
	args := m.Called(ctx, fromWallet, toWallet, fromLedger, toLedger)
	return args.Error(0)
}

func TestWalletService_Topup(t *testing.T) {
	repo := new(MockWalletRepository)
	svc := service.NewWalletService(repo)
	walletID := uuid.New()
	idemKey := "test-key"

	t.Run("success", func(t *testing.T) {
		initialBalance := decimal.NewFromInt(100)
		topupAmount := decimal.NewFromInt(50)
		wallet := &model.Wallet{ID: walletID, Balance: initialBalance, Status: model.StatusActive, Currency: "USD"}

		repo.On("GetWalletByID", mock.Anything, walletID.String()).Return(wallet, nil).Once()
		repo.On("UpdateWalletAndAddLedger", mock.Anything, mock.MatchedBy(func(w *model.Wallet) bool {
			return w.Balance.Equal(initialBalance.Add(topupAmount))
		}), mock.Anything).Return(nil).Once()

		updatedWallet, err := svc.Topup(context.Background(), walletID.String(), model.TopupRequest{Amount: topupAmount}, &idemKey)

		assert.NoError(t, err)
		assert.True(t, updatedWallet.Balance.Equal(initialBalance.Add(topupAmount)))
		repo.AssertExpectations(t)
	})

	t.Run("missing idempotency key", func(t *testing.T) {
		_, err := svc.Topup(context.Background(), walletID.String(), model.TopupRequest{Amount: decimal.NewFromInt(10)}, nil)
		assert.Equal(t, service.ErrIdempotencyKeyRequired, err)
	})

	t.Run("suspended wallet", func(t *testing.T) {
		wallet := &model.Wallet{ID: walletID, Status: model.StatusSuspended}
		repo.On("GetWalletByID", mock.Anything, walletID.String()).Return(wallet, nil).Once()

		_, err := svc.Topup(context.Background(), walletID.String(), model.TopupRequest{Amount: decimal.NewFromInt(10)}, &idemKey)

		assert.Equal(t, service.ErrWalletSuspended, err)
	})

	t.Run("idempotency handled", func(t *testing.T) {
		wallet := &model.Wallet{ID: walletID, Balance: decimal.Zero, Status: model.StatusActive}
		duplicateKey := "duplicate-key"

		repo.On("GetWalletByID", mock.Anything, walletID.String()).Return(wallet, nil).Once()
		repo.On("UpdateWalletAndAddLedger", mock.Anything, mock.Anything, mock.Anything).
			Return(repository.ErrDuplicateIdempotencyKey).Once()

		repo.On("GetWalletByID", mock.Anything, walletID.String()).Return(wallet, nil).Once()

		_, err := svc.Topup(context.Background(), walletID.String(), model.TopupRequest{Amount: decimal.NewFromInt(10)}, &duplicateKey)

		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})
}

func TestWalletService_Transfer(t *testing.T) {
	repo := new(MockWalletRepository)
	svc := service.NewWalletService(repo)
	fromID := uuid.New()
	toID := uuid.New()
	idemKey := "transfer-key"

	t.Run("success", func(t *testing.T) {
		amount := decimal.NewFromInt(50)
		fromWallet := &model.Wallet{ID: fromID, Balance: decimal.NewFromInt(100), Currency: "USD", Status: model.StatusActive}
		toWallet := &model.Wallet{ID: toID, Balance: decimal.Zero, Currency: "USD", Status: model.StatusActive}

		repo.On("GetWalletByID", mock.Anything, fromID.String()).Return(fromWallet, nil).Once()
		repo.On("GetWalletByID", mock.Anything, toID.String()).Return(toWallet, nil).Once()
		repo.On("TransferFunds", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()

		err := svc.Transfer(context.Background(), fromID.String(), model.TransferRequest{ToWalletID: toID.String(), Amount: amount}, &idemKey)

		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("missing idempotency key", func(t *testing.T) {
		err := svc.Transfer(context.Background(), fromID.String(), model.TransferRequest{ToWalletID: toID.String(), Amount: decimal.NewFromInt(10)}, nil)
		assert.Equal(t, service.ErrIdempotencyKeyRequired, err)
	})

	t.Run("currency mismatch", func(t *testing.T) {
		fromWallet := &model.Wallet{ID: fromID, Currency: "USD", Status: model.StatusActive}
		toWallet := &model.Wallet{ID: toID, Currency: "EUR", Status: model.StatusActive}

		repo.On("GetWalletByID", mock.Anything, fromID.String()).Return(fromWallet, nil).Once()
		repo.On("GetWalletByID", mock.Anything, toID.String()).Return(toWallet, nil).Once()

		err := svc.Transfer(context.Background(), fromID.String(), model.TransferRequest{ToWalletID: toID.String(), Amount: decimal.NewFromInt(10)}, &idemKey)

		assert.Equal(t, service.ErrCurrencyMismatch, err)
	})

	t.Run("insufficient funds", func(t *testing.T) {
		fromWallet := &model.Wallet{ID: fromID, Balance: decimal.NewFromInt(5), Currency: "USD", Status: model.StatusActive}
		toWallet := &model.Wallet{ID: toID, Currency: "USD", Status: model.StatusActive}

		repo.On("GetWalletByID", mock.Anything, fromID.String()).Return(fromWallet, nil).Once()
		repo.On("GetWalletByID", mock.Anything, toID.String()).Return(toWallet, nil).Once()

		err := svc.Transfer(context.Background(), fromID.String(), model.TransferRequest{ToWalletID: toID.String(), Amount: decimal.NewFromInt(10)}, &idemKey)

		assert.Equal(t, service.ErrInsufficientFunds, err)
	})
}

func TestWalletService_Payment(t *testing.T) {
	repo := new(MockWalletRepository)
	svc := service.NewWalletService(repo)
	walletID := uuid.New()
	idemKey := "payment-key"

	t.Run("success", func(t *testing.T) {
		initialBalance := decimal.NewFromInt(100)
		amount := decimal.NewFromInt(50)
		wallet := &model.Wallet{ID: walletID, Balance: initialBalance, Status: model.StatusActive, Currency: "USD"}

		repo.On("GetWalletByID", mock.Anything, walletID.String()).Return(wallet, nil).Once()
		repo.On("UpdateWalletAndAddLedger", mock.Anything, mock.MatchedBy(func(w *model.Wallet) bool {
			return w.Balance.Equal(initialBalance.Sub(amount))
		}), mock.Anything).Return(nil).Once()

		updatedWallet, err := svc.Payment(context.Background(), walletID.String(), model.PaymentRequest{Amount: amount}, &idemKey)

		assert.NoError(t, err)
		assert.True(t, updatedWallet.Balance.Equal(initialBalance.Sub(amount)))
		repo.AssertExpectations(t)
	})

	t.Run("missing idempotency key", func(t *testing.T) {
		_, err := svc.Payment(context.Background(), walletID.String(), model.PaymentRequest{Amount: decimal.NewFromInt(10)}, nil)
		assert.Equal(t, service.ErrIdempotencyKeyRequired, err)
	})

	t.Run("insufficient funds", func(t *testing.T) {
		wallet := &model.Wallet{ID: walletID, Balance: decimal.NewFromInt(5), Status: model.StatusActive}
		repo.On("GetWalletByID", mock.Anything, walletID.String()).Return(wallet, nil).Once()

		_, err := svc.Payment(context.Background(), walletID.String(), model.PaymentRequest{Amount: decimal.NewFromInt(10)}, &idemKey)

		assert.Equal(t, service.ErrInsufficientFunds, err)
	})
}
