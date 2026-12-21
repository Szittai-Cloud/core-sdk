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

## Linux storage contract design

The semantics below are a design, not an implemented API. They require new,
versioned protobuf messages; they do not extend the existing RPCs. `Volume`
and `StreamBlocks` describe a block-addressed image, not a ZFS filesystem
dataset or Btrfs subvolume. Discovery alone does not promise snapshot or read
support.

### Resources and snapshots

- Discover block volumes and filesystem datasets as distinct resource kinds.
  Include unmounted resources where the backend permits it; enumeration and
  probing errors must not be presented as a complete inventory. Document the
  discovery namespace, permissions, backends, and exclusions.
- Resource IDs are opaque and stable for the daemon lifetime while the
  resource remains identifiable. A path, device name, major/minor number, or
  backend identifier alone is insufficient to disambiguate reuse or
  collisions. Fail on ambiguity rather than selecting a different resource.
  Resource IDs are not promised to survive a restart.
- Report snapshot and read capabilities per resource, including supported
  consistency guarantees and metadata features. Snapshot creation revalidates
  the target and requested guarantees and fails if they cannot be provided.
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

### Filesystem reads and fidelity

- Traverse a selected snapshot as directories and objects, with snapshot-scoped
  opaque object IDs. File reads, object metadata, and directory pages must all
  reference that same snapshot. Preserve names without lossy text conversion;
  distinguish regular files, directories, symbolic links, hard links, and
  other object types. Never follow symbolic links during traversal.
- The default is a versioned strict metadata profile. It requires object type
  and name, file contents and size, sparse ranges, hard-link relationships,
  symlink targets, numeric owner and group, mode, access and modification
  times, native ACLs, and extended attributes, including security-related
  attributes. Report absence separately from unsupported or inaccessible
  metadata. An unsupported object type, inaccessible required attribute, or
  inability to establish sparse or link information fails the scan; it is not
  silently skipped. Preserve native metadata without promising it can be
  restored on a different platform or filesystem.
- Clients may explicitly request a negotiated set of metadata features instead
  of the strict default. The engine reports supported features and the
  selected profile, and rejects unavailable requested features before
  traversal where possible. Each successful result identifies what was
  captured; inability to capture a selected feature for any object fails the
  scan. A client is responsible for deciding whether its selected fidelity is
  sufficient for its restore use case.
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

The exact protobuf shapes, profile version, capability identifiers, error
details, and backend-specific feasibility remain to be specified and
validated before implementation. In particular, interrupted-creation
recovery must be demonstrated for each backend before it is advertised.

## Status

The protobuf contracts and Go bindings are available. IPC client helpers and
capability-token issuance/validation are not implemented.

## License

MIT. See [`LICENSE`](LICENSE).
