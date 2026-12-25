# OMGP B1 可靠性补强

**状态**：2026-12-25，受控验收通过。接口契约和客户端见 B5。

## 决策

保持默认异步、稳定 Generation ID、幂等键、attempt ID、启动前过期和执行中取消。Provider 的取消是最佳努力，未知提交必须先核查，不得无证据重复创建。

Webhook 继续使用 event ID、revision、签名、至少一次投递和重复/乱序容忍。补充统一的投递查询与人工重投端点。重投复用原 event ID、终态 revision 和正文，不能创建新 Generation 或重复结算。

## 端点

```text
GET  /v1/webhook-destinations/{id}/deliveries
GET  /v1/webhook-destinations/{id}/deliveries/{event_id}
POST /v1/webhook-destinations/{id}/deliveries/{event_id}/redeliver
```

查询只返回投递元数据。签名密钥、正文、提示词、输入地址和媒体地址不得返回。端点必须项目隔离、鉴权和审计。

## 验收

黑盒测试覆盖重复回调、乱序回调、人工重投、禁用目的地、活动租约、未知提交和取消竞态。协议规范见 `specification/v0.1/webhooks.md`。
