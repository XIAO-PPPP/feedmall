package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	lockSvc       *LockService
	settleSvc     *SettlementService
	refundSvc     *RefundService
	repo          *Repository
}

func NewHandler(lockSvc *LockService, settleSvc *SettlementService, refundSvc *RefundService, repo *Repository) *Handler {
	return &Handler{lockSvc: lockSvc, settleSvc: settleSvc, refundSvc: refundSvc, repo: repo}
}

// Lock POST /api/v1/order/lock
func (h *Handler) Lock(c *gin.Context) {
	var req LockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// 从 JWT 获取 user_id（简化：直接从 body 取，实际应该从 middleware 取）
	if req.UserID == 0 {
		c.JSON(400, gin.H{"error": "user_id is required"})
		return
	}

	result, err := h.lockSvc.Lock(c.Request.Context(), req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if result.Created {
		c.JSON(http.StatusCreated, result)
	} else {
		c.JSON(http.StatusOK, result)
	}
}

// Settle POST /api/v1/order/settle
func (h *Handler) Settle(c *gin.Context) {
	var req SettleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.settleSvc.Settle(c.Request.Context(), req); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "settled"})
}

// Refund POST /api/v1/order/refund
func (h *Handler) Refund(c *gin.Context) {
	var req RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.refundSvc.Refund(c.Request.Context(), req); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "refunded"})
}

// GetOrder GET /api/v1/order/:out_trade_no
func (h *Handler) GetOrder(c *gin.Context) {
	outTradeNo := c.Param("out_trade_no")
	order, err := h.repo.FindByOutTradeNo(c.Request.Context(), outTradeNo)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if order == nil {
		c.JSON(404, gin.H{"error": "order not found"})
		return
	}
	c.JSON(200, order)
}
