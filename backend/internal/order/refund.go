package order

import (
	"context"
	"errors"
)

type RefundService struct {
	repo *Repository
}

func NewRefundService(repo *Repository) *RefundService {
	return &RefundService{repo: repo}
}

// Refund 退单：用户主动退或系统超时退
func (s *RefundService) Refund(ctx context.Context, req RefundRequest) error {
	if req.OutTradeNo == "" {
		return errors.New("out_trade_no is required")
	}

	order, err := s.repo.FindByOutTradeNo(ctx, req.OutTradeNo)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}
	if order.Status == "refunded" {
		return nil // 幂等
	}
	if order.Status == "expired" {
		return nil // 幂等
	}
	if order.Status != "paid" && order.Status != "locked" {
		return errors.New("order status does not allow refund")
	}

	return s.repo.MarkRefunded(ctx, req.OutTradeNo)
}
