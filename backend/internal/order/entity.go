package order

import "time"

// Order 订单
type Order struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	OutTradeNo  string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"out_trade_no"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	GoodsID     string    `gorm:"type:varchar(64);index;not null" json:"goods_id"`
	SeckillPrice string   `gorm:"type:decimal(10,2);not null" json:"seckill_price"`
	Status      string    `gorm:"type:varchar(16);default:'locked'" json:"status"` // locked/paid/refunded/expired
	LockedAt    time.Time `gorm:"not null" json:"locked_at"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	RefundedAt  *time.Time `json:"refunded_at,omitempty"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// Payment 支付单
type Payment struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	OutTradeNo  string     `gorm:"type:varchar(64);index;not null" json:"out_trade_no"`
	PayMethod   string     `gorm:"type:varchar(16);default:'mock'" json:"pay_method"`
	PayAmount   string     `gorm:"type:decimal(10,2);not null" json:"pay_amount"`
	Status      string     `gorm:"type:varchar(16);default:'pending'" json:"status"` // pending/paid/failed
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

// Team 拼团（初版保留表结构但不用，后续扩展拼团功能时启用）
type Team struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TeamID     string    `gorm:"type:varchar(64);uniqueIndex" json:"team_id"`
	ActivityID int64     `gorm:"index" json:"activity_id"`
	GoodsID    string    `gorm:"type:varchar(64)" json:"goods_id"`
	Status     string    `gorm:"type:varchar(16);default:'open'" json:"status"` // open/success/failed
	MaxSize    int       `gorm:"default:2" json:"max_size"`
	CurrentSize int      `gorm:"default:0" json:"current_size"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// --- 订单接口 DTO ---

type LockRequest struct {
	GoodsID    string `json:"goods_id" binding:"required"`
	OutTradeNo string `json:"out_trade_no" binding:"required"`
	UserID     uint   `json:"user_id"`
}

type LockResult struct {
	OutTradeNo  string `json:"out_trade_no"`
	GoodsID     string `json:"goods_id"`
	SeckillPrice string `json:"seckill_price"`
	Status      string `json:"status"`
	ExpireAt    string `json:"expire_at"`
	Created     bool   `json:"created"` // true=新建 false=幂等返回
}

type SettleRequest struct {
	OutTradeNo string `json:"out_trade_no" binding:"required"`
	PayMethod  string `json:"pay_method"`
	UserID     uint   `json:"user_id"`
}

type RefundRequest struct {
	OutTradeNo string `json:"out_trade_no" binding:"required"`
	Reason     string `json:"reason"`
	UserID     uint   `json:"user_id"`
}
