// Generated from OpenAPI. Run node sdk/generate.mjs.
export const VERSION = "v0.1.0-draft";
export const ROUTES = {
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
} as const;
export type IdempotencyKey = string;
export interface MediaSource {
  type: "image" | "video" | "audio" | "file";
  role: string;
  asset_id?: string;
  url?: string;
}
export interface TextInput {
  type: "text";
  role: string;
  text: string;
}
export type Input = TextInput | MediaSource;
export interface OutputReference {
  id: string;
  index: number;
  type: "image" | "video" | "audio" | "file";
  role: string;
  label?: string;
  mime_type: string;
  size_bytes?: number;
  width_pixels?: number;
  height_pixels?: number;
  duration_seconds?: number;
  url?: string;
  url_expires_at?: string;
}
export interface ProblemDetail {
  type: string;
  title: string;
  status: number;
  detail: string;
  instance: string;
  code: string;
  retryable: boolean;
  param?: string;
  request_id: string;
}
export interface ExecutionError {
  type: string;
  code: "invalid_input" | "content_filtered" | "invalid_output" | "upstream_error" | "internal_error" | "execution_timeout" | "all_items_failed" | "item_cancelled";
  message: string;
  param?: string;
}
export interface ItemError {
  index: number;
  error: ExecutionError;
}
export interface Usage {
  image_count?: number;
  video_seconds?: number;
  audio_seconds?: number;
}
export interface Generation {
  id: string;
  object: "generation";
  model: string;
  operation: "image.generate" | "image.edit" | "video.generate" | "video.edit" | "music.generate" | "speech.synthesize" | "audio.generate";
  status: "queued" | "running" | "succeeded" | "partial" | "failed" | "cancelled";
  revision: number;
  created_at: string;
  updated_at: string;
  deadline_at: string;
  finished_at?: string;
  progress?: number;
  outputs: Array<OutputReference>;
  item_errors?: Array<ItemError>;
  error?: ExecutionError;
  cancel_requested?: boolean;
  usage?: Usage;
  metadata?: Record<string, unknown>;
}
export interface Asset {
  id: string;
  object: "asset";
  type: "image" | "video" | "audio" | "file";
  mime_type: string;
  size_bytes: number;
  width_pixels?: number;
  height_pixels?: number;
  duration_seconds?: number;
  created_at: string;
  expires_at: string | null;
  url?: string;
  url_expires_at?: string;
}
export interface OperationCapability {
  operation: "image.generate" | "image.edit" | "video.generate" | "video.edit" | "music.generate" | "speech.synthesize" | "audio.generate";
  input_types: Array<"text" | "image" | "video" | "audio" | "file">;
  request_schema: Record<string, unknown>;
  input_mime_types?: Record<string, unknown>;
  output_mime_types?: Record<string, unknown>;
  output_roles: Array<Record<string, unknown>>;
  features: Array<string>;
}
export interface Capabilities {
  model: string;
  operations: Array<OperationCapability>;
  asset_upload: boolean;
}
export interface GenerationPage {
  data: Array<Generation>;
  next_cursor: string | null;
}
export interface WebhookDestination {
  id: string;
  url: string;
  status: "pending" | "active" | "disabled";
  created_at: string;
}
export interface WebhookChallengeResponse {
  challenge: string;
}
export interface GenerationCreate {
  model: string;
  operation: "image.generate" | "image.edit" | "video.generate" | "video.edit" | "music.generate" | "speech.synthesize" | "audio.generate";
  input: Array<Input>;
  parameters?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
  webhook?: Record<string, unknown>;
}
export interface WebhookDestinationWithSecret {
  id: string;
  url: string;
  status: "pending" | "active" | "disabled";
  created_at: string;
  secret: string;
}
export interface WebhookDelivery {
  id: string;
  destination_id: string;
  attempts: number;
  next_at: string;
  last_status?: number;
  last_class?: string;
  delivered_at?: string;
  created_at: string;
  updated_at: string;
}
export interface WebhookDeliveryPage {
  data: Array<WebhookDelivery>;
  next_cursor: string | null;
}
