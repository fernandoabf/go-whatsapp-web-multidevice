package whatsapp

import (
	"context"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func viewOnceEvent() *events.UndecryptableMessage {
	return &events.UndecryptableMessage{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:   types.NewJID("628123456789", types.DefaultUserServer),
				Sender: types.NewJID("628123456789", types.DefaultUserServer),
			},
			ID:        "3EB0C127D7BACC83D6B9",
			Timestamp: time.Date(2023, 10, 15, 11, 41, 0, 0, time.UTC),
			PushName:  "John Doe",
		},
		IsUnavailable:   true,
		UnavailableType: events.UnavailableTypeViewOnce,
	}
}

func TestBuildViewOncePlaceholderEvent(t *testing.T) {
	envelope := buildViewOncePlaceholderEvent(context.Background(), nil, viewOnceEvent())
	if envelope["event"] != EventTypeMessage {
		t.Fatalf("event = %v, want %q", envelope["event"], EventTypeMessage)
	}
	payload, ok := envelope["payload"].(map[string]any)
	if !ok {
		t.Fatalf("payload is %T", envelope["payload"])
	}
	want := map[string]any{
		"id":          "3EB0C127D7BACC83D6B9",
		"timestamp":   "2023-10-15T11:41:00Z",
		"is_from_me":  false,
		"view_once":   true,
		"unavailable": true,
		"chat_id":     "628123456789@s.whatsapp.net",
		"from":        "628123456789@s.whatsapp.net",
		"from_name":   "John Doe",
	}
	for key, expected := range want {
		if payload[key] != expected {
			t.Errorf("payload[%q] = %v, want %v", key, payload[key], expected)
		}
	}
	if _, hasBody := payload["body"]; hasBody {
		t.Errorf("payload must not carry a body")
	}
}

func TestIsViewOncePlaceholder(t *testing.T) {
	if !isViewOncePlaceholder(viewOnceEvent()) {
		t.Fatal("view-once placeholder not recognised")
	}
	other := viewOnceEvent()
	other.UnavailableType = events.UnavailableTypeUnknown
	if isViewOncePlaceholder(other) {
		t.Error("other unavailable kinds must stay log-only")
	}
	failed := viewOnceEvent()
	failed.IsUnavailable = false
	if isViewOncePlaceholder(failed) {
		t.Error("decrypt failures must stay log-only")
	}
	status := viewOnceEvent()
	status.Info.Chat = types.NewJID("status", types.BroadcastServer)
	if isViewOncePlaceholder(status) {
		t.Error("broadcast must not be forwarded")
	}
}
