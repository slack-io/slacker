package slacker

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/slack-go/slack"
	"github.com/slack-io/proper"
)

// noopLogger is a Logger that discards everything, so tests don't spam stdout.
type noopLogger struct{}

func (noopLogger) Debug(msg string, args ...any) {}
func (noopLogger) Info(msg string, args ...any)  {}
func (noopLogger) Warn(msg string, args ...any)  {}
func (noopLogger) Error(msg string, args ...any) {}

// capturingRoundTripper records the context of the last request it served, and
// returns a canned success response so callers like PostMessageContext parse
// without error.
type capturingRoundTripper struct {
	capturedCtx context.Context
}

func (rt *capturingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.capturedCtx = req.Context()
	body := `{"ok": true, "channel": "C1", "ts": "1"}`
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewBufferString(body)),
		Header:     make(http.Header),
	}, nil
}

// newCapturingSlackClient builds a real *slack.Client whose HTTP transport is a
// capturingRoundTripper, using the WithHTTPClient option added alongside this fix.
func newCapturingSlackClient() (*slack.Client, *capturingRoundTripper) {
	rt := &capturingRoundTripper{}
	client := slack.New("xoxb-test", slack.OptionHTTPClient(&http.Client{Transport: rt}))
	return client, rt
}

type ctxKey string

const testCtxKey ctxKey = "test-key"

func TestCommandContext_WithContext(t *testing.T) {
	slackClient, rt := newCapturingSlackClient()
	ctx1 := context.WithValue(context.Background(), testCtxKey, "one")
	event := &MessageEvent{ChannelID: "C1", UserID: "U1", TimeStamp: "1"}
	cc1 := newCommandContext(ctx1, noopLogger{}, slackClient, event, &CommandDefinition{}, proper.NewProperties(map[string]string{}))

	ctx2 := context.WithValue(context.Background(), testCtxKey, "two")
	cc2 := cc1.WithContext(ctx2)

	if cc2 == cc1 {
		t.Fatal("expected WithContext to return a different *CommandContext, got the same pointer")
	}
	if cc1.Context() != ctx1 {
		t.Fatal("expected WithContext to leave the receiver's context unchanged")
	}
	if cc2.Context() != ctx2 {
		t.Fatal("expected the copy's context to be the new context")
	}

	if _, err := cc2.Response().Reply("hello"); err != nil {
		t.Fatalf("unexpected error from Reply: %v", err)
	}
	if got := rt.capturedCtx.Value(testCtxKey); got != "two" {
		t.Fatalf("expected Reply to issue its Slack API call with the new context, got context value %v", got)
	}
}

func TestInteractionContext_WithContext(t *testing.T) {
	slackClient, rt := newCapturingSlackClient()
	ctx1 := context.WithValue(context.Background(), testCtxKey, "one")
	callback := &slack.InteractionCallback{
		Channel:   slack.Channel{GroupConversation: slack.GroupConversation{Conversation: slack.Conversation{ID: "C1"}}},
		User:      slack.User{ID: "U1"},
		MessageTs: "1",
	}
	cc1 := newInteractionContext(ctx1, noopLogger{}, slackClient, callback, &InteractionDefinition{})

	ctx2 := context.WithValue(context.Background(), testCtxKey, "two")
	cc2 := cc1.WithContext(ctx2)

	if cc2 == cc1 {
		t.Fatal("expected WithContext to return a different *InteractionContext, got the same pointer")
	}
	if cc1.Context() != ctx1 {
		t.Fatal("expected WithContext to leave the receiver's context unchanged")
	}
	if cc2.Context() != ctx2 {
		t.Fatal("expected the copy's context to be the new context")
	}

	if _, err := cc2.Response().Reply("hello"); err != nil {
		t.Fatalf("unexpected error from Reply: %v", err)
	}
	if got := rt.capturedCtx.Value(testCtxKey); got != "two" {
		t.Fatalf("expected Reply to issue its Slack API call with the new context, got context value %v", got)
	}
}

func TestJobContext_WithContext(t *testing.T) {
	slackClient, rt := newCapturingSlackClient()
	ctx1 := context.WithValue(context.Background(), testCtxKey, "one")
	cc1 := newJobContext(ctx1, noopLogger{}, slackClient, &JobDefinition{})

	ctx2 := context.WithValue(context.Background(), testCtxKey, "two")
	cc2 := cc1.WithContext(ctx2)

	if cc2 == cc1 {
		t.Fatal("expected WithContext to return a different *JobContext, got the same pointer")
	}
	if cc1.Context() != ctx1 {
		t.Fatal("expected WithContext to leave the receiver's context unchanged")
	}
	if cc2.Context() != ctx2 {
		t.Fatal("expected the copy's context to be the new context")
	}

	if _, err := cc2.Response().Post("C1", "hello"); err != nil {
		t.Fatalf("unexpected error from Post: %v", err)
	}
	if got := rt.capturedCtx.Value(testCtxKey); got != "two" {
		t.Fatalf("expected Post to issue its Slack API call with the new context, got context value %v", got)
	}
}
