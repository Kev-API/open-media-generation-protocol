# Open Media Generation Protocol

一套用于图片、视频、音乐、语音和音效的开放协议。提交生成任务，跟踪状态，再下载产物或将其用作下一次生成的素材。

**v0.1.0-draft · 尚未发布** · [English](README.md) · [AI Agent 指南](ai-context.md) · [分类调用指南](guides/README.md) · [OpenAPI](specification/v0.1/openapi/openapi.yaml) · [兼容性测试](compatibility/README.md) · [版本规则](specification/versioning.md) · [参与贡献](CONTRIBUTING.md) · [Apache-2.0](LICENSE)

## 运行和接入官方实现

使用[独立网关](gateway/README.md)启动带 PostgreSQL 和模拟渠道的本地服务，安装 [Python 或 TypeScript SDK](sdk/README.md) 调用。已有服务嵌入时，先看[执行流程](docs/v1/engineering/implementation.md)和[适配矩阵](docs/v1/engineering/adapter-matrix.md)。当前实现覆盖部分协议能力，默认关闭付费派发。部署前请核对[候选版本清单](docs/v1/engineering/release-candidate.md)。

## 从提示词到一张图片

下面用虚构 ID 演示调用流程。实际接入需要服务商提供的 `BASE_URL`、鉴权信息和可用模型。仓库同时提供[零依赖本地模拟服务](simulator/README.md)，用于离线演练协议流程。

**1. 提交生图请求。** 先查看[模型支持的输入](specification/v0.1/capabilities.md)。每次新建任务都使用新的 `REQUEST_KEY`。将它和请求内容一起保存，方便应答丢失后恢复。

```sh
curl --include "$BASE_URL/v1/generations" \
  -H "Authorization: Bearer $API_KEY" \
  -H "OMGP-Version: v0.1.0-draft" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $REQUEST_KEY" \
  --data '{
    "model": "demo-image",
    "operation": "image.generate",
    "input": [{"type": "text", "role": "prompt", "text": "A lighthouse at dawn"}],
    "parameters": {"count": 1}
  }'
```

**2. 保存任务 ID。** 默认异步受理，返回 `202 Accepted`、`Location`、正整数 `Retry-After` 和已受理任务快照。此时图片仍在队列中。`202` 表示已受理，不代表生成完成。

```json
{
  "id": "gen_1",
  "object": "generation",
  "model": "demo-image",
  "operation": "image.generate",
  "status": "queued",
  "revision": 1,
  "created_at": "2026-12-23T08:00:00Z",
  "updated_at": "2026-12-23T08:00:00Z",
  "deadline_at": "2026-12-23T08:30:00Z",
  "outputs": []
}
```

**3. 查询进度。** 使用返回的 ID，逐步延长轮询间隔。即使 HTTP 查询成功，任务也可能仍在运行或已失败。

```sh
curl "$BASE_URL/v1/generations/gen_1" \
  -H "Authorization: Bearer $API_KEY" \
  -H "OMGP-Version: v0.1.0-draft"
```

```json
{
  "id": "gen_1",
  "object": "generation",
  "model": "demo-image",
  "operation": "image.generate",
  "status": "succeeded",
  "revision": 4,
  "created_at": "2026-12-23T08:00:00Z",
  "updated_at": "2026-12-23T08:00:04Z",
  "deadline_at": "2026-12-23T08:30:00Z",
  "finished_at": "2026-12-23T08:00:04Z",
  "progress": 100,
  "outputs": [
    {"id": "asset_1", "index": 0, "type": "image", "role": "primary", "mime_type": "image/png", "width_pixels": 1024, "height_pixels": 1024}
  ],
  "usage": {"image_count": 1}
}
```

**4. 使用生成结果。** 按类型与用途选出主图。可以下载文件，也可以把它的 ID 作为 `asset_id` 传给支持首帧输入的视频模型。

```sh
curl --fail "$BASE_URL/v1/assets/asset_1/content" \
  -H "Authorization: Bearer $API_KEY" \
  -H "OMGP-Version: v0.1.0-draft" \
  --output lighthouse.png
```

## 按目标选择操作

| 目标 | 操作 | 常用输入 |
|---|---|---|
| 生成或编辑图片 | `image.generate`、`image.edit` | 提示词、参考图或原图 |
| 生成或编辑视频 | `video.generate`、`video.edit` | 提示词、首尾帧或原视频 |
| 创作音乐 | `music.generate` | 风格描述与可选歌词 |
| 朗读文稿 | `speech.synthesize` | 文本与音色 |
| 制作音效 | `audio.generate` | 声音或场景描述 |

五类操作共用一个提交入口。组合素材前，先查看所选模型的操作 Schema、输入角色和能力声明。可从[媒体能力中文速查](specification/v0.1/media/overview.zh-CN.md)进入各类别规则。

## 继续阅读

- **本地运行**可以使用[cURL、Python 和 TypeScript 示例](examples/README.md)。执行 `./scripts/run-local.sh` 会启动内存模拟服务，并检查能力发现、异步提交、按键恢复、轮询和产物下载。
- **验证兼容性**可运行 `npm ci && npm test`，详见[兼容性套件](compatibility/README.md)。默认只连接本地模拟服务。单独的命令可以指向专用服务商测试环境。
- **按场景查阅**[快速开始](guides/quickstart.md)、[生图](guides/images.md)、[视频](guides/video.md)、[音频](guides/audio.md)、[恢复任务](guides/track-and-recover.md)和[事件回调](guides/events-and-webhooks.md)。
- **集成实现**可从[OpenAPI 3.1 契约](specification/v0.1/openapi/openapi.yaml)生成 HTTP 客户端。提交前仍需读取所选模型的实时能力，并按其 Schema 校验具体输入。虚构样例按场景放在[规范样例目录](specification/v0.1/examples/)。
- **应用开发者**可以查阅[任务调用指南](ai-context.md)，了解轮询、限时等待和重试行为。
- **AI Agent** 可从[文档索引](llms.txt)开始。维护仓库时请阅读[工程约定](AGENTS.md)。
- **服务商**可查阅[核心规范](specification/v0.1/overview.zh-CN.md)、[部分成功与混合产物样例](specification/v0.1/media/results.md)，或[提交互操作场景](CONTRIBUTING.md)。

[变更记录](CHANGELOG.md) · [安全反馈](SECURITY.md)

由 [Kev API](https://kevapi.com) 发起和维护。
