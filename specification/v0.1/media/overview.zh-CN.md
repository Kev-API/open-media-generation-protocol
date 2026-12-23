# 五类媒体能力速查

[核心协议](../overview.zh-CN.md) · [英文规范](overview.md) · [模型能力声明](../capabilities.md) · [完整结果样例](results.md)

五类媒体共用 `POST /v1/generations`，按创作目标选七种操作。本文是 `v0.1.0-draft` 的中文导读。示例使用虚构模型，具体接口以英文草案为准。

## 先选操作

| 类别 | 操作 | 输入角色 | 主产物与统计 |
|---|---|---|---|
| [图片](image.md) | `image.generate`、`image.edit` | 生成用 `prompt` 或参考图，编辑必须有一张 `source_image`，可选 `mask` | `image`，按成功主图张数统计 `image_count` |
| [视频](video.md) | `video.generate`、`video.edit` | 文本、首尾帧、参考素材，编辑必须有一个 `source_video` | `video`，按实际秒数统计 `video_seconds` |
| [音乐](music.md) | `music.generate` | `prompt` 描述风格，`lyrics` 提供歌词，可选 `reference_audio` | `audio`，按主曲秒数统计 `audio_seconds` |
| [语音](speech.md) | `speech.synthesize` | 一段 `script` 原文，音色用 `parameters.voice`，参考音色须单独授权 | `audio`，按朗读秒数统计 `audio_seconds` |
| [音效](sound-effects.md) | `audio.generate` | `prompt` 描述声音，可选 `reference_audio` | `audio`，按单次播放秒数统计 `audio_seconds` |

## 再查模型能力

1. 请求 `GET /v1/models/{id}/capabilities`，在 `operations[]` 中找到目标操作。检查 `output_roles`，只有 `min_per_item` 至少为 1 才能依赖该文件一定存在于成功项中。
2. 每条输入显式携带 `type` 和 `role`。文本用 `text`，媒体按模型声明选择 `asset_id` 或 HTTPS `url`，二者只能传一个。文件类型受对应方向的 MIME 列表约束。
3. 只把 `input` 和实际传入的 `parameters` 交给 `request_schema` 校验。`model`、`operation`、`metadata` 和 `webhook` 仍位于提交请求的顶层。新建任务前由服务端复核。组合不合法时返回 `422 invalid_input` 和字段路径。
4. 默认异步。需要短等时使用 `Prefer: wait=N`，上限 120 秒。断线先凭 ID 或[原幂等键](../idempotency.md)找回任务，重放须保留原始请求。

[示例视频模型](video-capability.md)支持纯文本、首帧或首尾帧、参考图三种模式。传尾帧必须有首帧。示例模型拒绝把首帧和参考图混用，其他模型以各自声明为准。

## 最后按索引读取

- [四张图成功三张](results.md#four-images-one-filtered)时，`partial` 保留 `0、1、3`，`item_errors` 标出失败项 `2`。只统计三张。选中第 0 和第 3 项即可[复用为视频首尾帧](video.md#generate-from-frames)。
- [五秒视频附带音轨、尾帧和字幕](results.md#one-video-four-files)时，四个文件共用 `index=0`，只有 `role=primary` 的主视频计入 `video_seconds`。可重复的分轨通过 `label` 区分。
- 图片文件返回 `width_pixels` 与 `height_pixels`。音视频文件返回实际 `duration_seconds`，允许小数。所有终态均有 `usage`，失败和取消时相应度量为零。服务商另行规定扣费与退款。

每个操作都有可接受和应拒绝的请求。旧示例迁移时须补齐 `role`，统一使用 `output_format` 与 `duration_seconds`。能力判断从参数列表改为校验完整的操作输入。
