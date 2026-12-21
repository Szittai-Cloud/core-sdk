package linuxbackupv1alpha1

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestCreateSnapshotCowCapacityPresence(t *testing.T) {
	unset := &CreateSnapshotRequest{}
	if unset.CowCapacityBytes != nil {
		t.Fatal("omitted COW capacity is present")
	}

	capacity := uint64(1)
	set := &CreateSnapshotRequest{CowCapacityBytes: &capacity}
	encoded, err := proto.Marshal(set)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	var decoded CreateSnapshotRequest
	if err := proto.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if decoded.CowCapacityBytes == nil || decoded.GetCowCapacityBytes() != capacity {
		t.Fatalf("decoded COW capacity = %v, want %d", decoded.CowCapacityBytes, capacity)
	}

	zero := uint64(0)
	zeroSet := &CreateSnapshotRequest{CowCapacityBytes: &zero}
	if zeroSet.GetCowCapacityBytes() != 0 {
		t.Fatalf("zero COW capacity = %d, want 0", zeroSet.GetCowCapacityBytes())
	}
}
