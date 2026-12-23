# Quickstart

## 1. Discover the model

Call `GET /v1/models/{id}/capabilities`. Select an advertised operation. Validate only the request's `input` and supplied `parameters` against that operation's returned `request_schema`. Read `input_mime_types`, `output_roles` and `features` before constructing a request. Do not infer model support from another model or from a sample.

## 2. Submit one intent

Send `POST /v1/generations` with a fresh `Idempotency-Key`, `OMGP-Version: v0.1.0-draft` and JSON body. Every input item has a type and role. Supply a `webhook.destination_id` only when the destination is verified and the selected capability advertises `webhook`.

```sh
curl --include "$BASE_URL/v1/generations" \
  -H "Authorization: Bearer $API_KEY" \
  -H "OMGP-Version: v0.1.0-draft" \
  -H "Idempotency-Key: $REQUEST_KEY" \
  -H "Content-Type: application/json" \
  --data '{"model":"demo-image","operation":"image.generate","input":[{"type":"text","role":"prompt","text":"A lighthouse at dawn"}],"parameters":{"count":1}}'
```

Without a positive wait preference, expect `202 Accepted`, `Location`, `Retry-After` and the queued Generation. `202` means the task was accepted. It does not mean media is ready. `Prefer: wait=120` asks the server to wait up to 120 seconds on this same task. It does not create a synchronous-only endpoint, cancel work or guarantee the HTTP request stays connected that long.

## 3. Track and collect

Save the Generation ID and query `GET /v1/generations/{id}`. Stop only when `status` is terminal. Select files by `index`, `type` and `role`; use a primary output as the delivered item. Read the unit-specific `usage` field. Download through `GET /v1/assets/{id}/content` or pass an authorized `asset_id` to another supported operation.

For exact status handling, missing-response recovery and output selection, follow [Track and recover](track-and-recover.md). For a complete media request example, see the [OpenAPI examples](../specification/v0.1/examples/).
