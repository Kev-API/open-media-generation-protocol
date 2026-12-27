# Architecture

OMGP defines a provider-neutral HTTP interface for asynchronous media generation. A Generation is the durable unit of work. An Asset identifies an authorized output or input file.

    Client or agent
          │ OMGP HTTP + SDK
          ▼
    OMGP API ── idempotency + authorization ── durable database
          │                                      │
          │                                    worker
          │                                      │
          ▼                                      ▼
    Generation and Asset                 Provider adapter
                                                 │
                                         upstream API family

The protocol defines request envelopes, advertised model capabilities, lifecycle state, errors, events and usage quantity. It does not define currency, wallet policy, provider cost, storage retention or a specific vendor account.

A host owns authentication, admission, pricing, accounting, storage, rate limits and operational policy. The runtime owns durable work, idempotency, provider execution, recovery and asset delivery. Provider modules translate a declared capability into a vendor API request and validate its asynchronous receipts.

The standalone gateway demonstrates one deployment. Its fixture profile is local and deterministic. Adapters and gateway configuration must be evaluated independently. A component's inclusion does not imply a hosted service or vendor certification.
