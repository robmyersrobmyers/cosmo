package module_test

import (
	"bufio"
	"bytes"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wundergraph/cosmo/router-tests/testenv"
	"github.com/wundergraph/cosmo/router/core"
)

type subscriptionEventRecord struct {
	sequence      uint64
	size          int
	operationName string
	opType        string
	response      string
	user          string
}

// subscriptionEventModule denies, fails or panics at the event given by the request's
// X-Deny-At header, using the mode in X-Mode, and records every event it sees.
type subscriptionEventModule struct {
	mu      sync.Mutex
	records []subscriptionEventRecord
}

func (m *subscriptionEventModule) Module() core.ModuleInfo {
	return core.ModuleInfo{ID: "subscriptionEventModule", New: func() core.Module { return m }}
}

func (m *subscriptionEventModule) OnSubscriptionEvent(ctx core.SubscriptionEventHandlerContext) error {
	ev := ctx.Event()
	m.mu.Lock()
	m.records = append(m.records, subscriptionEventRecord{
		sequence:      ev.Sequence,
		size:          ev.Size,
		operationName: ctx.Operation().Name(),
		opType:        ctx.Operation().Type(),
		response:      string(ctx.Response()),
		user:          ctx.Request().Header.Get("X-User"),
	})
	m.mu.Unlock()

	at, _ := strconv.Atoi(ctx.Request().Header.Get("X-Deny-At"))
	if at == 0 || ev.Sequence != uint64(at) {
		return nil
	}
	switch ctx.Request().Header.Get("X-Mode") {
	case "error":
		return errors.New("boom")
	case "panic":
		panic("boom")
	}
	return core.DenySubscriptionEvent("not allowed for " + ctx.Request().Header.Get("X-User"))
}

func (m *subscriptionEventModule) recordsFor(user string) []subscriptionEventRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []subscriptionEventRecord
	for _, r := range m.records {
		if r.user == user {
			out = append(out, r)
		}
	}
	return out
}

type sseResult struct {
	status   int
	data     []string
	complete bool
}

func readSSE(t *testing.T, req *http.Request) sseResult {
	t.Helper()
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	res := sseResult{status: resp.StatusCode}
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "event: complete":
			res.complete = true
		case strings.HasPrefix(line, "data: ") && len(line) > len("data: "):
			res.data = append(res.data, strings.TrimPrefix(line, "data: "))
		}
	}
	return res
}

const subscriptionEventQuery = `subscription CountIt { countEmp(max: 4, intervalMilliseconds: 20) }`

func subscriptionEventPost(t *testing.T, xEnv *testenv.Environment, headers map[string]string) *http.Request {
	t.Helper()
	body := `{"operationName":"CountIt","query":"` + subscriptionEventQuery + `"}`
	req, err := http.NewRequest(http.MethodPost, xEnv.GraphQLRequestURL(), bytes.NewReader([]byte(body)))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req
}

func subscriptionEventGet(t *testing.T, xEnv *testenv.Environment, headers map[string]string) *http.Request {
	t.Helper()
	q := url.Values{"query": {subscriptionEventQuery}, "operationName": {"CountIt"}, "wg_sse": {""}}
	req, err := http.NewRequest(http.MethodGet, xEnv.GraphQLRequestURL()+"?"+q.Encode(), nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req
}

func TestSubscriptionEventHandler(t *testing.T) {
	t.Parallel()

	newReq := map[string]func(*testing.T, *testenv.Environment, map[string]string) *http.Request{
		"SSE POST": subscriptionEventPost,
		"SSE GET":  subscriptionEventGet,
	}

	for name, build := range newReq {
		t.Run(name+" delivers every event when the handler allows", func(t *testing.T) {
			t.Parallel()
			mod := &subscriptionEventModule{}
			testenv.Run(t, &testenv.Config{
				RouterOptions: []core.Option{core.WithCustomModules(mod)},
			}, func(t *testing.T, xEnv *testenv.Environment) {
				res := readSSE(t, build(t, xEnv, map[string]string{"X-User": "allow"}))
				require.Equal(t, http.StatusOK, res.status)
				require.Len(t, res.data, 5)
				require.True(t, res.complete)

				recs := mod.recordsFor("allow")
				require.Len(t, recs, 5)
				for i, r := range recs {
					require.Equal(t, uint64(i+1), r.sequence)
					require.Equal(t, "CountIt", r.operationName)
					require.Equal(t, "subscription", r.opType)
					require.Equal(t, len(r.response), r.size)
					require.JSONEq(t, `{"data":{"countEmp":`+strconv.Itoa(i)+`}}`, r.response)
				}
			})
		})

		t.Run(name+" a denied event is not delivered and closes only that subscriber", func(t *testing.T) {
			t.Parallel()
			mod := &subscriptionEventModule{}
			testenv.Run(t, &testenv.Config{
				RouterOptions: []core.Option{core.WithCustomModules(mod)},
			}, func(t *testing.T, xEnv *testenv.Environment) {
				var wg sync.WaitGroup
				var denied, other sseResult
				wg.Add(2)
				go func() {
					defer wg.Done()
					denied = readSSE(t, build(t, xEnv, map[string]string{"X-User": "denied", "X-Deny-At": "3"}))
				}()
				go func() {
					defer wg.Done()
					other = readSSE(t, build(t, xEnv, map[string]string{"X-User": "other"}))
				}()
				wg.Wait()

				require.Len(t, denied.data, 3, "two events, then the fixed error")
				require.JSONEq(t, `{"data":{"countEmp":0}}`, denied.data[0])
				require.JSONEq(t, `{"data":{"countEmp":1}}`, denied.data[1])
				require.JSONEq(t, `{"errors":[{"message":"Subscription event not permitted"}]}`, denied.data[2])
				for _, d := range denied.data {
					require.NotContains(t, d, `"countEmp":2`)
				}
				require.NotContains(t, strings.Join(denied.data, ""), "denied", "the reason stays out of the response")
				require.Len(t, mod.recordsFor("denied"), 3, "no events are evaluated after the denial")

				require.Len(t, other.data, 5, "other subscribers are not affected")
				require.True(t, other.complete)
			})
		})
	}

	t.Run("an error or a panic closes the subscriber", func(t *testing.T) {
		t.Parallel()
		for _, mode := range []string{"error", "panic"} {
			mod := &subscriptionEventModule{}
			testenv.Run(t, &testenv.Config{
				RouterOptions: []core.Option{core.WithCustomModules(mod)},
			}, func(t *testing.T, xEnv *testenv.Environment) {
				res := readSSE(t, subscriptionEventPost(t, xEnv, map[string]string{"X-User": mode, "X-Deny-At": "2", "X-Mode": mode}))
				require.Len(t, res.data, 2, mode)
				require.JSONEq(t, `{"data":{"countEmp":0}}`, res.data[0])
				require.JSONEq(t, `{"errors":[{"message":"Subscription terminated"}]}`, res.data[1])
			})
		}
	})
}
