# Contributing

A useful proposal starts with an interaction that two clients or providers could interpret differently. A short example is enough to open a discussion. For sensitive concerns, use [private reporting](SECURITY.md).

## Propose a change

1. Describe the user’s goal and the smallest request that demonstrates it. Replace account identifiers, access tokens, URLs and personal media with synthetic values.
2. Describe the expected response, including what a client should do after a timeout or partial result. For a new field, give its type, units, default, limits and omission behavior.
3. Explain how an existing client and provider would behave. Flag any new requirement, renamed field or changed default.
4. Supply an example that should pass and a counterexample that should fail. Keep vendor-specific behavior clearly identified.

For example, a proposal for first-frame inputs should say whether the model can also accept reference audio, how that constraint is advertised and how the service reports an invalid combination.

## Prepare a review

- Keep each change focused. Separate editorial fixes from changes to protocol behavior.
- Update the English text, the matching Chinese walkthrough, agent guidance and changelog where affected. Reuse the same IDs and JSON examples across translations.
- Follow the [local checks](AGENTS.md#local-checks) and run the [compatibility suite](compatibility/README.md). Describe what you checked and what still requires a provider or simulator.
- Include only original material or material you have permission to contribute. Cite relevant external documentation.

The draft has no published compatibility guarantee. A proposed change remains a proposal until reviewed and accepted. Contributions are covered by the repository’s [Apache License 2.0](LICENSE) unless explicitly stated otherwise.

## Contributing an adapter

Select one upstream API family, revision and operation. Document the mapping, accepted inputs, actual output format, acquisition policy, unknown-submit handling, maintainer and retirement procedure in the [support matrix](docs/v1/engineering/adapter-matrix.md). Add synthetic contract cases and transport tests. Keep credentials and private recordings out of Git. A new operation needs a specification proposal and interoperable use cases first.

Run [implementation checks](scripts/test-implementation.sh) after npm ci. Supply a disposable PostgreSQL URL for persistence tests. The controlled [cross-provider exercise](docs/v1/engineering/interoperability.md) also needs a local MP4 fixture. Do not import host code. Use the default local provider for CI.
