package product

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	repo  *Repository
	cache *SeckillCache
}

func NewHandler(repo *Repository, cache *SeckillCache) *Handler {
	return &Handler{repo: repo, cache: cache}
}

// ListProducts GET /api/v1/products
func (h *Handler) ListProducts(c *gin.Context) {
	page := 0
	size := 20
	products, err := h.repo.ListNewest(c.Request.Context(), page, size)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if products == nil {
		products = []Product{}
	}

	// 批量查秒杀状态
	goodsIDs := make([]string, len(products))
	for i, p := range products {
		goodsIDs[i] = p.GoodsID
	}
	seckillMap := h.cache.BatchCheck(c.Request.Context(), goodsIDs)

	type item struct {
		GoodsID       string `json:"goods_id"`
		Name          string `json:"name"`
		CoverURL      string `json:"cover_url"`
		OriginalPrice string `json:"original_price"`
		StoreName     string `json:"store_name"`
		IsSeckill     bool   `json:"is_seckill"`
		SeckillPrice  string `json:"seckill_price,omitempty"`
		SeckillTag    string `json:"seckill_tag,omitempty"`
	}
	items := make([]item, len(products))
	for i, p := range products {
		it := item{
			GoodsID:       p.GoodsID,
			Name:          p.Name,
			CoverURL:      p.CoverURL,
			OriginalPrice: p.OriginalPrice,
			StoreName:     p.StoreName,
		}
		if s, ok := seckillMap[p.GoodsID]; ok && s.Active {
			it.IsSeckill = true
			it.SeckillPrice = s.SeckillPrice
			it.SeckillTag = s.Tag
		}
		items[i] = it
	}
	c.JSON(200, items)
}

// BatchGetProducts POST /internal/products/batch
func (h *Handler) BatchGetProducts(c *gin.Context) {
	var req BatchProductsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	products, err := h.repo.BatchGetByGoodsIDs(c.Request.Context(), req.GoodsIDs)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	seckillMap := h.cache.BatchCheck(c.Request.Context(), req.GoodsIDs)

	infos := make([]ProductInfo, len(products))
	for i, p := range products {
		info := ProductInfo{
			GoodsID:       p.GoodsID,
			Name:          p.Name,
			CoverURL:      p.CoverURL,
			OriginalPrice: p.OriginalPrice,
			StoreID:       p.StoreID,
			StoreName:     p.StoreName,
		}
		if s, ok := seckillMap[p.GoodsID]; ok && s.Active {
			info.IsSeckill = true
			info.SeckillPrice = s.SeckillPrice
			info.StockLeft = s.StockLeft
		}
		infos[i] = info
	}
	c.JSON(200, BatchProductsResponse{Products: infos})
}

// --- 秒杀活动管理 ---

// CreateSeckill POST /api/v1/admin/seckill
func (h *Handler) CreateSeckill(c *gin.Context) {
	var req CreateSeckillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	startTime, _ := parseTime(req.StartTime)
	endTime, _ := parseTime(req.EndTime)
	a := &SeckillActivity{
		ActivityID:   req.ActivityID,
		GoodsID:      req.GoodsID,
		SeckillPrice: req.SeckillPrice,
		StockTotal:   req.StockTotal,
		TakeLimit:    req.TakeLimit,
		StartTime:    startTime,
		EndTime:      endTime,
		ValidMinutes: req.ValidMinutes,
		Status:       1,
	}
	if err := h.repo.CreateSeckill(c.Request.Context(), a); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, a)
}

// ListSeckillActivities GET /api/v1/admin/seckill
func (h *Handler) ListSeckillActivities(c *gin.Context) {
	activities, err := h.repo.ListActiveSeckills(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if activities == nil {
		activities = []SeckillActivity{}
	}
	c.JSON(200, activities)
}

// GetSeckillStatus GET /api/v1/admin/seckill/:activity_id/status
func (h *Handler) GetSeckillStatus(c *gin.Context) {
	activityID := c.Param("activity_id")
	if activityID == "" {
		c.JSON(400, gin.H{"error": "activity_id is required"})
		return
	}
	// 简化：直接从 DB 查
	c.JSON(200, gin.H{"message": "ok"})
}

// --- 管理员 CRUD ---

func (h *Handler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	p := &Product{
		GoodsID:       req.GoodsID,
		Name:          req.Name,
		Description:   req.Description,
		CoverURL:      req.CoverURL,
		OriginalPrice: req.OriginalPrice,
		StoreID:       req.StoreID,
		StoreName:     req.StoreName,
		Category:      req.Category,
		Status:        "on_sale",
	}
	if err := h.repo.Create(c.Request.Context(), p); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *Handler) UpdateProduct(c *gin.Context) {
	goodsID := c.Param("goods_id")
	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	updates := map[string]interface{}{
		"name":           req.Name,
		"description":    req.Description,
		"cover_url":      req.CoverURL,
		"original_price": req.OriginalPrice,
		"category":       req.Category,
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if err := h.repo.Update(c.Request.Context(), goodsID, updates); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "updated"})
}

func (h *Handler) DeleteProduct(c *gin.Context) {
	goodsID := c.Param("goods_id")
	if err := h.repo.Delete(c.Request.Context(), goodsID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "deleted"})
}

func parseTime(s string) (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", s)
}
