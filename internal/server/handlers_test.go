package server

import (
	"testing"
	"time"

	"github.com/photon-hq/tuichat/internal/protocol"
	"github.com/photon-hq/tuichat/internal/store"
)

func TestDisplayMessage(t *testing.T) {
	s := Server{Store: store.New(nil)}
	chatID := s.Store.NewChat()
	user := `{"spaceId":"chat-1","id":"m1","role":"user","timestamp":"2026-01-01T10:00:00Z","content":{"type":"text","text":"hello"}}`
	agent := `{"spaceId":"chat-1","id":"m2","role":"agent","timestamp":"2026-01-01T10:01:00Z","replyTo":"m1","content":{"type":"text","text":"hi"}}`
	for _, raw := range []string{user, agent, user} {
		if _, err := s.HandleRequest("displayMessage", []byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	chat, _ := s.Store.ActiveChat()
	if len(chat.Entries) != 2 {
		t.Fatalf("expected two entries, got %v", chat.Entries)
	}
	first, second := chat.Entries[0], chat.Entries[1]
	if first.Role != store.RoleUser || first.ID != "m1" || first.Content.Text != "hello" || first.Timestamp.UTC().Format(time.RFC3339) != "2026-01-01T10:00:00Z" || second.Role != store.RoleAgent || second.ReplyTo != first.ID {
		t.Fatal(chat.Entries)
	}
	s.Store.PushUserInput(chatID, "new", protocol.Content{Type: "text", Text: "next"})
	if event, _ := s.Store.NextUserEvent(); event.OwnID != "new" {
		t.Fatalf("replayed input was queued: %v", event)
	}
}
