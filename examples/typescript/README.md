# TypeScript example

Requires Node 22 or newer. Node's built-in type stripping runs the example without installing a package.

```sh
node --experimental-strip-types examples/typescript/client.ts
```

The example discovers a capability, submits an asynchronous video generation, recovers it by idempotency key, polls to a terminal state and downloads the primary asset.
