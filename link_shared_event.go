package slacker

import (
	"net/url"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
)

// LinkSharedEvent contains details common to message based events, including the
// raw event as returned from Slack along with the corresponding event type.
// The struct should be kept minimal and only include data that is commonly
// used to prevent frequent type assertions when evaluating the event.
type LinkSharedEvent struct {
	// Channel ID where the message was sent
	ChannelID string

	// Channel contains information about the channel
	Channel *slack.Channel

	// User ID of the sender
	UserID string

	// UserProfile contains all the information details of a given user
	UserProfile *slack.UserProfile

	// Text is the unalterted text of the message, as returned by Slack
	Links []url.URL

	// TimeStamp is the message timestamp. For events that do not support
	// threading (eg. slash commands) this will be unset.
	// will be left unset.
	TimeStamp string

	// ThreadTimeStamp is the message thread timestamp. For events that do not
	// support threading (eg. slash commands) this will be unset.
	ThreadTimeStamp string

	// Data is the raw event data returned from slack. Using Type, you can assert
	// this into a slackevents *Event struct.
	Data any

	// Type is the type of the event, as returned by Slack. For instance,
	// `app_mention` or `message`
	Type string
}

// InThread indicates if a message event took place in a thread.
func (e *LinkSharedEvent) InThread() bool {
	return isMessageInThread(e.ThreadTimeStamp, e.TimeStamp)
}

// newMessageEvent creates a new message event structure
func newLinkSharedEvent(logger Logger, slackClient *slack.Client, event any) *LinkSharedEvent {
	var messageEvent *LinkSharedEvent

	switch ev := event.(type) {
	case *slackevents.LinkSharedEvent:
		links := []url.URL{}
		for _, link := range ev.Links {
			if val, err := url.Parse(link.URL); err == nil {
				// ignore malformed links
			} else {
				links = append(links, *val)
			}
		}

		messageEvent = &LinkSharedEvent{
			ChannelID:       ev.Channel,
			Channel:         getChannel(logger, slackClient, ev.Channel),
			UserID:          ev.User,
			UserProfile:     getUserProfile(logger, slackClient, ev.User),
			Links:           links,
			Data:            event,
			Type:            ev.Type,
			TimeStamp:       ev.TimeStamp,
			ThreadTimeStamp: ev.ThreadTimeStamp,
		}
	default:
		return nil
	}

	return messageEvent
}
