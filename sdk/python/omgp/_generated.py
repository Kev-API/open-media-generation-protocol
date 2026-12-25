# Generated from OpenAPI. Run node sdk/generate.mjs.
from __future__ import annotations
from typing import Any, Literal, NotRequired, TypedDict
VERSION = "v0.1.0-draft"
ROUTES = {
  "getModelCapabilities": [
    "GET",
    "/v1/models/{id}/capabilities"
  ],
  "createGeneration": [
    "POST",
    "/v1/generations"
  ],
  "listGenerations": [
    "GET",
    "/v1/generations"
  ],
  "getGenerationByKey": [
    "GET",
    "/v1/generations/by-key"
  ],
  "getGeneration": [
    "GET",
    "/v1/generations/{id}"
  ],
  "cancelGeneration": [
    "POST",
    "/v1/generations/{id}/cancel"
  ],
  "streamGenerationEvents": [
    "GET",
    "/v1/generations/{id}/events"
  ],
  "uploadAsset": [
    "POST",
    "/v1/assets"
  ],
  "getAsset": [
    "GET",
    "/v1/assets/{id}"
  ],
  "downloadAsset": [
    "GET",
    "/v1/assets/{id}/content"
  ],
  "createWebhookDestination": [
    "POST",
    "/v1/webhook-destinations"
  ],
  "listWebhookDestinations": [
    "GET",
    "/v1/webhook-destinations"
  ],
  "getWebhookDestination": [
    "GET",
    "/v1/webhook-destinations/{id}"
  ],
  "deleteWebhookDestination": [
    "DELETE",
    "/v1/webhook-destinations/{id}"
  ],
  "listWebhookDeliveries": [
    "GET",
    "/v1/webhook-destinations/{id}/deliveries"
  ],
  "getWebhookDelivery": [
    "GET",
    "/v1/webhook-destinations/{id}/deliveries/{event_id}"
  ],
  "redeliverWebhook": [
    "POST",
    "/v1/webhook-destinations/{id}/deliveries/{event_id}/redeliver"
  ],
  "verifyWebhookDestination": [
    "POST",
    "/v1/webhook-destinations/{id}/verify"
  ],
  "rotateWebhookSecret": [
    "POST",
    "/v1/webhook-destinations/{id}/rotate-secret"
  ]
}
IdempotencyKey = str

class MediaSource(TypedDict):
    type: Literal["image", "video", "audio", "file"]
    role: str
    asset_id: NotRequired[str]
    url: NotRequired[str]

class TextInput(TypedDict):
    type: Literal["text"]
    role: str
    text: str
Input = TextInput | MediaSource

class OutputReference(TypedDict):
    id: str
    index: int
    type: Literal["image", "video", "audio", "file"]
    role: str
    label: NotRequired[str]
    mime_type: str
    size_bytes: NotRequired[int]
    width_pixels: NotRequired[int]
    height_pixels: NotRequired[int]
    duration_seconds: NotRequired[float]
    url: NotRequired[str]
    url_expires_at: NotRequired[str]

class ProblemDetail(TypedDict):
    type: str
    title: str
    status: int
    detail: str
    instance: str
    code: str
    retryable: bool
    param: NotRequired[str]
    request_id: str

class ExecutionError(TypedDict):
    type: str
    code: Literal["invalid_input", "content_filtered", "invalid_output", "upstream_error", "internal_error", "execution_timeout", "all_items_failed", "item_cancelled"]
    message: str
    param: NotRequired[str]

class ItemError(TypedDict):
    index: int
    error: ExecutionError

class Usage(TypedDict):
    image_count: NotRequired[int]
    video_seconds: NotRequired[float]
    audio_seconds: NotRequired[float]

class Generation(TypedDict):
    id: str
    object: Literal["generation"]
    model: str
    operation: Literal["image.generate", "image.edit", "video.generate", "video.edit", "music.generate", "speech.synthesize", "audio.generate"]
    status: Literal["queued", "running", "succeeded", "partial", "failed", "cancelled"]
    revision: int
    created_at: str
    updated_at: str
    deadline_at: str
    finished_at: NotRequired[str]
    progress: NotRequired[int]
    outputs: list[OutputReference]
    item_errors: NotRequired[list[ItemError]]
    error: NotRequired[ExecutionError]
    cancel_requested: NotRequired[bool]
    usage: NotRequired[Usage]
    metadata: NotRequired[dict[str, Any]]

class Asset(TypedDict):
    id: str
    object: Literal["asset"]
    type: Literal["image", "video", "audio", "file"]
    mime_type: str
    size_bytes: int
    width_pixels: NotRequired[int]
    height_pixels: NotRequired[int]
    duration_seconds: NotRequired[float]
    created_at: str
    expires_at: str | None
    url: NotRequired[str]
    url_expires_at: NotRequired[str]

class OperationCapability(TypedDict):
    operation: Literal["image.generate", "image.edit", "video.generate", "video.edit", "music.generate", "speech.synthesize", "audio.generate"]
    input_types: list[Literal["text", "image", "video", "audio", "file"]]
    request_schema: dict[str, Any]
    input_mime_types: NotRequired[dict[str, Any]]
    output_mime_types: NotRequired[dict[str, Any]]
    output_roles: list[dict[str, Any]]
    features: list[str]

class Capabilities(TypedDict):
    model: str
    operations: list[OperationCapability]
    asset_upload: bool

class GenerationPage(TypedDict):
    data: list[Generation]
    next_cursor: str | None

class WebhookDestination(TypedDict):
    id: str
    url: str
    status: Literal["pending", "active", "disabled"]
    created_at: str

class WebhookChallengeResponse(TypedDict):
    challenge: str

class GenerationCreate(TypedDict):
    model: str
    operation: Literal["image.generate", "image.edit", "video.generate", "video.edit", "music.generate", "speech.synthesize", "audio.generate"]
    input: list[Input]
    parameters: NotRequired[dict[str, Any]]
    metadata: NotRequired[dict[str, Any]]
    webhook: NotRequired[dict[str, Any]]

class WebhookDestinationWithSecret(TypedDict):
    id: str
    url: str
    status: Literal["pending", "active", "disabled"]
    created_at: str
    secret: str

class WebhookDelivery(TypedDict):
    id: str
    destination_id: str
    attempts: int
    next_at: str
    last_status: NotRequired[int]
    last_class: NotRequired[str]
    delivered_at: NotRequired[str]
    created_at: str
    updated_at: str

class WebhookDeliveryPage(TypedDict):
    data: list[WebhookDelivery]
    next_cursor: str | None
