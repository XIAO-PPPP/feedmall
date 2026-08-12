package product

import "time"

// Product 商品
type Product struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	GoodsID       string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"goods_id"`
	Name          string    `gorm:"type:varchar(255);not null" json:"name"`
	Description   string    `gorm:"type:text" json:"description,omitempty"`
	CoverURL      string    `gorm:"type:varchar(512)" json:"cover_url"`
	OriginalPrice string    `gorm:"type:decimal(10,2);not null" json:"original_price"`
	StoreID       string    `gorm:"type:varchar(64);index" json:"store_id"`
	StoreName     string    `gorm:"type:varchar(255)" json:"store_name"`
	Category      string    `gorm:"type:varchar(64);index" json:"category"`
	Status        string    `gorm:"type:varchar(16);default:'on_sale'" json:"status"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// SeckillActivity 秒杀活动
type SeckillActivity struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ActivityID   int64     `gorm:"uniqueIndex" json:"activity_id"`
	GoodsID      string    `gorm:"type:varchar(64);index" json:"goods_id"`
	SeckillPrice string    `gorm:"type:decimal(10,2);not null" json:"seckill_price"`
	StockTotal   int       `gorm:"not null" json:"stock_total"`
	TakeLimit    int       `gorm:"default:1" json:"take_limit"`
	StartTime    time.Time `gorm:"not null" json:"start_time"`
	EndTime      time.Time `gorm:"not null" json:"end_time"`
	ValidMinutes int       `gorm:"default:30" json:"valid_minutes"`
	Status       int       `gorm:"default:1" json:"status"` // 1=进行中 2=已结束
}

// --- 请求/响应 DTO ---

type CreateProductRequest struct {
	GoodsID       string `json:"goods_id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	CoverURL      string `json:"cover_url"`
	OriginalPrice string `json:"original_price"`
	StoreID       string `json:"store_id"`
	StoreName     string `json:"store_name"`
	Category      string `json:"category"`
}

type UpdateProductRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	CoverURL      string `json:"cover_url"`
	OriginalPrice string `json:"original_price"`
	Category      string `json:"category"`
	Status        string `json:"status"`
}

type CreateSeckillRequest struct {
	ActivityID   int64  `json:"activity_id"`
	GoodsID      string `json:"goods_id"`
	SeckillPrice string `json:"seckill_price"`
	StockTotal   int    `json:"stock_total"`
	TakeLimit    int    `json:"take_limit"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
	ValidMinutes int    `json:"valid_minutes"`
}

type BatchProductsRequest struct {
	GoodsIDs []string `json:"goods_ids"`
}

type BatchProductsResponse struct {
	Products []ProductInfo `json:"products"`
}

type ProductInfo struct {
	GoodsID       string `json:"goods_id"`
	Name          string `json:"name"`
	CoverURL      string `json:"cover_url"`
	OriginalPrice string `json:"original_price"`
	SeckillPrice  string `json:"seckill_price,omitempty"`
	IsSeckill     bool   `json:"is_seckill"`
	StockLeft     int    `json:"stock_left"`
	StoreID       string `json:"store_id"`
	StoreName     string `json:"store_name"`
}
