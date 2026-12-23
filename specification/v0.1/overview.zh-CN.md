# 核心协议 · v0.1.0-draft

[英文契约](overview.md) · [中文版快速开始](../../README.zh-CN.md) · [测试场景](review.md)

**本稿尚未发布，也没有可供调用的线上服务。以下英文规范为契约来源，中文版供理解。**

客户端只需要理解一种生成任务资源，不需要把 HTTP 长等待当作任务生命周期。

## 快速判断

| 遇到的问题 | 查看规则 |
|---|---|
| 我能否按所选参数组合素材？ | [模型能力与输入校验](capabilities.md)、[五类媒体规范](media/overview.zh-CN.md) |
| 默认异步如何受理？能否短暂等待？ | [任务创建与限时等待](generations.md) |
| POST 回执丢了，怎样找回同一个任务？ | [幂等与恢复](idempotency.md) |
| 取消与生成完成同时发生，谁生效？ | [状态机和终态](lifecycle.md) |
| 生成文件、下载链接和任务记录如何过期？ | [Asset 资源访问](assets.md) |
| 客户端应该如何解析错误和重试？ | [错误码](errors.md) |
| 如何断线后继续接收状态？ | [SSE 事件](events.md) |
| 如何安全验收服务端回调？ | [已验证的 Webhook](webhooks.md) |

## 最重要的约定

1. **创建 Generation 前检查模型能力。** 先确认输入角色和参数能否组合，服务端仍须独立校验。
2. **默认异步。** 客户端尽早获得可恢复的资源 ID，不应同步保持连接直到长视频完成。
3. **限时等待不创建另一条任务。** `Prefer: wait=N` 最多等待 120 秒。等待结束仍在运行时，返回同一 Generation。
4. **重复提交必须携带原始幂等键和原始请求。** 同键同意图返回原资源。同键不同内容返回冲突。
5. **断线后先找回原任务。** 凭已知 ID 查询，或凭幂等键找回资源。
6. **取消需要确认。** 提交取消请求后，原任务仍可能成功或部分成功。
7. **读取与下载都需要授权。** Asset ID 是稳定身份，签名下载链接是会变化且会到期的临时访问凭证。
8. **SSE 与回调的用途不同。** SSE 跟踪每次 revision 变化。Webhook 只通知一次终态并可能重试，必须按事件 ID 去重，必要时重读 Generation。

## 常用接口

| 动作 | 路径 | 要点 |
|---|---|---|
| 提交 | `POST /v1/generations` | 必需 `Idempotency-Key`。先持久化任务和投递意图，再发送已受理回执。 |
| 查单个 | `GET /v1/generations/{id}` | 返回当前状态，包括执行中和失败。过期产物不会重写历史状态。 |
| 查提交状态 | `GET /v1/generations/by-key` | 用原 `Idempotency-Key`，只读恢复已受理资源。 |
| 查列表 | `GET /v1/generations` | 游标分页，同一调用方授权范围内可见。 |
| 请求取消 | `POST /v1/generations/{id}/cancel` | 幂等。返回当前或最终资源。 |
| 查模型能力 | `GET /v1/models/{id}/capabilities` | 不支持的能力或素材组合不得静默忽略。 |
| 订阅进度 | `GET /v1/generations/{id}/events` | 可选 SSE，重连按版本号恢复。 |
| 上传素材 | `POST /v1/assets` | 仅当 `asset_upload` 为真时可用。 |
| 查询与下载 | `GET /v1/assets/{id}`、`GET /v1/assets/{id}/content` | 查看媒体元数据或读取文件。 |
| 注册回调 | `POST /v1/webhook-destinations` | 可选 HTTPS 目标，先验证控制权。 |

## 状态简图

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> running
    queued --> cancelled
    queued --> failed
    running --> succeeded
    running --> partial
    running --> cancelled
    running --> failed
```

HTTP 200 表示本次请求成功，仍需检查 JSON 的 `status`。默认提交尽快返回 HTTP 202。`Prefer: wait=N` 在同一任务上限时等待，终态返回 200，等待结束仍活动则返回同一任务的 202 和 `Retry-After`。任务执行超时、文件保存期限和链接有效期是三种独立时间。

## 参考依据

协议采用 RFC 7240 限时等待、RFC 8785 请求规范化、RFC 9457 错误结构、Google AIP-151 长任务和 AIP-155 请求身份、CloudEvents 事件元信息、Standard Webhooks 签名及重试。具体取舍见[决策记录](decisions.md)。
