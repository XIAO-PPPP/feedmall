package order

import (
	"context"
	"log"
	"time"
)

// StartTimeoutScanner 支付超时扫描——每 30 秒扫一次过期订单并自动退单。
// 替代 GroupBuy 的 RocketMQ 延迟消息，用定时扫描实现。
func StartTimeoutScanner(repo *Repository, refundSvc *RefundService) {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			processTimeoutOrders(repo, refundSvc)
		}
	}()
}

func processTimeoutOrders(repo *Repository, refundSvc *RefundService) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	orders, err := repo.ListExpiredLocked(ctx, 100)
	if err != nil {
		log.Printf("[timeout] scan expired orders failed: %v", err)
		return
	}

	for _, o := range orders {
		_ = refundSvc.Refund(ctx, RefundRequest{
			OutTradeNo: o.OutTradeNo,
			Reason:     "payment timeout",
			UserID:     o.UserID,
		})
		if o.Status == "refunded" {
			log.Printf("[timeout] auto refunded order: %s", o.OutTradeNo)
		}
	}
}
