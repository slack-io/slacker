package slacker

import (
	"context"
	"net/http"
	"time"

	"github.com/slack-go/slack"
)

// ClientOption an option for client values
type ClientOption func(*clientOptions)

// WithAPIURL sets the API URL (for testing)
func WithAPIURL(url string) ClientOption {
	return func(defaults *clientOptions) {
		defaults.APIURL = url
	}
}

// WithDebug sets debug toggle
func WithDebug(debug bool) ClientOption {
	return func(defaults *clientOptions) {
		defaults.Debug = debug
	}
}

// WithBotMode instructs Slacker on how to handle message events coming from a bot.
func WithBotMode(mode BotMode) ClientOption {
	return func(defaults *clientOptions) {
		defaults.BotMode = mode
	}
}

// WithLogger sets slacker logger
func WithLogger(logger Logger) ClientOption {
	return func(defaults *clientOptions) {
		defaults.Logger = logger
	}
}

// WithCronLocation overrides the timezone of the cron instance.
func WithCronLocation(location *time.Location) ClientOption {
	return func(defaults *clientOptions) {
		defaults.CronLocation = location
	}
}

// WithHTTPClient sets a custom HTTP client for the underlying Slack API
// client, e.g. to inject request instrumentation, custom timeouts, or a
// proxying transport. If unset, slack-go/slack's default (&http.Client{})
// is used, matching existing behaviour.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(defaults *clientOptions) {
		defaults.HTTPClient = client
	}
}

// EventContextFunc lets a caller derive a per-event context (e.g. one
// carrying a tracing span) before slacker enriches the raw event with
// conversations.info/users.info/bots.info lookups. The returned cleanup func
// must be non-nil (mirroring context.CancelFunc — return func(){} if there's
// nothing to clean up); it is called via defer once the whole dispatch for
// this event — enrichment, command/interaction routing, and the matched
// handler — has returned, so it's safe to end a span there.
type EventContextFunc func(ctx context.Context, event any) (context.Context, func())

// WithEventContext sets a hook for deriving a per-event context before
// slacker's own pre-dispatch enrichment (channel/user/bot lookups) runs.
func WithEventContext(fn EventContextFunc) ClientOption {
	return func(defaults *clientOptions) {
		defaults.EventContextFunc = fn
	}
}

type clientOptions struct {
	APIURL           string
	Debug            bool
	BotMode          BotMode
	Logger           Logger
	CronLocation     *time.Location
	HTTPClient       *http.Client
	EventContextFunc EventContextFunc
}

func newClientOptions(options ...ClientOption) *clientOptions {
	config := &clientOptions{
		APIURL:       slack.APIURL,
		Debug:        false,
		BotMode:      BotModeIgnoreAll,
		CronLocation: time.Local,
	}

	for _, option := range options {
		option(config)
	}

	if config.Logger == nil {
		config.Logger = newBuiltinLogger(config.Debug)
	}
	return config
}

// ReplyOption an option for reply values
type ReplyOption func(*replyOptions)

// WithAttachments sets message attachments
func WithAttachments(attachments []slack.Attachment) ReplyOption {
	return func(defaults *replyOptions) {
		defaults.Attachments = attachments
	}
}

// WithInThread specifies whether to reply inside a thread of the original message
func WithInThread(inThread bool) ReplyOption {
	return func(defaults *replyOptions) {
		defaults.InThread = &inThread
	}
}

// WithReplace replaces the original message
func WithReplace(originalMessageTS string) ReplyOption {
	return func(defaults *replyOptions) {
		defaults.ReplaceMessageTS = originalMessageTS
	}
}

// WithEphemeral sets the message as ephemeral
func WithEphemeral() ReplyOption {
	return func(defaults *replyOptions) {
		defaults.IsEphemeral = true
	}
}

// WithSchedule sets message's schedule
func WithSchedule(timestamp time.Time) ReplyOption {
	return func(defaults *replyOptions) {
		defaults.ScheduleTime = &timestamp
	}
}

// WithUnfurlLinks sets the unfurl_links option
func WithUnfurlLinks(unfurlLinks bool) ReplyOption {
	return func(defaults *replyOptions) {
		defaults.UnfurlLinks = &unfurlLinks
	}
}

type replyOptions struct {
	Attachments      []slack.Attachment
	InThread         *bool
	ReplaceMessageTS string
	IsEphemeral      bool
	ScheduleTime     *time.Time
	UnfurlLinks      *bool
}

// newReplyOptions builds our ReplyOptions from zero or more ReplyOption.
func newReplyOptions(options ...ReplyOption) *replyOptions {
	config := &replyOptions{
		Attachments: []slack.Attachment{},
		InThread:    nil,
	}

	for _, option := range options {
		option(config)
	}
	return config
}

// PostOption an option for post values
type PostOption func(*postOptions)

// SetAttachments sets message attachments
func SetAttachments(attachments []slack.Attachment) PostOption {
	return func(defaults *postOptions) {
		defaults.Attachments = attachments
	}
}

// SetThreadTS specifies whether to reply inside a thread
func SetThreadTS(threadTS string) PostOption {
	return func(defaults *postOptions) {
		defaults.ThreadTS = threadTS
	}
}

// SetReplace sets message url to be replaced
func SetReplace(originalMessageTS string) PostOption {
	return func(defaults *postOptions) {
		defaults.ReplaceMessageTS = originalMessageTS
	}
}

// SetEphemeral sets the user who receives the ephemeral message
func SetEphemeral(userID string) PostOption {
	return func(defaults *postOptions) {
		defaults.EphemeralUserID = userID
	}
}

// SetSchedule sets message's schedule
func SetSchedule(timestamp time.Time) PostOption {
	return func(defaults *postOptions) {
		defaults.ScheduleTime = &timestamp
	}
}

// SetUnfurlLinks sets the unfurl_links option
func SetUnfurlLinks(unfurlLinks bool) PostOption {
	return func(defaults *postOptions) {
		defaults.UnfurlLinks = &unfurlLinks
	}
}

type postOptions struct {
	Attachments      []slack.Attachment
	ThreadTS         string
	ReplaceMessageTS string
	EphemeralUserID  string
	ScheduleTime     *time.Time
	UnfurlLinks      *bool
}

// newPostOptions builds our PostOptions from zero or more PostOption.
func newPostOptions(options ...PostOption) *postOptions {
	config := &postOptions{
		Attachments: []slack.Attachment{},
	}

	for _, option := range options {
		option(config)
	}
	return config
}
