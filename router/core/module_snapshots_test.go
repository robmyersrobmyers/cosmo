package core

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/wundergraph/cosmo/router/internal/operationmanifest"
)

func snapshotManifest(t *testing.T, bodies map[string]string) *PersistedOperationManifest {
	t.Helper()
	operations := make(map[string]string, len(bodies))
	for body, id := range bodies {
		operations[id] = body
	}
	return NewPersistedOperationManifest(1, "revision-1", "", operations)
}

func operationID(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

func TestPersistedOperationManifestLookupOperationSelectsNamedOperation(t *testing.T) {
	body := "query First { a } query Second { b }"
	manifest := snapshotManifest(t, map[string]string{body: operationID(body)})

	operation, ok := manifest.LookupOperation(operationID(body), "Second")
	if !ok {
		t.Fatal("LookupOperation() ok = false, want true for named operation")
	}
	if operation.Name != "Second" || operation.Type != "query" || operation.Body != body || operation.OperationCount != 2 {
		t.Fatalf("LookupOperation() = %+v, want selected operation metadata", operation)
	}
}

func TestPersistedOperationManifestLookupOperationRejectsImplicitMultiOperationSelection(t *testing.T) {
	body := "query First { a } query Second { b }"
	manifest := snapshotManifest(t, map[string]string{body: operationID(body)})

	if _, ok := manifest.LookupOperation(operationID(body), ""); ok {
		t.Fatal("LookupOperation() ok = true, want false without a name for multiple operations")
	}
	if _, ok := manifest.LookupOperation(operationID(body), "Missing"); ok {
		t.Fatal("LookupOperation() ok = true, want false for missing operation name")
	}
}

func TestPersistedOperationManifestRangeOperationsExpandsNamedBodies(t *testing.T) {
	body := "query First { a } mutation Second { b }"
	manifest := snapshotManifest(t, map[string]string{body: operationID(body)})
	var got []PersistedOperation
	manifest.RangeOperations(func(operation PersistedOperation) bool {
		got = append(got, operation)
		return true
	})
	if len(got) != 2 {
		t.Fatalf("RangeOperations() emitted %d operations, want 2", len(got))
	}
	if got[0].ID != operationID(body) || got[1].ID != operationID(body) || got[0].OperationCount != 2 || got[1].OperationCount != 2 {
		t.Fatalf("RangeOperations() IDs = %+v, want body ID on both selections", got)
	}
}

func TestPersistedOperationManifestRangeOperationsSkipsAnonymousMultiOperationBodies(t *testing.T) {
	body := "query { a } query Named { b }"
	manifest := snapshotManifest(t, map[string]string{body: operationID(body)})
	var got []PersistedOperation
	manifest.RangeOperations(func(operation PersistedOperation) bool {
		got = append(got, operation)
		return true
	})
	if len(got) != 1 || got[0].Name != "Named" {
		t.Fatalf("RangeOperations() = %+v, want only named operation", got)
	}
}

func TestPersistedOperationManifestRangeOperationsStopsImmediately(t *testing.T) {
	body := "query First { a } query Second { b }"
	manifest := snapshotManifest(t, map[string]string{body: operationID(body)})
	calls := 0
	manifest.RangeOperations(func(PersistedOperation) bool {
		calls++
		return false
	})
	if calls != 1 {
		t.Fatalf("RangeOperations() callback calls = %d, want 1", calls)
	}
}

func TestPersistedOperationManifestCopiesOperations(t *testing.T) {
	body := "query One { a }"
	id := operationID(body)
	operations := map[string]string{id: body}
	manifest := NewPersistedOperationManifest(1, "revision-1", "generated", operations)
	operations[id] = "query Changed { b }"
	if got, ok := manifest.Lookup(id); !ok || got != body {
		t.Fatalf("Lookup() = %q, %t; want original body, true", got, ok)
	}
}

func TestNewPersistedOperationManifestExposesSnapshotMetadata(t *testing.T) {
	body := "query One { a }"
	manifest := newPersistedOperationManifest(&operationmanifest.Manifest{
		Version: 1, Revision: "revision-2", GeneratedAt: "generated", Operations: map[string]string{operationID(body): body},
	})
	if manifest == nil || manifest.Revision() != "revision-2" || manifest.GeneratedAt() != "generated" {
		t.Fatalf("newPersistedOperationManifest() = %+v, want immutable metadata snapshot", manifest)
	}
}
