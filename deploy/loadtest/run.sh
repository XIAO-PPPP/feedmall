#!/bin/bash
# FeedMall 压测脚本 — 测 3 个核心接口
BASE=${1:-http://localhost:8080}
RATE=${2:-100}        # 每秒请求数
DURATION=${3:-10s}    # 持续时间

echo "========================================="
echo " FeedMall 压测"
echo " 目标: $BASE"
echo " 并发: ${RATE}/s  时长: $DURATION"
echo "========================================="
echo ""

# ---- 预置库存 ----
docker compose -f /home/pty/go/feedsystem_video_go/docker-compose.yml exec -T redis redis-cli -a 123456 SET "v1:feedmall:stock:G001" 100000 > /dev/null 2>&1

# ---- 场景 1: Feed 最新商品流 ----
echo "=== 场景 1: GET /api/v1/feed/products/newest ==="
echo "GET $BASE/api/v1/feed/products/newest" | \
  vegeta attack -rate=$RATE -duration=$DURATION | \
  vegeta report -type=text
echo ""

# ---- 场景 2: 商品列表 ----
echo "=== 场景 2: GET /api/v1/products ==="
echo "GET $BASE/api/v1/products" | \
  vegeta attack -rate=$RATE -duration=$DURATION | \
  vegeta report -type=text
echo ""

# ---- 场景 3: 秒杀锁单 ----
echo "=== 场景 3: POST /api/v1/order/lock (秒杀) ==="
TARGETS=$(mktemp)
for i in $(seq 1 200); do
  echo "POST $BASE/api/v1/order/lock"
  echo "Content-Type: application/json"
  echo "{\"goods_id\":\"G001\",\"out_trade_no\":\"LOAD-$i-$(date +%s)\",\"user_id\":$i}"
  echo ""
done > $TARGETS

vegeta attack -rate=$RATE -duration=$DURATION -targets=$TARGETS | \
  vegeta report -type=text
rm -f $TARGETS
echo ""

# ---- 查看指标 ----
echo "=== 压测后指标 ==="
echo "Gateway QPS:"
curl -s $BASE/metrics | grep feedmall_http_requests_total | head -5
