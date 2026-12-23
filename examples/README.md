# Runnable examples

All examples use the local simulator and fictional IDs. They require no API key, network access or external package.

| Client | Command | Runtime |
|---|---|---|
| cURL | `bash examples/curl/run.sh` | cURL and Python 3 for JSON assertions |
| Python | `python3 examples/python/client.py` | Python 3 standard library |
| TypeScript | `node --experimental-strip-types examples/typescript/client.ts` | Node 22 or newer |

Start the simulator first, or let the combined runner manage it.

```sh
./scripts/run-local.sh
```

Each client discovers a capability, creates an asynchronous Generation with an idempotency key, recovers it by key, polls to a terminal state and downloads the primary Asset. The Python flow also checks same-key conflicts, invalid input, SSE snapshot, binary asset upload and metadata, asset reuse in image editing, bounded-wait acknowledgement and cancellation. The generated media bytes are deterministic placeholders for assertions.
