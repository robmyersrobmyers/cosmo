package core

import (
	"slices"
	"sync"

	"github.com/wundergraph/astjson"
)

// This file holds NormalizedVariables for modules. It is kept apart from context.go on purpose,
// so that upstream changes to that file rarely conflict with it. Only the interface method and one
// struct field in context.go refer to it.

// normalizedVariablesMemo holds the result of operationContext.NormalizedVariables. It is built on first use.
type normalizedVariablesMemo struct {
	once  sync.Once
	value *astjson.Value
}

// NormalizedVariables returns the variables keyed by the variable names that Content() uses, or nil when the
// operation has no variables yet. The result is a copy that is built once on first use. Changing it
// doesn't affect the variables the router executes the operation with.
func (o *operationContext) NormalizedVariables() *astjson.Value {
	o.normalizedVariables.once.Do(func() {
		o.normalizedVariables.value = buildNormalizedVariables(o.variables, o.remapVariables)
	})
	return o.normalizedVariables.value
}

// buildNormalizedVariables renames the variables from the original names to the normalized names.
// remap maps normalized names to original names. A nil or empty remap means the names did not change.
// Variables that the remap doesn't list are not part of the normalized operation and are left out.
func buildNormalizedVariables(variables *astjson.Value, remap map[string]string) *astjson.Value {
	if variables == nil {
		return nil
	}
	if len(remap) == 0 {
		return copyJSONValue(variables)
	}

	names := make([]string, 0, len(remap))
	for normalized := range remap {
		names = append(names, normalized)
	}
	// A fixed order keeps the output stable for audit logs and hashing.
	slices.Sort(names)

	// Variable names are GraphQL names, so they never need JSON escaping.
	out := []byte{'{'}
	for _, normalized := range names {
		value := variables.Get(remap[normalized])
		if value == nil {
			continue
		}
		if len(out) > 1 {
			out = append(out, ',')
		}
		out = append(out, '"')
		out = append(out, normalized...)
		out = append(out, '"', ':')
		out = value.MarshalTo(out)
	}
	out = append(out, '}')

	copied, err := astjson.ParseBytes(out)
	if err != nil {
		return nil
	}
	return copied
}

func copyJSONValue(v *astjson.Value) *astjson.Value {
	copied, err := astjson.ParseBytes(v.MarshalTo(nil))
	if err != nil {
		return nil
	}
	return copied
}
