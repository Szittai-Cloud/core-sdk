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
are `backup.volumes.read` (ListVolumes), `backup.resources.read` (Linux
`ListResources`),
`backup.disk-layout.read` (GetDiskLayout),
`backup.snapshots.create` (CreateSnapshot),
`backup.snapshots.read` (Linux `ListSnapshots`),
`backup.snapshots.delete` (DeleteSnapshot),
`backup.extents.read` (GetChangedExtents), `backup.blocks.read` (StreamBlocks
in both backup services), `backup.filesystem.read` (Linux `GetFilesystemRoot`,
`GetObject`, `ListDirectory`, and `StreamFile`), and `core.events.subscribe`
(SubscribeEvents). Token issuance and revocation belong to a separately
authenticated local provisioning path; this SDK defines no remote
token-issuance RPC. Do not send tokens over non-local or unauthenticated
transports.
RPC failures use `google.rpc.Code`; `ErrorDetail` carries optional structured
context. Event payload types remain owned by each versioned core API. The
initial backup contract is intentionally alpha and will need transport and
Windows integration tests before consumers rely on it.

## Changed extents

`GetChangedExtents` describes the difference between a base snapshot and a
target snapshot of the same volume. Both generation IDs come from
`CreateSnapshot`; the target is the snapshot whose blocks the consumer should
read. Returned extents are sorted, non-overlapping byte ranges and may include
unchanged bytes, but must not omit bytes that differ between the snapshots.
Consumers must read the listed ranges from the target snapshot, never the live
volume.

The first snapshot has no known base and requires a full-volume scan. If either
generation is unknown, stale, ambiguous, or the backend cannot prove complete
change tracking, `GetChangedExtents` fails with `FAILED_PRECONDITION`; consumers
must fall back to a full scan rather than treating an empty or partial result as
complete. Change-tracking state may be volatile, so engines must apply this
rule after restart or any loss of tracking continuity.

Pagination is in byte offsets. `start_offset` is the minimum offset of extents
in the page; when `done` is false, `next_offset` is a strictly greater cursor
for the next request. Clients must use that cursor and keep the same volume,
base generation, and target generation for every page. `max_entries` must be
positive. An empty successful result means the two snapshots are identical in
the tracked range, not that tracking was unavailable.

## Linux storage contract

The semantics below are defined by the versioned protobuf API in
[`storage.proto`](proto/szittai/backup/linux/v1alpha1/storage.proto). This
contract does not extend the existing Windows-oriented RPCs, and no Linux
engine implementation or backend support is implied. `Volume` and
`StreamBlocks` in the existing backup API describe a block-addressed image,
not a ZFS filesystem dataset or Btrfs subvolume. Discovery alone does not
promise snapshot or read support.

### Resources and snapshots

- Discover block volumes and filesystem datasets as distinct resource kinds.
  Include unmounted resources where the backend permits it; enumeration and
  probing errors must not be presented as a complete inventory. A successful
  `ListResources` is complete; incomplete discovery fails the RPC. Document
  the discovery namespace, permissions, backends, and exclusions.
- Resource IDs are opaque and stable for the daemon lifetime while the
  resource remains identifiable. A path, device name, major/minor number, or
  backend identifier alone is insufficient to disambiguate reuse or
  collisions. Fail on ambiguity rather than selecting a different resource.
  Resource IDs are not promised to survive a restart.
- For classic LVM snapshots of linear volumes, `cow_capacity_bytes` is
  required and must be greater than zero. The engine allocates at least the
  requested capacity, rounded up to the volume group's physical-extent size,
  and does not silently reduce it. The field must be omitted for backends that
  do not use caller-specified COW capacity.
- Report snapshot and read capabilities per resource, including supported
  consistency guarantees. Metadata feature capabilities belong to each
  filesystem read mode. Snapshot creation revalidates the target and requested
  guarantees and fails if they cannot be provided.
  Do not imply application or crash consistency that the backend cannot
  establish.
- LVM snapshots may supply block images. Btrfs subvolume and ZFS filesystem
  snapshots require filesystem-oriented reads; their backing devices are not
  equivalent snapshot images. All reads are bound to the selected snapshot,
  never the live origin. Exhaustion, invalidation, and read failures fail the
  operation.
- The engine records snapshot ownership and backend identity durably, and
  reconciles owned snapshots after restart so an authorized client can list
  and explicitly delete them. Recovered snapshot IDs remain usable even
  though resource IDs may change. Revalidate backend identity before reuse or
  deletion; fail closed on ambiguity and never delete an unrecognized
  snapshot. Do not automatically delete recovered snapshots. Interrupted
  creation or deletion must be reconciled or reported for operator action;
  neither an unverified adoption nor silent abandonment is success.
  `ListSnapshots` includes snapshots requiring operator action with
  `SNAPSHOT_STATE_RECOVERY_REQUIRED`; those entries are not usable for reads or
  deletion until safely reconciled.

### Filesystem reads and fidelity

- Traverse a selected snapshot as directories and objects, with snapshot-scoped
  opaque object IDs. File reads, object metadata, and directory pages must all
  reference that same snapshot. Preserve names without lossy text conversion;
  distinguish regular files, directories, symbolic links, hard links, and
  other object types. Never follow symbolic links during traversal.
- The default is `METADATA_PROFILE_STRICT_V1`. It requires object type and
  lossless name, file contents and size, sparse ranges, hard-link
  relationships, symlink targets, numeric owner and group, mode, access and
  modification times, native ACLs, and extended attributes, including
  security-related attributes. Object type, name, and size are always present;
  selected feature metadata is identified in each successful response.
  Absence (for example, no xattrs) is distinct from an unsupported or
  inaccessible feature. An unsupported object type, inaccessible required
  attribute, or inability to establish sparse or link information fails the
  operation; it is not silently skipped. Native ACLs are returned as
  `NativeAcl` values with an explicit type and encoding; extended-attribute
  names and values are returned as bytes. Preserve native metadata without
  promising it can be restored on a different platform or filesystem.
- Clients may explicitly request a negotiated set of metadata features instead
  of the strict default using `METADATA_PROFILE_CUSTOM`. The engine reports
  supported features for the selected read mode and the selected feature set,
  and rejects unavailable requested features before traversal where possible.
  Each successful result identifies what was captured; inability to capture a
  selected feature for any object fails the operation. A client is responsible
  for deciding whether its selected fidelity is sufficient for its restore
  use case.
- Traversal does not cross mount or nested dataset boundaries. Report boundary
  entries explicitly so consumers can select those resources separately;
  do not represent them as traversed contents. A scan is complete only for its
  selected snapshot and declared boundaries, not for other datasets.
- Directory pagination uses opaque cursors bound to the snapshot, directory,
  and traversal parameters. Pages must cover entries without omissions or
  duplicates; completion is explicit. Reject invalid or stale cursors and
  fail if the snapshot or object is no longer valid. A partial page sequence,
  failed stream, or inaccessible object is not a successful full scan.

Until trustworthy CBT is available, a block-image full scan covers the entire
snapshot byte range, treating unknown allocation as data. A filesystem full
scan covers the selected snapshot under the rules above. Neither scan may
fall back to a live source when a snapshot is unavailable.

RPC failures use standard gRPC status codes with `LinuxStorageErrorDetail` in
`google.rpc.Status.details` for stable storage-specific reasons. In particular,
interrupted-creation recovery and every advertised capability must be
demonstrated for each backend before it is enabled. The API is alpha and its
generated bindings are not evidence of backend feasibility.

## Status

The protobuf contracts and Go bindings are available, including the Linux
storage API. Linux storage operations, IPC client helpers, and
capability-token issuance/validation are not implemented.

## License

MIT. See [`LICENSE`](LICENSE).
