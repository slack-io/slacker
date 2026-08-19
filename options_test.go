package slacker

import (
	"net/http"
	"testing"
)

func TestNewClientOptions_HTTPClient(t *testing.T) {
	t.Run("defaults to nil", func(t *testing.T) {
		options := newClientOptions()
		if options.HTTPClient != nil {
			t.Fatalf("expected HTTPClient to be nil by default, got %+v", options.HTTPClient)
		}
	})

	t.Run("WithHTTPClient sets the client", func(t *testing.T) {
		customClient := &http.Client{}
		options := newClientOptions(WithHTTPClient(customClient))
		if options.HTTPClient != customClient {
			t.Fatalf("expected HTTPClient to be %+v, got %+v", customClient, options.HTTPClient)
		}
	})
}

func TestNewSlackOptions_HTTPClient(t *testing.T) {
	tests := []struct {
		name       string
		httpClient *http.Client
		wantLen    int
	}{
		{
			name:       "no HTTPClient option appended when unset",
			httpClient: nil,
			wantLen:    3, // OptionDebug + OptionAppLevelToken + OptionAPIURL (default APIURL is non-empty)
		},
		{
			name:       "HTTPClient option appended when set",
			httpClient: &http.Client{},
			wantLen:    4, // OptionDebug + OptionAppLevelToken + OptionAPIURL + OptionHTTPClient
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := newClientOptions()
			options.HTTPClient = tt.httpClient

			slackOptions := newSlackOptions("app-token", options)
			if len(slackOptions) != tt.wantLen {
				t.Fatalf("expected %d slack options, got %d", tt.wantLen, len(slackOptions))
			}
		})
	}
}
