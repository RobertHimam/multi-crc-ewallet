package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/roberthimam/multi-crc-ewallet/internal/handler"
	"github.com/roberthimam/multi-crc-ewallet/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockWalletService struct {
	mock.Mock
}

func (m *MockWalletService) CreateWallet(ctx context.Context, req model.CreateWalletRequest) (*model.Wallet, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Wallet), args.Error(1)
}

func (m *MockWalletService) GetWallet(ctx context.Context, id string) (*model.Wallet, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Wallet), args.Error(1)
}

func (m *MockWalletService) Topup(ctx context.Context, id string, req model.TopupRequest, idempotencyKey *string) (*model.Wallet, error) {
	args := m.Called(ctx, id, req, idempotencyKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Wallet), args.Error(1)
}

func (m *MockWalletService) Payment(ctx context.Context, id string, req model.PaymentRequest, idempotencyKey *string) (*model.Wallet, error) {
	args := m.Called(ctx, id, req, idempotencyKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Wallet), args.Error(1)
}

func (m *MockWalletService) Transfer(ctx context.Context, fromID string, req model.TransferRequest, idempotencyKey *string) error {
	args := m.Called(ctx, fromID, req, idempotencyKey)
	return args.Error(0)
}

func (m *MockWalletService) SuspendWallet(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockWalletService) GetLedgers(ctx context.Context, id string, limit, offset int) ([]model.Ledger, error) {
	args := m.Called(ctx, id, limit, offset)
	return args.Get(0).([]model.Ledger), args.Error(1)
}

func setupTestRouter(svc *MockWalletService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler.NewWalletHandler(svc)
	handler.RegisterRoutes(r, h)
	return r
}

func TestCreateWallet(t *testing.T) {
	svc := new(MockWalletService)
	router := setupTestRouter(svc)

	t.Run("success", func(t *testing.T) {
		reqBody := model.CreateWalletRequest{
			OwnerID:  "user1",
			Currency: "USD",
		}
		expectedWallet := &model.Wallet{
			ID:       uuid.New(),
			OwnerID:  "user1",
			Currency: "USD",
			Balance:  decimal.Zero,
			Status:   model.StatusActive,
		}

		svc.On("CreateWallet", mock.Anything, reqBody).Return(expectedWallet, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/wallets", bytes.NewBuffer(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		var actualWallet model.Wallet
		json.Unmarshal(w.Body.Bytes(), &actualWallet)
		assert.Equal(t, expectedWallet.ID, actualWallet.ID)
		svc.AssertExpectations(t)
	})

	t.Run("invalid input", func(t *testing.T) {
		reqBody := map[string]string{"owner_id": "user1"}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/wallets", bytes.NewBuffer(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestGetWallet(t *testing.T) {
	svc := new(MockWalletService)
	router := setupTestRouter(svc)
	walletID := uuid.New().String()

	t.Run("success", func(t *testing.T) {
		expectedWallet := &model.Wallet{
			ID:       uuid.MustParse(walletID),
			OwnerID:  "user1",
			Currency: "USD",
		}
		svc.On("GetWallet", mock.Anything, walletID).Return(expectedWallet, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/wallets/"+walletID, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.On("GetWallet", mock.Anything, "invalid").Return(nil, errors.New("not found")).Once()

		req, _ := http.NewRequest(http.MethodGet, "/wallets/invalid", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestTopup(t *testing.T) {
	svc := new(MockWalletService)
	router := setupTestRouter(svc)
	walletID := uuid.New().String()

	t.Run("success with idempotency", func(t *testing.T) {
		amount := decimal.NewFromInt(100)
		reqBody := model.TopupRequest{Amount: amount}
		idemKey := "key123"

		expectedWallet := &model.Wallet{ID: uuid.MustParse(walletID), Balance: amount}
		svc.On("Topup", mock.Anything, walletID, reqBody, &idemKey).Return(expectedWallet, nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/wallets/"+walletID+"/topup", bytes.NewBuffer(body))
		req.Header.Set("X-Idempotency-Key", idemKey)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		svc.AssertExpectations(t)
	})

	t.Run("missing idempotency key", func(t *testing.T) {
		reqBody := model.TopupRequest{Amount: decimal.NewFromInt(100)}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/wallets/"+walletID+"/topup", bytes.NewBuffer(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestPayment(t *testing.T) {
	svc := new(MockWalletService)
	router := setupTestRouter(svc)
	walletID := uuid.New().String()

	t.Run("insufficient funds", func(t *testing.T) {
		amount := decimal.NewFromInt(1000)
		reqBody := model.PaymentRequest{Amount: amount}
		idemKey := "key123"

		svc.On("Payment", mock.Anything, walletID, reqBody, &idemKey).
			Return(nil, errors.New("insufficient funds")).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/wallets/"+walletID+"/pay", bytes.NewBuffer(body))
		req.Header.Set("X-Idempotency-Key", idemKey)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		svc.AssertExpectations(t)
	})
}

func TestTransfer(t *testing.T) {
	svc := new(MockWalletService)
	router := setupTestRouter(svc)
	fromID := uuid.New().String()
	toID := uuid.New().String()

	t.Run("success", func(t *testing.T) {
		amount := decimal.NewFromInt(50)
		reqBody := model.TransferRequest{ToWalletID: toID, Amount: amount}
		idemKey := "key123"

		svc.On("Transfer", mock.Anything, fromID, reqBody, &idemKey).Return(nil).Once()

		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest(http.MethodPost, "/wallets/"+fromID+"/transfer", bytes.NewBuffer(body))
		req.Header.Set("X-Idempotency-Key", idemKey)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		svc.AssertExpectations(t)
	})
}

func TestSuspendWallet(t *testing.T) {
	svc := new(MockWalletService)
	router := setupTestRouter(svc)
	walletID := uuid.New().String()

	t.Run("success", func(t *testing.T) {
		svc.On("SuspendWallet", mock.Anything, walletID).Return(nil).Once()

		req, _ := http.NewRequest(http.MethodPost, "/wallets/"+walletID+"/suspend", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		svc.AssertExpectations(t)
	})
}

func TestGetLedger(t *testing.T) {
	svc := new(MockWalletService)
	router := setupTestRouter(svc)
	walletID := uuid.New().String()

	t.Run("success with pagination", func(t *testing.T) {
		ledgers := []model.Ledger{
			{WalletID: uuid.MustParse(walletID), TransactionType: model.TxTypeTopup, Amount: decimal.NewFromInt(100)},
		}
		svc.On("GetLedgers", mock.Anything, walletID, 5, 0).Return(ledgers, nil).Once()

		req, _ := http.NewRequest(http.MethodGet, "/wallets/"+walletID+"/ledger?limit=5&offset=0", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		svc.AssertExpectations(t)
	})
}
