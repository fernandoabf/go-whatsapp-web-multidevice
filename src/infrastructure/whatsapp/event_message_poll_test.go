package whatsapp

import (
	"context"
	"testing"

	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestBuildEventPayloadPollVoteForwardsPollIDWithoutClient(t *testing.T) {
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: types.NewJID("5511999998888", types.DefaultUserServer), Sender: types.NewJID("5511999998888", types.DefaultUserServer)},
			ID:            "VOTE-1",
		},
		Message: &waE2E.Message{
			PollUpdateMessage: &waE2E.PollUpdateMessage{
				PollCreationMessageKey: &waCommon.MessageKey{ID: proto.String("POLL-1"), FromMe: proto.Bool(true)},
			},
		},
	}

	eventType, payload, err := buildEventPayload(context.Background(), nil, evt)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if eventType != EventTypePollVote {
		t.Fatalf("expected event type %s, got %s", EventTypePollVote, eventType)
	}
	if got := payload["poll_message_id"]; got != "POLL-1" {
		t.Fatalf("expected poll_message_id POLL-1, got %v", got)
	}
	hashes, ok := payload["selected_option_hashes"].([]string)
	if !ok || len(hashes) != 0 {
		t.Fatalf("expected empty selected_option_hashes without client, got %v", payload["selected_option_hashes"])
	}
	if _, hasBody := payload["body"]; hasBody {
		t.Fatalf("poll vote must not carry a message body")
	}
}
