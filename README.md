# core-sdk

Shared public contracts and SDK foundations for the Szittai-Cloud
`*-core` infrastructure engines.

## Responsibilities

- Versioned Protocol Buffer and gRPC contracts shared by engines and consumers.
- Common structured error codes and core event schemas.
- Local IPC discovery and client helpers for Unix domain sockets and Windows
  named pipes.
- Scoped capability authorization conventions for local RPC.

The SDK does not implement OS-specific plumbing, product policy, UI, cloud
integrations, or storage workflows. Core engines own privileged operations;
consumer applications call them through these same public contracts.

## Contracts

Protocol definitions are under [`proto/`](proto/). Packages use explicit
versions such as `v1alpha1`; generated language bindings and the stable
capability-token format will be added only with tested contracts.

Local transports are Unix domain sockets on Linux/macOS and named pipes on
Windows. Implementations must also enforce operating-system ACLs. Capability
credentials travel through authenticated RPC metadata and must be narrowly
scoped; this repository does not yet define a token wire format or issuer.
RPC failures use `google.rpc.Code`; `ErrorDetail` carries optional structured
context. Event payload types remain owned by each versioned core API. The
initial backup contract is intentionally alpha and will need transport and
Windows integration tests before consumers rely on it.

## Status

Initial public protobuf contracts are being established. No generated SDK,
socket discovery helper, or capability-token implementation is available yet.

## License

MIT. See [`LICENSE`](LICENSE).
