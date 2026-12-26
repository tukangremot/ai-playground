package slack

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newMockClient(status int, body string) *Client {
	return NewClient(Config{
		BaseURL:  "https://slack.com/api",
		BotToken: "xoxb-test",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: status,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			}),
		},
	})
}

func TestSlackResponses(t *testing.T) {
	ctx := context.Background()

	t.Run("http error", func(t *testing.T) {
		c := newMockClient(http.StatusInternalServerError, "internal error")
		if _, err := c.SendMessage(ctx, SendMessageRequest{Channel: "C1", Text: "hi"}); err == nil {
			t.Fatal("expected error on HTTP 500")
		}
	})

	t.Run("slack ok false on 200", func(t *testing.T) {
		c := newMockClient(http.StatusOK, `{"ok":false,"error":"channel_not_found"}`)
		if _, err := c.SendMessage(ctx, SendMessageRequest{Channel: "C1", Text: "hi"}); err == nil {
			t.Fatal("expected error when ok=false")
		}
		if _, err := c.ListChannels(ctx, ListChannelsRequest{}); err == nil {
			t.Fatal("expected error when ok=false on ListChannels")
		}
	})

	t.Run("success", func(t *testing.T) {
		c := newMockClient(http.StatusOK, `{"ok":true,"channel":"C1","ts":"123.456"}`)
		resp, err := c.SendMessage(ctx, SendMessageRequest{Channel: "C1", Text: "hi"})
		if err != nil || !resp.OK || resp.TS != "123.456" {
			t.Fatalf("expected success, got resp=%+v err=%v", resp, err)
		}
	})
}
