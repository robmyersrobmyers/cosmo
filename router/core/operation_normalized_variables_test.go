package core

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wundergraph/astjson"
)

func parseVariables(t *testing.T, raw string) *astjson.Value {
	t.Helper()
	v, err := astjson.Parse(raw)
	require.NoError(t, err)
	return v
}

func TestOperationContextNormalizedVariables(t *testing.T) {
	t.Parallel()

	// mutation Save($value: String!, $a: ObjectInput!, $b: [ObjectInput!]!) normalizes to
	// mutation Save($a: String!, $b: ObjectInput!, $c: [ObjectInput!]!).
	const original = `{"value":"scalar","a":"object-input-value","b":["list-input-value"]}`
	remap := map[string]string{"a": "value", "b": "a", "c": "b"}

	newContext := func(t *testing.T) *operationContext {
		t.Helper()
		return &operationContext{variables: parseVariables(t, original), remapVariables: remap}
	}

	t.Run("variables are keyed by the names the normalized operation uses, even when they overlap the original names", func(t *testing.T) {
		t.Parallel()
		require.JSONEq(t,
			`{"a":"scalar","b":"object-input-value","c":["list-input-value"]}`,
			newContext(t).NormalizedVariables().String())
	})

	t.Run("the variables of the request keep their original names", func(t *testing.T) {
		t.Parallel()
		op := newContext(t)
		_ = op.NormalizedVariables()
		require.JSONEq(t, original, op.Variables().String())
		require.Equal(t, map[string]string{"a": "value", "b": "a", "c": "b"}, op.remapVariables)
	})

	t.Run("changing the normalized variables does not change the variables the router executes with", func(t *testing.T) {
		t.Parallel()
		op := newContext(t)
		op.NormalizedVariables().Get("c").SetArrayItem(nil, 0, astjson.MustParse(`"changed"`))
		op.NormalizedVariables().Set(nil, "a", astjson.MustParse(`"changed"`))
		require.JSONEq(t, original, op.Variables().String())
	})

	t.Run("the normalized variables agree with the variables view for every normalized name", func(t *testing.T) {
		t.Parallel()
		op := newContext(t)
		view := op.VariablesView()
		for normalized := range remap {
			require.Equal(t, view.Get(normalized).String(), op.NormalizedVariables().Get(normalized).String(), normalized)
		}
	})

	t.Run("the normalized variables are built once", func(t *testing.T) {
		t.Parallel()
		op := newContext(t)
		require.Same(t, op.NormalizedVariables(), op.NormalizedVariables())
	})

	t.Run("variables that the normalized operation does not declare are left out", func(t *testing.T) {
		t.Parallel()
		op := &operationContext{
			variables:      parseVariables(t, `{"value":"scalar","unused":1}`),
			remapVariables: map[string]string{"a": "value"},
		}
		require.JSONEq(t, `{"a":"scalar"}`, op.NormalizedVariables().String())
	})

	t.Run("a declared variable the request did not send is left out", func(t *testing.T) {
		t.Parallel()
		op := &operationContext{
			variables:      parseVariables(t, `{"value":"scalar"}`),
			remapVariables: map[string]string{"a": "value", "b": "optional"},
		}
		require.JSONEq(t, `{"a":"scalar"}`, op.NormalizedVariables().String())
	})

	t.Run("variables keep their names when variable remapping is disabled", func(t *testing.T) {
		t.Parallel()
		op := &operationContext{variables: parseVariables(t, original)}
		got := op.NormalizedVariables()
		require.JSONEq(t, original, got.String())
		require.NotSame(t, op.variables, got, "the result is a copy")
	})

	t.Run("an operation without parsed variables has no normalized variables", func(t *testing.T) {
		t.Parallel()
		require.Nil(t, (&operationContext{remapVariables: remap}).NormalizedVariables())
	})

	t.Run("nested values, nulls and escaped strings are copied unchanged", func(t *testing.T) {
		t.Parallel()
		op := &operationContext{
			variables:      parseVariables(t, `{"x":{"k":[1,2.5,null,"q\"uote"]},"y":null}`),
			remapVariables: map[string]string{"a": "x", "b": "y"},
		}
		require.JSONEq(t, `{"a":{"k":[1,2.5,null,"q\"uote"]},"b":null}`, op.NormalizedVariables().String())
	})

	t.Run("it is safe to call from several goroutines", func(t *testing.T) {
		t.Parallel()
		op := newContext(t)
		results := make(chan *astjson.Value, 8)
		for range 8 {
			go func() { results <- op.NormalizedVariables() }()
		}
		first := <-results
		for range 7 {
			require.Same(t, first, <-results)
		}
	})
}
