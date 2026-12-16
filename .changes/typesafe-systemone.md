### Added

- Register TypeSafe as a native API-key provider for `/v1/systemone`. The dashboard lists `jev-latest`, `jev-1.14.0`, and `jev-1.13.0` as decision models, not chat models. This integration follows the [official TypeSafe model contract](https://docs.typesafe.ai/models) and is not an upstream port. Tests cover model limits, dashboard discovery, and forwarding typed questions and the provider credential to an isolated fake upstream.
- Publish the documented 64,000-token default request context with no invented chat completion budget. Vendor the official TypeSafe site icon locally so dashboard artwork needs no third-party request.
- Verification: the complete `go test ./...` suite, the production-router TypeSafe integration, embedded asset tests, all 1,167 frontend unit tests, the Svelte type-check ratchet, and the real Chromium model-picker test pass. Production frontend and Go builds succeed. The provider wiki documents setup and default limits.
