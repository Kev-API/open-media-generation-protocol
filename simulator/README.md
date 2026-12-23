# Local simulator

The simulator is a deterministic, in-memory teaching service. It never calls a model provider, stores files on disk, charges an account or claims that its placeholder bytes are production media. It implements the smallest useful P05 flow.

```sh
python3 simulator/server.py --port 8787
```

The service listens on `http://127.0.0.1:8787`. Every request needs `Authorization: Bearer local-dev` and `OMGP-Version: v0.1.0-draft`. It exposes capability discovery, Generation creation and lookup, by-key recovery, cancellation, one-shot SSE snapshots, PNG and generic-file Asset upload, metadata and content download. It rejects image formats outside PNG and video/audio uploads because it does not inspect their media metadata. Its supported fictional models are listed in the server source.

Run the full offline flow from another shell with `./scripts/run-local.sh`. The script starts and stops its own server and runs the Python, cURL and Node TypeScript clients.

The simulator advances a task from `queued` to `running` to `succeeded` based on elapsed time. A positive `Prefer: wait=N` completes the local task immediately to keep the example fast and is acknowledged with `Preference-Applied`. Video and audio duration usage follows the request when the example schema accepts a duration. These are local test conveniences and do not change the protocol contract.
