package core

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/wundergraph/cosmo/router/pkg/authentication"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/engine/resolve"
	"go.uber.org/zap"
)

// This file holds the per-subscriber event hook for HTTP subscriptions (SSE GET, SSE POST and
// multipart). It is kept apart from graphql_handler.go and graph_server.go on purpose, so that
// upstream changes to those files rarely conflict with it. Only a few wiring lines refer to it.

// subscriptionEventHandlerTimeout bounds one OnSubscriptionEvent call.
const subscriptionEventHandlerTimeout = 5 * time.Second

// SubscriptionEventInfo is bounded metadata about one subscription event. It is safe to log.
type SubscriptionEventInfo struct {
	// Sequence counts the events evaluated for this subscriber, starting at 1.
	Sequence uint64
	// Size is the size of the response envelope in bytes.
	Size int
	// Terminal is true when the engine ends the subscription with this payload (a fatal error).
	Terminal bool
}

// SubscriptionEventHandlerContext describes one event for one subscriber.
type SubscriptionEventHandlerContext interface {
	// Context is the subscriber's context. It is canceled when the client disconnects, when the
	// subscription ends, and when the handler's time limit expires.
	Context() context.Context
	// Request is the original request of the subscriber.
	Request() *http.Request
	// Logger is the logger for the request.
	Logger() *zap.Logger
	// Operation is the GraphQL operation of the subscription.
	Operation() OperationContext
	// Authentication is the authentication of the subscriber, captured when the subscription started.
	Authentication() authentication.Authentication
	// Event is bounded metadata for audit logging.
	Event() SubscriptionEventInfo
	// Response is the final GraphQL response envelope (data, errors, extensions) for this event,
	// before SSE or multipart framing. Do not modify or keep it.
	Response() []byte
}

// SubscriptionEventHandler is called for each event of each subscriber, after GraphQL
// execution and before the event is written to the client.
//
// It applies to GraphQL subscriptions over HTTP (SSE GET, SSE POST, multipart). It does not apply to WebSockets.
//
// Return nil to deliver the event. Return DenySubscriptionEvent(...) to deny it, or any other error
// to fail. In both cases the event is not delivered, the client gets a fixed error response without
// the event, and only this subscriber is closed. A handler that panics or exceeds its time limit
// counts as failing. With several handlers, they run in module priority order and the first denial or
// error stops the rest.
//
// The handler runs once per event, on the goroutine that serves that subscriber, so a slow handler
// delays only that subscriber's events. Keep it fast. Heartbeats and the complete event don't call it.
type SubscriptionEventHandler interface {
	OnSubscriptionEvent(ctx SubscriptionEventHandlerContext) error
}

// SubscriptionEventDeniedError is returned by a SubscriptionEventHandler to deny an event.
type SubscriptionEventDeniedError struct {
	// Reason is for logs only. It is never sent to the client.
	Reason string
}

func (e *SubscriptionEventDeniedError) Error() string {
	return "subscription event denied: " + e.Reason
}

// DenySubscriptionEvent returns an error that denies the event and closes the subscriber.
func DenySubscriptionEvent(reason string) error {
	return &SubscriptionEventDeniedError{Reason: reason}
}

var (
	errSubscriptionEventDenied = errors.New("subscription event denied")
	errSubscriptionEventFailed = errors.New("subscription event handler failed")

	deniedEventResponse = []byte(`{"errors":[{"message":"Subscription event not permitted"}]}`)
	failedEventResponse = []byte(`{"errors":[{"message":"Subscription terminated"}]}`)
)

func collectSubscriptionEventHandlers(modules []Module) []SubscriptionEventHandler {
	var handlers []SubscriptionEventHandler
	for _, m := range modules {
		if h, ok := m.(SubscriptionEventHandler); ok {
			handlers = append(handlers, h)
		}
	}
	return handlers
}

// wrapSubscriptionEventWriter returns w unchanged when there are no handlers.
func wrapSubscriptionEventWriter(
	handlers []SubscriptionEventHandler,
	ctx context.Context,
	reqCtx *requestContext,
	w resolve.SubscriptionResponseWriter,
) resolve.SubscriptionResponseWriter {
	if len(handlers) == 0 {
		return w
	}
	return &subscriptionEventWriter{
		inner:          w,
		handlers:       handlers,
		ctx:            ctx,
		request:        reqCtx.request,
		logger:         reqCtx.logger.With(zap.String("component", "subscription_event_hook")),
		operation:      reqCtx.operation,
		authentication: reqCtx.Authentication(),
	}
}

// subscriptionEventWriter sits between the resolver and the HTTP writer of one subscriber. The resolver
// writes one response envelope per event and then calls Flush, so Flush is where the event is checked.
type subscriptionEventWriter struct {
	inner    resolve.SubscriptionResponseWriter
	handlers []SubscriptionEventHandler
	buf      bytes.Buffer
	sequence uint64

	ctx            context.Context
	request        *http.Request
	logger         *zap.Logger
	operation      OperationContext
	authentication authentication.Authentication
}

var _ resolve.SubscriptionResponseWriter = (*subscriptionEventWriter)(nil)

func (w *subscriptionEventWriter) Write(p []byte) (int, error) { return w.buf.Write(p) }

func (w *subscriptionEventWriter) Heartbeat() error { return w.inner.Heartbeat() }

func (w *subscriptionEventWriter) Complete() { w.inner.Complete() }

func (w *subscriptionEventWriter) Flush() error {
	payload := bytes.Clone(w.buf.Bytes())
	w.buf.Reset()

	if err := w.check(payload, false); err != nil {
		w.inner.Error(w.responseFor(err))
		return err
	}
	if _, err := w.inner.Write(payload); err != nil {
		return err
	}
	return w.inner.Flush()
}

func (w *subscriptionEventWriter) Error(data []byte) {
	if err := w.check(data, true); err != nil {
		data = w.responseFor(err)
	}
	w.inner.Error(data)
}

func (w *subscriptionEventWriter) responseFor(err error) []byte {
	if errors.Is(err, errSubscriptionEventDenied) {
		return deniedEventResponse
	}
	return failedEventResponse
}

// check runs the handlers. It returns nil to deliver the event, or an error that wraps
// errSubscriptionEventDenied or errSubscriptionEventFailed.
func (w *subscriptionEventWriter) check(payload []byte, terminal bool) (err error) {
	w.sequence++
	ctx, cancel := context.WithTimeout(w.ctx, subscriptionEventHandlerTimeout)
	defer cancel()

	hookCtx := &subscriptionEventHookContext{
		ctx:            ctx,
		request:        w.request,
		logger:         w.logger,
		operation:      w.operation,
		authentication: w.authentication,
		event:          SubscriptionEventInfo{Sequence: w.sequence, Size: len(payload), Terminal: terminal},
		response:       payload,
	}

	defer func() {
		if r := recover(); r != nil {
			w.logger.Error("subscription event handler panicked", zap.Any("panic", r), zap.Uint64("sequence", w.sequence))
			err = errSubscriptionEventFailed
		}
	}()

	for _, h := range w.handlers {
		herr := h.OnSubscriptionEvent(hookCtx)
		if herr == nil && ctx.Err() != nil {
			herr = fmt.Errorf("handler did not finish in time: %w", ctx.Err())
		}
		if herr == nil {
			continue
		}
		var denied *SubscriptionEventDeniedError
		if errors.As(herr, &denied) {
			w.logger.Info("subscription event denied", zap.String("reason", denied.Reason), zap.Uint64("sequence", w.sequence))
			return errSubscriptionEventDenied
		}
		w.logger.Error("subscription event handler failed", zap.Error(herr), zap.Uint64("sequence", w.sequence))
		return errSubscriptionEventFailed
	}
	return nil
}

type subscriptionEventHookContext struct {
	ctx            context.Context
	request        *http.Request
	logger         *zap.Logger
	operation      OperationContext
	authentication authentication.Authentication
	event          SubscriptionEventInfo
	response       []byte
}

func (c *subscriptionEventHookContext) Context() context.Context { return c.ctx }
func (c *subscriptionEventHookContext) Request() *http.Request   { return c.request }
func (c *subscriptionEventHookContext) Logger() *zap.Logger      { return c.logger }
func (c *subscriptionEventHookContext) Operation() OperationContext {
	return c.operation
}
func (c *subscriptionEventHookContext) Authentication() authentication.Authentication {
	return c.authentication
}
func (c *subscriptionEventHookContext) Event() SubscriptionEventInfo { return c.event }
func (c *subscriptionEventHookContext) Response() []byte             { return c.response }
