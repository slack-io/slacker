package slacker

import (
	"context"
	"net/http"
	"testing"

	"github.com/slack-go/slack"
)

// newEventContextTestClient builds a real *Slacker (via NewClient, so all the
// usual defaults apply) whose underlying Slack API calls are captured by rt,
// with any additional options layered on top (e.g. WithEventContext).
func newEventContextTestClient(rt *capturingRoundTripper, opts ...ClientOption) *Slacker {
	base := []ClientOption{
		WithHTTPClient(&http.Client{Transport: rt}),
		WithLogger(noopLogger{}),
	}
	return NewClient("xoxb-test", "xapp-test", append(base, opts...)...)
}

func TestHandleMessageEvent_NoEventContextFunc_CtxFlowsUnchanged(t *testing.T) {
	rt := &capturingRoundTripper{}
	s := newEventContextTestClient(rt)

	ctx := context.WithValue(context.Background(), testCtxKey, "direct")
	s.handleMessageEvent(ctx, &slack.SlashCommand{ChannelID: "C1", UserID: "U1", Command: "/foo"})

	if got := rt.capturedCtx.Value(testCtxKey); got != "direct" {
		t.Fatalf("expected message-event enrichment to use the caller's context, got context value %v", got)
	}
}

func TestHandleMessageEvent_WithEventContext_DerivesContextAndCleansUp(t *testing.T) {
	rt := &capturingRoundTripper{}
	cleanupCalls := 0
	fn := EventContextFunc(func(ctx context.Context, event any) (context.Context, func()) {
		return context.WithValue(ctx, testCtxKey, "derived"), func() { cleanupCalls++ }
	})
	s := newEventContextTestClient(rt, WithEventContext(fn))

	s.handleMessageEvent(context.Background(), &slack.SlashCommand{ChannelID: "C1", UserID: "U1", Command: "/foo"})

	if got := rt.capturedCtx.Value(testCtxKey); got != "derived" {
		t.Fatalf("expected message-event enrichment to use the derived context, got context value %v", got)
	}
	if cleanupCalls != 1 {
		t.Fatalf("expected the cleanup func to be called exactly once after dispatch returned, got %d calls", cleanupCalls)
	}
}

func TestHandleInteractionEvent_NoEventContextFunc_CtxFlowsUnchanged(t *testing.T) {
	rt := &capturingRoundTripper{}
	s := newEventContextTestClient(rt)
	s.AddInteraction(&InteractionDefinition{
		InteractionID: "test-shortcut",
		Type:          slack.InteractionTypeShortcut,
		Handler:       func(ic *InteractionContext) { _, _ = ic.Response().Reply("hello") },
	})

	ctx := context.WithValue(context.Background(), testCtxKey, "direct")
	callback := &slack.InteractionCallback{
		Type:       slack.InteractionTypeShortcut,
		CallbackID: "test-shortcut",
		Channel:    slack.Channel{GroupConversation: slack.GroupConversation{Conversation: slack.Conversation{ID: "C1"}}},
		User:       slack.User{ID: "U1"},
		MessageTs:  "1",
	}
	s.handleInteractionEvent(ctx, callback)

	if got := rt.capturedCtx.Value(testCtxKey); got != "direct" {
		t.Fatalf("expected the interaction handler's Reply to use the caller's context, got context value %v", got)
	}
}

func TestHandleInteractionEvent_WithEventContext_DerivesContextAndCleansUp(t *testing.T) {
	rt := &capturingRoundTripper{}
	cleanupCalls := 0
	fn := EventContextFunc(func(ctx context.Context, event any) (context.Context, func()) {
		return context.WithValue(ctx, testCtxKey, "derived"), func() { cleanupCalls++ }
	})
	s := newEventContextTestClient(rt, WithEventContext(fn))
	s.AddInteraction(&InteractionDefinition{
		InteractionID: "test-shortcut",
		Type:          slack.InteractionTypeShortcut,
		Handler:       func(ic *InteractionContext) { _, _ = ic.Response().Reply("hello") },
	})

	callback := &slack.InteractionCallback{
		Type:       slack.InteractionTypeShortcut,
		CallbackID: "test-shortcut",
		Channel:    slack.Channel{GroupConversation: slack.GroupConversation{Conversation: slack.Conversation{ID: "C1"}}},
		User:       slack.User{ID: "U1"},
		MessageTs:  "1",
	}
	s.handleInteractionEvent(context.Background(), callback)

	if got := rt.capturedCtx.Value(testCtxKey); got != "derived" {
		t.Fatalf("expected the interaction handler's Reply to use the derived context, got context value %v", got)
	}
	if cleanupCalls != 1 {
		t.Fatalf("expected the cleanup func to be called exactly once after dispatch returned, got %d calls", cleanupCalls)
	}
}
