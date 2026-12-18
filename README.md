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
versions such as `v1alpha1`. Generated Go bindings are under [`gen/go/`](gen/go/)
and are regenerated with `buf generate` from the repository root. Install the
pinned generators with:

```sh
go install github.com/bufbuild/buf/cmd/buf@v1.50.0
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
buf generate
```

Local transports use the default endpoint
`/var/run/szittai/backup-core.sock` on Unix-like systems and
`\\.\pipe\szittai.backup-core.v1` on Windows. The client may accept an explicit
local endpoint override. Servers must restrict access with operating-system
ACLs; Unix socket parent directories must not be world-writable. The transport
is local, not a substitute for authorization.

Capability credentials use the `Bearer v1.<base64url>` RPC authorization
metadata value, where the base64url payload is 32 cryptographically random
bytes without padding. Tokens are opaque: the server stores only a hash and
associates each token with a finite set of scopes and an expiry. Initial scopes
are `backup.volumes.read` (ListVolumes), `backup.disk-layout.read`
(GetDiskLayout), `backup.snapshots.create` (CreateSnapshot),
`backup.snapshots.delete` (DeleteSnapshot), `backup.extents.read`
(GetChangedExtents), `backup.blocks.read` (StreamBlocks), and
`core.events.subscribe` (SubscribeEvents).
Tokens are issued and revoked only by a separately authenticated local
provisioning path; no issuer or token store is implemented yet. Do not send
tokens over non-local or unauthenticated transports.
RPC failures use `google.rpc.Code`; `ErrorDetail` carries optional structured
context. Event payload types remain owned by each versioned core API. The
initial backup contract is intentionally alpha and will need transport and
Windows integration tests before consumers rely on it.

## Status

The protobuf contracts and Go bindings are available. IPC client helpers and
capability-token issuance/validation are not implemented.

## License

MIT. See [`LICENSE`](LICENSE).
