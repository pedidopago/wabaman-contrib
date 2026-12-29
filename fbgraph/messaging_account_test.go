package fbgraph

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type captureTransport struct{ body []byte }

func (t *captureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var err error
	if t.body, err = io.ReadAll(req.Body); err != nil {
		return nil, err
	}
	_ = req.Body.Close()

	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{}`)), Header: make(http.Header)}, nil
}

func TestMessagingAccountID(t *testing.T) {
	send := (*Client).SendMessage
	for _, tc := range []struct {
		name   string
		send   func(*Client, context.Context, string, *MessageObject) (*MessageObjectResult, error)
		client string
		msg    string
		want   any
	}{
		{"unset", send, "", "", nil},
		{"from client", send, "waba", "", "waba"},
		{"message wins", send, "waba", "other", "other"},
		{"marketing ignores the client's", (*Client).SendMarketingMessage, "waba", "", nil},
	} {
		tr := &captureTransport{}
		c := NewClient("token")
		c.HTTPClient = &http.Client{Transport: tr}
		c.MessagingAccountID = tc.client
		msg := &MessageObject{Type: "text", To: "5511", Text: &TextObject{Body: "x"}, MessagingAccountID: tc.msg}
		if _, err := tc.send(c, context.Background(), "1", msg); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		var got map[string]any
		if err := json.Unmarshal(tr.body, &got); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got["messaging_account_id"] != tc.want {
			t.Errorf("%s: messaging_account_id = %v, want %v", tc.name, got["messaging_account_id"], tc.want)
		}
		if msg.MessagingAccountID != tc.msg {
			t.Errorf("%s: caller's message changed to %q", tc.name, msg.MessagingAccountID)
		}
	}
}
