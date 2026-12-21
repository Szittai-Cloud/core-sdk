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
bytes without padding. Tokens are opaque: engines store only a hash and
associate each token with a finite set of scopes and an expiry. Initial scopes
are `backup.volumes.read` (ListVolumes), `backup.disk-layout.read`
(GetDiskLayout), `backup.snapshots.create` (CreateSnapshot),
`backup.snapshots.delete` (DeleteSnapshot), `backup.extents.read`
(GetChangedExtents), `backup.blocks.read` (StreamBlocks), and
`core.events.subscribe` (SubscribeEvents). Token issuance and revocation
belong to a separately authenticated local provisioning path; this SDK defines
no remote token-issuance RPC. Do not send tokens over non-local or
unauthenticated transports.
RPC failures use `google.rpc.Code`; `ErrorDetail` carries optional structured
context. Event payload types remain owned by each versioned core API. The
initial backup contract is intentionally alpha and will need transport and
Windows integration tests before consumers rely on it.

## Proposed Linux storage contract

This section is a design proposal, not an implemented or finalized API. The
existing `Volume` and `StreamBlocks` messages describe a block-addressed image;
they cannot represent a ZFS filesystem dataset or a Btrfs subvolume as a raw
snapshot device. Do not interpret discovery as a promise of snapshot or read
support.

- Add typed discovery for block volumes and filesystem datasets without
  changing the meaning of the existing block RPCs. Discovery should cover
  unmounted resources where the backend permits it and report incomplete
  enumeration or probing errors rather than silently presenting a partial
  inventory. The implementation must document its namespace, permissions,
  supported backends, and exclusions.
- Return opaque resource IDs stable for the daemon lifetime while the resource
  remains identifiable. Backend IDs such as filesystem UUIDs or dataset GUIDs
  need collision and device-reuse handling; a mount path, device name, or
  major/minor number alone is not a sufficient identity. Detect ambiguity and
  fail instead of selecting the wrong resource. IDs are not a promise of
  persistence across daemon restarts or replacement resources.
- Report snapshot and read capabilities per resource and reject unsupported
  operations explicitly. Specify the requested consistency level and fail if
  it cannot be provided. Discovery and capability information may change, so
  snapshot creation must revalidate the target and its capabilities.
- LVM snapshots can provide a block-image source when an eligible logical
  volume and sufficient snapshot storage are available. Reads must use the
  snapshot, not the live origin; exhaustion, invalidation, or read errors must
  fail the operation. Snapshot creation, ownership, cleanup, and recovery after
  interruption need a defined lifecycle before implementation.
- Btrfs subvolume and ZFS filesystem snapshots require a separate
  filesystem-oriented read contract. That contract must define snapshot-bound
  traversal and data reads, object identity, metadata, sparse files, links,
  mount boundaries, errors, and pagination before consumers rely on it.
  Their backing devices must not be presented as equivalent snapshot images.
- Until trustworthy CBT is available, a block-image full scan covers the
  complete snapshot byte range; unknown allocation must be treated as data.
  A filesystem full scan traverses the complete selected snapshot under the
  filesystem read contract. Incomplete pages, stale identities, invalid
  snapshots, and read failures must never be reported as a successful scan.
  A fallback cannot run from a live source merely because snapshots are
  unavailable.

The precise discovery, snapshot, and filesystem-read messages, feature
negotiation, and pagination semantics remain to be designed and versioned.
No proposed behavior in this section extends the current protobuf contract.

## Status

The protobuf contracts and Go bindings are available. IPC client helpers and
capability-token issuance/validation are not implemented.

## License

MIT. See [`LICENSE`](LICENSE).
