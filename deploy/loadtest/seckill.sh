#!/bin/bash
# FeedMall 秒杀锁单压测脚本
# 用法: ./deploy/loadtest/seckill.sh

BASE=${1:-http://localhost:8080}
RATE=${2:-50}
DURATION=${3:-10s}

echo "压测目标: $BASE/api/v1/order/lock"
echo "并发: $RATE/s, 时长: $DURATION"
echo ""

# 先初始化库存
docker compose exec -T redis redis-cli -a 123456 SET "v1:feedmall:stock:G001" 10000 > /dev/null 2>&1

# 用 vegeta 压测
for i in $(seq 1 ${DURATION%s}); do
  for j in $(seq 1 $RATE); do
    echo "POST $BASE/api/v1/order/lock" &
    echo "Content-Type: application/json" &
    echo '{"goods_id":"G001","out_trade_no":"LOAD-'$i-$j'","user_id":'$j'}' &
  done
  sleep 1
done | vegeta attack -rate=$RATE -duration=$DURATION | vegeta report

echo ""
echo "压测完成。查看指标: http://localhost:8080/metrics"
echo "Grafana: http://localhost:3000 (admin/admin)"
