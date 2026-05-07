package handler

import (
	"errors"
	"net/http"

	"github.com/roberthimam/multi-crc-ewallet/internal/model"
	"github.com/roberthimam/multi-crc-ewallet/internal/service"
	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	svc service.WalletService
}

func NewWalletHandler(svc service.WalletService) *WalletHandler {
	return &WalletHandler{svc: svc}
}

func respondWithError(c *gin.Context, code int, err error) {
	c.JSON(code, gin.H{
		"error": gin.H{
			"message": err.Error(),
		},
	})
}

func getIdempotencyKey(c *gin.Context) (*string, error) {
	key := c.GetHeader("X-Idempotency-Key")
	if key == "" {
		return nil, errors.New("X-Idempotency-Key header is required")
	}
	return &key, nil
}

func (h *WalletHandler) CreateWallet(c *gin.Context) {
	var req model.CreateWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	wallet, err := h.svc.CreateWallet(c.Request.Context(), req)
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusCreated, wallet)
}

func (h *WalletHandler) GetWallet(c *gin.Context) {
	id := c.Param("id")
	wallet, err := h.svc.GetWallet(c.Request.Context(), id)
	if err != nil {
		respondWithError(c, http.StatusNotFound, errors.New("wallet not found"))
		return
	}

	c.JSON(http.StatusOK, wallet)
}

func (h *WalletHandler) Topup(c *gin.Context) {
	id := c.Param("id")
	var req model.TopupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	idemKey, err := getIdempotencyKey(c)
	if err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	wallet, err := h.svc.Topup(c.Request.Context(), id, req, idemKey)
	if err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusOK, wallet)
}

func (h *WalletHandler) Payment(c *gin.Context) {
	id := c.Param("id")
	var req model.PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	idemKey, err := getIdempotencyKey(c)
	if err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	wallet, err := h.svc.Payment(c.Request.Context(), id, req, idemKey)
	if err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusOK, wallet)
}

func (h *WalletHandler) Transfer(c *gin.Context) {
	fromID := c.Param("id")
	if fromID == "" {
		respondWithError(c, http.StatusBadRequest, errors.New("sender wallet id required in path"))
		return
	}

	var req model.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	idemKey, err := getIdempotencyKey(c)
	if err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	err = h.svc.Transfer(c.Request.Context(), fromID, req, idemKey)
	if err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "transfer successful"})
}

func (h *WalletHandler) SuspendWallet(c *gin.Context) {
	id := c.Param("id")
	err := h.svc.SuspendWallet(c.Request.Context(), id)
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "wallet suspended successfully"})
}

func (h *WalletHandler) GetLedger(c *gin.Context) {
	id := c.Param("id")
	var pagination model.PaginationRequest
	if err := c.ShouldBindQuery(&pagination); err != nil {
		respondWithError(c, http.StatusBadRequest, err)
		return
	}

	ledgers, err := h.svc.GetLedgers(c.Request.Context(), id, pagination.Limit, pagination.Offset)
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   ledgers,
		"limit":  pagination.Limit,
		"offset": pagination.Offset,
	})
}

func RegisterRoutes(r *gin.Engine, h *WalletHandler) {
	wallets := r.Group("/wallets")
	{
		wallets.POST("", h.CreateWallet)
		wallets.GET("/:id", h.GetWallet)
		wallets.POST("/:id/topup", h.Topup)
		wallets.POST("/:id/pay", h.Payment)
		wallets.POST("/:id/transfer", h.Transfer)
		wallets.POST("/:id/suspend", h.SuspendWallet)
		wallets.GET("/:id/ledger", h.GetLedger)
	}
}
