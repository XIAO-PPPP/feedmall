# FeedMall

FeedMall 是一个微服务架构的 Feed 秒杀商城（视频 + 商品 + 秒杀），基于 Go + Gin 构建，拆分为 4 个微服务 + API 网关，集成 Prometheus + Grafana 可观测体系。

## 技术栈

| 维度 | 组件 |
|------|------|
| 语言 | Go 1.24 |
| HTTP 框架 | Gin |
| ORM | GORM |
| 数据库 | MySQL 8.0 |
| 缓存 / 分布式锁 / 限购 | Redis 7 |
| 消息队列 | RabbitMQ |
| 鉴权 | JWT（Access + Refresh Token，支持软硬鉴权） |
| 可观测 | Prometheus + Grafana + pprof + RequestID 链路追踪 |
| 部署 | Docker Compose（13 个容器一键启动） |
| 负载测试 | vegeta |

## 微服务架构

```
                  ┌─────────────────────────────┐
                  │     gateway :8080             │   统一入口，路由分发
                  └──────┬──────────────────────┘
                         │
    ┌────────┬───────────┼───────────┬──────────┐
    ▼        ▼           ▼           ▼          ▼
feed-svc  prod-svc   order-svc   user-svc    backend
 :8081     :8082       :8083       :8084       :8085
Feed流    商品/秒杀    订单/支付    账号/社交    Worker调度

共享: MySQL :3307  Redis :6379  RabbitMQ :5672
监控: Prometheus :9090  Grafana :3000
```

## 功能模块

| 模块 | 功能 |
|------|------|
| 用户服务 | 注册、登录、Refresh Token、改名、改密、登出、头像上传、个人简介 |
| 商品服务 | 商品 CRUD、秒杀活动管理、秒杀状态 Redis 缓存、批量查询接口 |
| 订单服务 | 秒杀锁单（幂等 + 分布式锁 + 库存扣减 + 限购）、结算、退单、支付超时自动退 |
| Feed 服务 | 四种商品 Feed 流——最新、热门（Redis ZSet）、附近（Redis GEO）、关注、冷热分离、游标分页 |
| 网关 | 请求路由分发、RequestID 注入、/metrics 指标暴露 |
| 社交 | 关注、取关、粉丝列表、关注列表、粉丝/关注计数 |
| 工程 | Docker Compose 13 容器一键启动、微服务独立部署、限流、pprof、健康检查、RequestID 链路追踪 |

## 新手上手

### 前置要求

- Docker Desktop（WSL2/Linux/macOS 均可）
- Go 1.24+（仅本地开发需要）
- 确保 3307 / 6379 / 5672 / 8080 端口未被占用

### 启动项目

```bash
# 1. 进入项目目录
cd feedsystem_video_go

# 2. 创建环境变量文件
cp .env.example .env

# 3. 一键启动全部 13 个容器
docker compose up -d --build

# 4. 检查所有容器是否健康
docker compose ps
# 所有容器 STATUS 都应显示 (healthy)
```

### 第一个请求

```bash
# 确认网关正常
curl http://localhost:8080/healthz
# → {"service":"gateway","status":"ok"}

# 创建第一个商品
curl -X POST http://localhost:8080/api/v1/admin/products \
  -H "Content-Type: application/json" \
  -d '{"goods_id":"P001","name":"测试商品","original_price":"99.00","store_id":"S1","store_name":"Demo店铺"}'
# → 201 Created

# 看商品 Feed
curl http://localhost:8080/api/v1/feed/products/newest
# → 返回刚才创建的商品
```

### 本地开发（不用 Docker）

```bash
# 1. 启动依赖
docker compose up -d mysql redis rabbitmq

# 2. 启动网关（终端 1）
cd backend
CONFIG_PATH=configs/config.compose-local.yaml go run ./cmd/gateway

# 3. 启动各个微服务（终端 2-5）
SERVER_PORT=8081 go run ./cmd/feed-service
SERVER_PORT=8082 go run ./cmd/product-service
SERVER_PORT=8083 go run ./cmd/order-service
SERVER_PORT=8084 go run ./cmd/user-service
```

### 停服与清理

```bash
docker compose down          # 停止所有容器，保留数据
docker compose down -v       # 停止并删除所有数据（数据库、Redis、上传文件）
```

## 核心设计亮点

| 维度 | 设计 | 说明 |
|------|------|------|
| 幂等性 | 全链路幂等 | Domain 校验 → DB 唯一索引兜底 → Application 竞态回查 → HTTP 201/200 区分新建/重放 |
| 秒杀锁单 | 分布式锁 + Redis 库存 | SETNX 互斥锁 → DecrBy 原子库存扣减 → 失败回滚 → 限购检查 |
| 降级策略 | MQ 不可用直写 DB | 点赞/评论异步优先，MQ 失败自动降级为事务直写 |
| 冷热分离 | Redis ZSET + MySQL | Feed 热数据走 Redis ZSET，冷数据回源 MySQL，拼接返回 |
| 热榜 | 分钟桶 + ZUNIONSTORE | 热度写入分散到 60 个分钟桶，查询时聚合快照分页 |
| 缓存架构 | L1 本地 → L2 Redis → L3 MySQL | 三级缓存 + singleflight 防击穿 + 主动失效 |
| 鉴权自愈 | Redis → MySQL 回退 | 鉴权优先查 Redis 缓存，未命中回源 MySQL 并自动回填 |
| Repository 接口 | 依赖反转 | Service 依赖 Repository 接口而非具体实现，可 Mock 测试 |
| Functional Options | 可选依赖注入 | Redis/MQ 通过 Options 注入，不传则自动降级 |
| 微服务拆分 | 按业务领域 | Feed / 商品 / 订单 / 用户 各自独立进程，独立部署 |

## Docker Compose 一键启动

```bash
docker compose up -d --build
```

启动后 13 个容器：

| 服务 | 端口 | 说明 |
|------|------|------|
| gateway | `:8080` | API 网关，统一入口 |
| feed-service | `:8081` | Feed 流服务 |
| product-service | `:8082` | 商品 + 秒杀服务 |
| order-service | `:8083` | 订单 + 支付服务 |
| user-service | `:8084` | 账号 + 社交服务 |
| backend | `:8085` | 原有单体（Worker 调度） |
| worker | - | 异步消费者 |
| frontend | `:5173` | 前端页面 |
| prometheus | `:9090` | 指标采集 |
| grafana | `:3000` | 监控仪表盘（`admin` / `admin`） |
| mysql | `:3307` | MySQL（`root` / `123456`, DB `feedsystem`） |
| redis | `:6379` | Redis（密码 `123456`） |
| rabbitmq | `:5672` `:15672` | RabbitMQ（管理台 `admin` / `password123`） |

## 本地开发

```bash
# 启动基础设施
docker compose up -d mysql redis rabbitmq

# 各个微服务（可单独启动）
cd backend
CONFIG_PATH=configs/config.compose-local.yaml go run ./cmd/gateway
CONFIG_PATH=configs/config.compose-local.yaml SERVER_PORT=8081 go run ./cmd/feed-service
CONFIG_PATH=configs/config.compose-local.yaml SERVER_PORT=8082 go run ./cmd/product-service
CONFIG_PATH=configs/config.compose-local.yaml SERVER_PORT=8083 go run ./cmd/order-service
CONFIG_PATH=configs/config.compose-local.yaml SERVER_PORT=8084 go run ./cmd/user-service
```

## 接口清单

### 用户服务 `/api/v1/account`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/register` | 否 | 注册（限流 5次/时/IP） |
| POST | `/login` | 否 | 登录，返回 access_token + refresh_token |
| POST | `/refresh` | 否 | 刷新 access_token |
| POST | `/findByID` | 否 | 按 ID 查用户 |
| POST | `/findByUsername` | 否 | 按用户名查 |
| POST | `/getProfile` | 否 | 用户主页 |
| POST | `/changePassword` | 否 | 改密码 |
| POST | `/logout` | JWT | 登出（失效双 token） |
| POST | `/rename` | JWT | 改名（换新 token） |
| POST | `/uploadAvatar` | JWT | 上传头像 |
| POST | `/updateProfile` | JWT | 更新简介/头像 |

### 社交 `/api/v1/social`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/follow` | JWT | 关注 |
| POST | `/unfollow` | JWT | 取关 |
| POST | `/getAllFollowers` | JWT | 粉丝列表 |
| POST | `/getAllVloggers` | JWT | 关注列表 |
| POST | `/getCounts` | JWT | 粉丝/关注计数 |

### 商品 Feed `/api/v1/feed/products`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/newest` | 否 | 最新上架商品 |
| GET | `/hot` | 否 | 热门商品（ZSet 排行降级 DB） |
| GET | `/nearby?lng=&lat=` | 否 | 附近商品（Redis GEO 降级 DB） |
| GET | `/following` | JWT | 关注店铺新品 |

### 商品 `/api/v1/products`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/` | 否 | 商品列表（含秒杀状态） |
| GET | `/:goods_id/seckill-status` | 否 | 商品秒杀状态 |

### 订单 `/api/v1/order`

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/lock` | 否 | 秒杀锁单（幂等，201 新建 / 200 已有） |
| POST | `/settle` | 否 | 结算（支付回调触发） |
| POST | `/refund` | 否 | 退单 |
| GET | `/:out_trade_no` | 否 | 查单 |

### 管理员 `/api/v1/admin`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/products` | 创建商品 |
| PUT | `/products/:goods_id` | 更新商品 |
| DELETE | `/products/:goods_id` | 删除商品 |
| POST | `/seckill` | 创建秒杀活动 |
| GET | `/seckill` | 秒杀活动列表 |

### 内部接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/internal/products/batch` | 批量查商品详情（Feed 服务调用） |

### 可观测

| 服务 | 端点 | 说明 |
|------|------|------|
| 所有服务 | `GET /healthz` | 健康检查（含 `request_id`） |
| 所有服务 | `GET /metrics` | Prometheus 指标（QPS、延迟、活跃连接数） |
| Prometheus | `:9090` | 指标采集与查询 |
| Grafana | `:3000` | `admin`/`admin`，需手动添加 Prometheus 数据源 `http://prometheus:9090` |

## 快速验证

```bash
# 1. 创建商品
curl -X POST http://localhost:8080/api/v1/admin/products \
  -H "Content-Type: application/json" \
  -d '{"goods_id":"G001","name":"iPhone 17","original_price":"6999.00","store_id":"S1","store_name":"Apple旗舰店"}'

# 2. 创建秒杀活动
curl -X POST http://localhost:8080/api/v1/admin/seckill \
  -H "Content-Type: application/json" \
  -d '{"activity_id":1001,"goods_id":"G001","seckill_price":"9.90","stock_total":100,"start_time":"2026-01-01 00:00:00","end_time":"2026-12-31 23:59:59","valid_minutes":30}'

# 3. 浏览 Feed
curl http://localhost:8080/api/v1/feed/products/newest

# 4. 秒杀锁单
docker compose exec redis redis-cli -a 123456 SET "v1:feedmall:stock:G001" 100
curl -X POST http://localhost:8080/api/v1/order/lock \
  -H "Content-Type: application/json" \
  -d '{"goods_id":"G001","out_trade_no":"ORDER-001","user_id":1}'

# 5. 结算
curl -X POST http://localhost:8080/api/v1/order/settle \
  -H "Content-Type: application/json" \
  -d '{"out_trade_no":"ORDER-001"}'

# 6. 幂等验证（重复锁单返回已有订单）
curl -X POST http://localhost:8080/api/v1/order/lock \
  -H "Content-Type: application/json" \
  -d '{"goods_id":"G001","out_trade_no":"ORDER-001","user_id":1}'
# → HTTP 200 (created: false)
```

## 压测

```bash
# 安装 vegeta
go install github.com/tsenart/vegeta/v12@latest

# 运行压测（50 QPS × 10s，3 个场景）
bash deploy/loadtest/run.sh

# 更高压力
bash deploy/loadtest/run.sh http://localhost:8080 200 30s
```

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `JWT_SECRET` | `feedsystem-dev-secret-key` | JWT 签名密钥 |
| `MYSQL_ROOT_PASSWORD` | `123456` | MySQL root 密码 |
| `MYSQL_DATABASE` | `feedsystem` | MySQL 数据库名 |
| `REDIS_PASSWORD` | `123456` | Redis 密码 |
| `RABBITMQ_USER` / `RABBITMQ_PASS` | `admin` / `password123` | RabbitMQ 账号 |
| `GATEWAY_PORT` | `8080` | 网关监听端口 |

## 项目结构

```
├── backend/
│   ├── cmd/
│   │   ├── main.go              # 原有单体 API
│   │   ├── worker/main.go       # 异步 Worker
│   │   ├── gateway/main.go      # API 网关
│   │   ├── feed-service/main.go # Feed 微服务
│   │   ├── product-service/     # 商品微服务
│   │   ├── order-service/       # 订单微服务
│   │   └── user-service/        # 用户微服务
│   ├── internal/
│   │   ├── account/             # 用户模块
│   │   ├── product/             # 商品 + 秒杀模块
│   │   ├── order/               # 订单 + 支付模块
│   │   ├── feed/                # Feed 流 + 4 种商品 Feed
│   │   ├── social/              # 社交模块
│   │   ├── video/               # 视频模块（保留）
│   │   ├── db/                  # 数据库初始化 + AutoMigrate
│   │   ├── http/                # 路由定义（gateway + 各服务 router）
│   │   ├── middleware/          # JWT / 限流 / Redis / 指标
│   │   └── config/              # 配置加载（YAML + 环境变量覆盖）
│   └── configs/                 # YAML 配置文件
├── deploy/
│   ├── prometheus/prometheus.yml
│   ├── grafana/dashboards/
│   └── loadtest/run.sh
├── docker-compose.yml
└── Feed秒杀商城-改造步骤.md
```

## 许可证

MIT
