// Package core contains the Cosmo router core and public module snapshots.
package core

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/wundergraph/cosmo/router/internal/operationmanifest"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/ast"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/astparser"
)

// PersistedOperationManifest is a read-only view of the approved persisted operation
// manifest at one revision. It never changes. After a manifest reload, a new call to
// ModuleContext.Config.PersistedOperations.Manifest returns a new view.
type PersistedOperationManifest struct {
	version     int
	revision    string
	generatedAt string

	// operations maps a persisted operation ID (its SHA-256) to the operation body.
	operations map[string]string
}

// NewPersistedOperationManifest creates an immutable persisted-operation
// snapshot. The operations map is copied before it is retained.
func NewPersistedOperationManifest(version int, revision, generatedAt string, operations map[string]string) *PersistedOperationManifest {
	copyOperations := make(map[string]string, len(operations))
	for id, body := range operations {
		copyOperations[id] = body
	}
	return &PersistedOperationManifest{
		version: version, revision: revision, generatedAt: generatedAt, operations: copyOperations,
	}
}

func newPersistedOperationManifest(m *operationmanifest.Manifest) *PersistedOperationManifest {
	if m == nil {
		return nil
	}
	// Published manifests are immutable after operationmanifest.Store.Load.
	// Reusing the map avoids copying the full manifest on every module lookup.
	return &PersistedOperationManifest{
		version:     m.Version,
		revision:    m.Revision,
		generatedAt: m.GeneratedAt,
		operations:  m.Operations,
	}
}

// PersistedOperation describes one operation selected from an approved body.
// It is a read-only snapshot and contains no client-controlled metadata.
type PersistedOperation struct {
	ID             string
	Body           string
	Name           string
	Type           string
	OperationCount int
}

// Version returns the manifest format version.
func (m *PersistedOperationManifest) Version() int {
	if m == nil {
		return 0
	}
	return m.version
}

// Revision returns the manifest revision.
func (m *PersistedOperationManifest) Revision() string {
	if m == nil {
		return ""
	}
	return m.revision
}

// GeneratedAt returns the manifest generation timestamp.
func (m *PersistedOperationManifest) GeneratedAt() string {
	if m == nil {
		return ""
	}
	return m.generatedAt
}

// Lookup returns the operation body for an approved persisted operation ID.
func (m *PersistedOperationManifest) Lookup(id string) (string, bool) {
	if m == nil {
		return "", false
	}
	body, ok := m.operations[id]
	return body, ok
}

// LookupOperation selects a named operation from an approved persisted body.
// An empty operationName is valid only when the body contains exactly one
// operation. Multi-operation bodies therefore cannot be interpreted implicitly.
func (m *PersistedOperationManifest) LookupOperation(id, operationName string) (PersistedOperation, bool) {
	body, ok := m.Lookup(id)
	if !ok {
		return PersistedOperation{}, false
	}
	document, report := astparser.ParseGraphqlDocumentString(body)
	if report.HasErrors() {
		return PersistedOperation{}, false
	}
	selected := -1
	for index := range document.OperationDefinitions {
		name := document.OperationDefinitionNameString(index)
		if operationName == "" {
			if selected != -1 {
				return PersistedOperation{}, false
			}
			selected = index
			continue
		}
		if name == operationName {
			if selected != -1 {
				return PersistedOperation{}, false
			}
			selected = index
		}
	}
	if selected == -1 {
		return PersistedOperation{}, false
	}
	return persistedOperationFromDocument(id, body, document, selected)
}

func persistedOperationFromDocument(id, body string, document ast.Document, index int) (PersistedOperation, bool) {
	operationType := ""
	switch document.OperationDefinitions[index].OperationType {
	case ast.OperationTypeQuery:
		operationType = "query"
	case ast.OperationTypeMutation:
		operationType = "mutation"
	case ast.OperationTypeSubscription:
		operationType = "subscription"
	default:
		return PersistedOperation{}, false
	}
	return PersistedOperation{
		ID:             id,
		Body:           body,
		Name:           document.OperationDefinitionNameString(index),
		Type:           operationType,
		OperationCount: len(document.OperationDefinitions),
	}, true
}

// RangeOperations calls fn for every approved operation body. Bodies with
// multiple operation definitions are expanded into named selections; an
// anonymous multi-operation body is not emitted. Invalid bodies are skipped.
func (m *PersistedOperationManifest) RangeOperations(fn func(PersistedOperation) bool) {
	if m == nil {
		return
	}
	for id, body := range m.operations {
		document, report := astparser.ParseGraphqlDocumentString(body)
		if report.HasErrors() {
			continue
		}
		for index := range document.OperationDefinitions {
			name := document.OperationDefinitionNameString(index)
			if len(document.OperationDefinitions) > 1 && name == "" {
				continue
			}
			operation, ok := persistedOperationFromDocument(id, body, document, index)
			if ok && !fn(operation) {
				return
			}
		}
	}
}

// Len returns the number of approved operation bodies.
func (m *PersistedOperationManifest) Len() int {
	if m == nil {
		return 0
	}
	return len(m.operations)
}

// Range calls fn for every approved operation until fn returns false.
// The iteration order is not defined.
func (m *PersistedOperationManifest) Range(fn func(id, body string) bool) {
	if m == nil {
		return
	}
	for id, body := range m.operations {
		if !fn(id, body) {
			return
		}
	}
}

// SchemaSnapshot is the client schema of one graph at one config version.
type SchemaSnapshot struct {
	revision string
	digest   string
	sdl      string
}

// Revision returns the router config version the schema came from.
func (s *SchemaSnapshot) Revision() string {
	if s == nil {
		return ""
	}
	return s.revision
}

// Digest returns the hex SHA-256 of the SDL.
func (s *SchemaSnapshot) Digest() string {
	if s == nil {
		return ""
	}
	return s.digest
}

// SDL returns the client schema source. It does not include the engine's built-in
// definitions (introspection fields, built-in scalars).
func (s *SchemaSnapshot) SDL() string {
	if s == nil {
		return ""
	}
	return s.sdl
}

// NewSchemaSnapshot creates an immutable client-schema snapshot and computes
// its SHA-256 digest.
func NewSchemaSnapshot(sdl, revision string) *SchemaSnapshot {
	return newSchemaSnapshot(sdl, revision)
}

func newSchemaSnapshot(sdl, revision string) *SchemaSnapshot {
	sum := sha256.Sum256([]byte(sdl))
	return &SchemaSnapshot{
		revision: revision,
		digest:   hex.EncodeToString(sum[:]),
		sdl:      sdl,
	}
}
