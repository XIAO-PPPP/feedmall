package order

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// --- Order ---

func (r *Repository) CreateOrder(ctx context.Context, o *Order) error {
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *Repository) FindByOutTradeNo(ctx context.Context, outTradeNo string) (*Order, error) {
	var o Order
	if err := r.db.WithContext(ctx).Where("out_trade_no = ?", outTradeNo).First(&o).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, outTradeNo string, status string) error {
	return r.db.WithContext(ctx).Model(&Order{}).
		Where("out_trade_no = ?", outTradeNo).
		Update("status", status).Error
}

func (r *Repository) MarkPaid(ctx context.Context, outTradeNo string) error {
	return r.db.WithContext(ctx).Model(&Order{}).
		Where("out_trade_no = ? AND status = ?", outTradeNo, "locked").
		Updates(map[string]interface{}{
			"status":  "paid",
			"paid_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *Repository) MarkRefunded(ctx context.Context, outTradeNo string) error {
	return r.db.WithContext(ctx).Model(&Order{}).
		Where("out_trade_no = ?", outTradeNo).
		Updates(map[string]interface{}{
			"status":      "refunded",
			"refunded_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *Repository) ListExpiredLocked(ctx context.Context, limit int) ([]Order, error) {
	var orders []Order
	if err := r.db.WithContext(ctx).
		Where("status = ? AND locked_at < UTC_TIMESTAMP() - INTERVAL 30 MINUTE", "locked").
		Limit(limit).
		Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

// --- Payment ---

func (r *Repository) CreatePayment(ctx context.Context, p *Payment) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *Repository) MarkPaymentPaid(ctx context.Context, outTradeNo string) error {
	return r.db.WithContext(ctx).Model(&Payment{}).
		Where("out_trade_no = ?", outTradeNo).
		Updates(map[string]interface{}{
			"status":  "paid",
			"paid_at": gorm.Expr("NOW()"),
		}).Error
}

// --- Transaction helpers ---

func (r *Repository) TxLock(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}
