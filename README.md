# 云选商城 · 订单中心

云选商城订单域的后端与前端服务。

| 服务 | 说明 | 端口 |
|---|---|---|
| api-gateway | API 网关：统一鉴权与路由 | 8000 |
| mall-web | 商城前端：H5 / PC 页面渲染 | 3000 |
| order-service | 订单服务：下单、订单状态流转 | 8080 |
| payment-service | 支付服务：支付单创建与回调对账 | 8081 |
| inventory-service | 库存服务：库存锁定与扣减 | 8082 |
| notify-service | 消息通知：短信、站内信推送 | 8083 |
| coupon-service | 优惠券服务：领券、核销与叠加规则 | 8084 |

## 构建

```bash
make build SERVICE=order-service
docker build --build-arg service=order-service -t order-service .
```

部署使用 Helm，各服务的 Values 位于 `values/<service>.yaml`。
