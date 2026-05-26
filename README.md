# Golang 支付系统（示例）

一个轻量的支付系统示例，提供基础支付交易能力：

- 创建支付单
- 查询支付单
- 查询支付单列表
- 支付成功（capture）
- 退款（refund）

## 运行

```bash
go run ./cmd/server
```

默认监听：`http://localhost:8080`

## API

### 健康检查
- `GET /health`

### 创建支付
- `POST /payments`

请求示例：

```json
{
  "order_id": "order_1001",
  "user_id": "user_001",
  "amount": 1999,
  "currency": "cny",
  "method": "card"
}
```

### 查询支付
- `GET /payments/{id}`

### 查询列表
- `GET /payments`

### 捕获支付（置为 succeeded）
- `POST /payments/{id}/capture`

### 退款（仅 succeeded 可退款）
- `POST /payments/{id}/refund`

## 说明

- 该项目使用内存存储（重启后数据丢失）。
- 金额字段 `amount` 使用最小货币单位（例如分）。
