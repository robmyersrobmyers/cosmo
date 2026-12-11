package module_test

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wundergraph/cosmo/router-tests/testenv"
	"github.com/wundergraph/cosmo/router/core"
)

type normalizedVariablesCapture struct {
	content    string
	variables  string
	normalized string
	persisted  bool
}

// normalizedVariablesModule records what a module sees for each operation: the normalized
// content, the variables as the request sent them, and the normalized variables.
type normalizedVariablesModule struct {
	mu       sync.Mutex
	captures []normalizedVariablesCapture
}

func (m *normalizedVariablesModule) capture(op core.OperationContext) {
	c := normalizedVariablesCapture{content: op.Content(), persisted: op.IsPersisted()}
	if v := op.Variables(); v != nil {
		c.variables = v.String()
	}
	if v := op.NormalizedVariables(); v != nil {
		c.normalized = v.String()
	}
	m.mu.Lock()
	m.captures = append(m.captures, c)
	m.mu.Unlock()
}

func (m *normalizedVariablesModule) Middleware(ctx core.RequestContext, next http.Handler) {
	m.capture(ctx.Operation())
	next.ServeHTTP(ctx.ResponseWriter(), ctx.Request())
}

func (m *normalizedVariablesModule) SubscriptionOnStart(ctx core.SubscriptionOnStartHandlerContext) error {
	m.capture(ctx.Operation())
	return nil
}

func (m *normalizedVariablesModule) Module() core.ModuleInfo {
	return core.ModuleInfo{ID: "normalizedVariablesModule", New: func() core.Module { return m }}
}

func (m *normalizedVariablesModule) last(t *testing.T) normalizedVariablesCapture {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	require.NotEmpty(t, m.captures)
	return m.captures[len(m.captures)-1]
}

var (
	declaredVariable = regexp.MustCompile(`[(,] ?\$(\w+):`)
)

// requireKeysMatchContent checks that the normalized variables hold exactly the variables
// that the normalized operation content declares, and returns them.
func requireKeysMatchContent(t *testing.T, c normalizedVariablesCapture) map[string]any {
	t.Helper()
	var normalized map[string]any
	require.NoError(t, json.Unmarshal([]byte(c.normalized), &normalized), c.normalized)

	var declared []string
	for _, m := range declaredVariable.FindAllStringSubmatch(c.content, -1) {
		declared = append(declared, m[1])
	}
	var keys []string
	for k := range normalized {
		keys = append(keys, k)
	}
	sort.Strings(declared)
	sort.Strings(keys)
	require.Equal(t, declared, keys, "content: %s", c.content)
	return normalized
}

// valueOfArgument returns the normalized variable that the argument of the content uses.
func valueOfArgument(t *testing.T, c normalizedVariablesCapture, normalized map[string]any, argument string) any {
	t.Helper()
	m := regexp.MustCompile(argument + `: ?\$(\w+)`).FindStringSubmatch(c.content)
	require.NotNil(t, m, "argument %s not found in %s", argument, c.content)
	value, ok := normalized[m[1]]
	require.True(t, ok, "variable %s of argument %s missing in %s", m[1], argument, c.normalized)
	return value
}

func TestNormalizedVariables(t *testing.T) {
	t.Parallel()

	run := func(t *testing.T, fn func(t *testing.T, xEnv *testenv.Environment, mod *normalizedVariablesModule)) {
		t.Helper()
		mod := &normalizedVariablesModule{}
		testenv.Run(t, &testenv.Config{
			RouterOptions: []core.Option{core.WithCustomModules(mod)},
		}, func(t *testing.T, xEnv *testenv.Environment) {
			fn(t, xEnv, mod)
		})
	}

	t.Run("an operation whose variable names change when it is normalized exposes variables that match its content", func(t *testing.T) {
		t.Parallel()
		run(t, func(t *testing.T, xEnv *testenv.Environment, mod *normalizedVariablesModule) {
			res := xEnv.MakeGraphQLRequestOK(testenv.GraphQLRequest{
				Query:     `mutation Save($b: Int!, $a: String!) { updateEmployeeTag(id: $b, tag: $a) { id } }`,
				Variables: json.RawMessage(`{"b": 7, "a": "tag-x"}`),
			})
			require.Contains(t, res.Body, `"updateEmployeeTag"`)

			c := mod.last(t)
			normalized := requireKeysMatchContent(t, c)
			require.EqualValues(t, 7, valueOfArgument(t, c, normalized, "id"))
			require.Equal(t, "tag-x", valueOfArgument(t, c, normalized, "tag"))

			// The variables of the request keep the names the client sent.
			require.JSONEq(t, `{"b": 7, "a": "tag-x"}`, c.variables)
			require.NotEqual(t, c.variables, c.normalized, "the names must differ, or this test proves nothing")
		})
	})

	t.Run("inline arguments that the router extracts into variables are exposed under the names of the content", func(t *testing.T) {
		t.Parallel()
		run(t, func(t *testing.T, xEnv *testenv.Environment, mod *normalizedVariablesModule) {
			xEnv.MakeGraphQLRequestOK(testenv.GraphQLRequest{
				Query: `mutation { updateEmployeeTag(id: 7, tag: "inline") { id } }`,
			})

			c := mod.last(t)
			normalized := requireKeysMatchContent(t, c)
			require.EqualValues(t, 7, valueOfArgument(t, c, normalized, "id"))
			require.Equal(t, "inline", valueOfArgument(t, c, normalized, "tag"))
		})
	})

	t.Run("the default value of a variable the request did not send is exposed under the name of the content", func(t *testing.T) {
		t.Parallel()
		run(t, func(t *testing.T, xEnv *testenv.Environment, mod *normalizedVariablesModule) {
			xEnv.MakeGraphQLRequestOK(testenv.GraphQLRequest{
				Query: `query Q($id: Int! = 4) { employee(id: $id) { id } }`,
			})

			c := mod.last(t)
			normalized := requireKeysMatchContent(t, c)
			require.EqualValues(t, 4, valueOfArgument(t, c, normalized, "id"))
		})
	})

	t.Run("variables of a fragment spread directive are resolved by normalization and are not exposed, while the others match the content", func(t *testing.T) {
		t.Parallel()
		run(t, func(t *testing.T, xEnv *testenv.Environment, mod *normalizedVariablesModule) {
			xEnv.MakeGraphQLRequestOK(testenv.GraphQLRequest{
				Query: `query Q($show: Boolean!, $id: Int!) { employee(id: $id) { id ...Tag @include(if: $show) } }
fragment Tag on Employee { tag }`,
				Variables: json.RawMessage(`{"show": true, "id": 3}`),
			})

			c := mod.last(t)
			normalized := requireKeysMatchContent(t, c)
			require.EqualValues(t, 3, valueOfArgument(t, c, normalized, "id"))
			require.Len(t, normalized, 1, "$show is resolved by normalization and the content no longer declares it")
			require.Contains(t, c.content, "tag", "the included fragment is part of the content")
		})
	})

	t.Run("a persisted operation exposes variables that match its content", func(t *testing.T) {
		t.Parallel()
		run(t, func(t *testing.T, xEnv *testenv.Environment, mod *normalizedVariablesModule) {
			// query Employee($id: Int!, $withAligators: Boolean!, $withCats: Boolean!, $skipDogs: Boolean!, $skipMouses: Boolean!)
			xEnv.MakeGraphQLRequestOK(testenv.GraphQLRequest{
				Extensions: []byte(`{"persistedQuery": {"version": 1, "sha256Hash": "6b65c52ed847b8bd573927996913a8516a230fe27fe1bbc8239dd2facaba95d0"}}`),
				Variables:  json.RawMessage(`{"id": 1, "withAligators": true, "withCats": false, "skipDogs": true, "skipMouses": false}`),
				Header:     snapshotClientHeader(),
			})

			c := mod.last(t)
			require.True(t, c.persisted)
			normalized := requireKeysMatchContent(t, c)
			require.EqualValues(t, 1, valueOfArgument(t, c, normalized, "employee\\(id"))
			require.Len(t, normalized, 1, "the @include and @skip variables are resolved by normalization")
		})
	})

	t.Run("a persisted operation exposes the default of a variable the request did not send", func(t *testing.T) {
		t.Parallel()
		run(t, func(t *testing.T, xEnv *testenv.Environment, mod *normalizedVariablesModule) {
			// query Employee($id: Int! = 4, ...)
			xEnv.MakeGraphQLRequestOK(testenv.GraphQLRequest{
				Extensions: []byte(`{"persistedQuery": {"version": 1, "sha256Hash": "79b4aed4b6442e3ffc14e47a648fda7e90c69d020ed50c288152dd3ba25a576c"}}`),
				Variables:  json.RawMessage(`{"withAligators": true, "withCats": false, "skipDogs": true, "skipMouses": false}`),
				Header:     snapshotClientHeader(),
			})

			c := mod.last(t)
			require.True(t, c.persisted)
			normalized := requireKeysMatchContent(t, c)
			require.EqualValues(t, 4, valueOfArgument(t, c, normalized, "employee\\(id"))
		})
	})

	t.Run("a subscription over a WebSocket exposes variables that match its content", func(t *testing.T) {
		t.Parallel()
		run(t, func(t *testing.T, xEnv *testenv.Environment, mod *normalizedVariablesModule) {
			conn := xEnv.InitGraphQLWebSocketConnection(nil, nil, nil)
			require.NoError(t, testenv.WSWriteJSON(t, conn, testenv.WebSocketMessage{
				ID:   "1",
				Type: "subscribe",
				Payload: []byte(`{"query":"subscription S($b: Int!, $a: Int!) { countEmp(max: $b, intervalMilliseconds: $a) }",` +
					`"variables":{"b": 2, "a": 20}}`),
			}))
			var res testenv.WebSocketMessage
			require.NoError(t, testenv.WSReadJSON(t, conn, &res))
			require.Equal(t, "next", res.Type)

			require.Eventually(t, func() bool {
				mod.mu.Lock()
				defer mod.mu.Unlock()
				return len(mod.captures) > 0
			}, 10*time.Second, 50*time.Millisecond)

			c := mod.last(t)
			normalized := requireKeysMatchContent(t, c)
			require.EqualValues(t, 2, valueOfArgument(t, c, normalized, "max"))
			require.EqualValues(t, 20, valueOfArgument(t, c, normalized, "intervalMilliseconds"))
			require.NoError(t, conn.Close())
		})
	})

	t.Run("an operation reaches the origin when a module accepts it only if its variables match its content", func(t *testing.T) {
		t.Parallel()
		// The module stands in for a policy engine: it denies every operation that references a
		// variable its variables don't hold, the case that the original-key Variables() fails.
		deny := &policyModule{}
		testenv.Run(t, &testenv.Config{
			RouterOptions: []core.Option{core.WithCustomModules(deny)},
		}, func(t *testing.T, xEnv *testenv.Environment) {
			res, err := xEnv.MakeGraphQLRequest(testenv.GraphQLRequest{
				Query:     `mutation Save($b: Int!, $a: String!) { updateEmployeeTag(id: $b, tag: $a) { id } }`,
				Variables: json.RawMessage(`{"b": 7, "a": "tag-x"}`),
			})
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, res.Response.StatusCode)
			require.Contains(t, res.Body, `"updateEmployeeTag"`)
			require.Equal(t, 1, deny.allowed())
		})
	})
}

type policyModule struct {
	mu    sync.Mutex
	count int
}

func (m *policyModule) Middleware(ctx core.RequestContext, next http.Handler) {
	op := ctx.Operation()
	vars := op.NormalizedVariables()
	for _, match := range declaredVariable.FindAllStringSubmatch(op.Content(), -1) {
		if vars == nil || vars.Get(match[1]) == nil {
			ctx.ResponseWriter().WriteHeader(http.StatusForbidden)
			return
		}
	}
	m.mu.Lock()
	m.count++
	m.mu.Unlock()
	next.ServeHTTP(ctx.ResponseWriter(), ctx.Request())
}

func (m *policyModule) allowed() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.count
}

func (m *policyModule) Module() core.ModuleInfo {
	return core.ModuleInfo{ID: "normalizedVariablesPolicyModule", New: func() core.Module { return m }}
}
