package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/photon-hq/tuichat/internal/protocol"
	"github.com/photon-hq/tuichat/internal/store"
)

func TestWrapMessage(t *testing.T) {
	entry := store.LogEntry{Role: store.RoleUser, Content: protocol.Content{Type: "text", Text: strings.Repeat("word ", 20) + "end"}}
	log := renderEntry(Theme{}, entry, nil, 40)
	if !strings.Contains(log, "\n") || !strings.Contains(log, "end") || lipgloss.Width(log) > 40 {
		t.Fatalf("unexpected wrapping: %q", log)
	}
}
