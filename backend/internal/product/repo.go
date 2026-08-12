package product

import (
	"context"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, p *Product) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *Repository) Update(ctx context.Context, goodsID string, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&Product{}).Where("goods_id = ?", goodsID).Updates(updates).Error
}

func (r *Repository) Delete(ctx context.Context, goodsID string) error {
	return r.db.WithContext(ctx).Where("goods_id = ?", goodsID).Delete(&Product{}).Error
}

func (r *Repository) FindByGoodsID(ctx context.Context, goodsID string) (*Product, error) {
	var p Product
	if err := r.db.WithContext(ctx).Where("goods_id = ?", goodsID).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) ListNewest(ctx context.Context, offset, limit int) ([]Product, error) {
	var products []Product
	if err := r.db.WithContext(ctx).Model(&Product{}).
		Where("status = ?", "on_sale").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *Repository) ListByStores(ctx context.Context, storeIDs []string, offset, limit int) ([]Product, error) {
	var products []Product
	if err := r.db.WithContext(ctx).Model(&Product{}).
		Where("store_id IN ? AND status = ?", storeIDs, "on_sale").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *Repository) BatchGetByGoodsIDs(ctx context.Context, goodsIDs []string) ([]Product, error) {
	var products []Product
	if len(goodsIDs) == 0 {
		return products, nil
	}
	if err := r.db.WithContext(ctx).Where("goods_id IN ?", goodsIDs).Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

// --- SeckillActivity ---

func (r *Repository) CreateSeckill(ctx context.Context, a *SeckillActivity) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *Repository) UpdateSeckill(ctx context.Context, activityID int64, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&SeckillActivity{}).Where("activity_id = ?", activityID).Updates(updates).Error
}

func (r *Repository) FindActiveSeckillByGoodsID(ctx context.Context, goodsID string) (*SeckillActivity, error) {
	var a SeckillActivity
	if err := r.db.WithContext(ctx).
		Where("goods_id = ? AND status = 1", goodsID).
		First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) ListActiveSeckills(ctx context.Context) ([]SeckillActivity, error) {
	var activities []SeckillActivity
	if err := r.db.WithContext(ctx).
		Where("status = 1").
		Order("start_time ASC").
		Find(&activities).Error; err != nil {
		return nil, err
	}
	return activities, nil
}

func (r *Repository) FindSeckillByActivityID(ctx context.Context, activityID int64) (*SeckillActivity, error) {
	var a SeckillActivity
	if err := r.db.WithContext(ctx).Where("activity_id = ?", activityID).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}
