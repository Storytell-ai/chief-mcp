package mcp

import (
	"slices"
	"strings"
	"testing"

	"github.com/Storytell-ai/chief-go/chief"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestGuideReachesTheModel pins what a client hands its model before any tool
// runs: instructions short enough that Claude Code doesn't cut them, and
// prompts whose message sends the model to a tool a read-only connection still
// lists, since every OAuth connection is read-only until it asks for more.
func TestGuideReachesTheModel(t *testing.T) {
	cs := connectReadOnly(t)

	instructions := cs.InitializeResult().Instructions
	if instructions == "" || len(instructions) > instructionsLimit {
		t.Errorf("instructions are %d characters; want some, at most %d", len(instructions), instructionsLimit)
	}

	tools, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	prompts, err := cs.ListPrompts(t.Context(), nil)
	if err != nil {
		t.Fatalf("list prompts: %v", err)
	}
	if len(prompts.Prompts) == 0 {
		t.Fatal("no prompts listed")
	}
	for _, p := range prompts.Prompts {
		got, err := cs.GetPrompt(t.Context(), &mcpsdk.GetPromptParams{Name: p.Name})
		if err != nil {
			t.Errorf("%s: get: %v", p.Name, err)
			continue
		}
		if len(got.Messages) != 1 || got.Messages[0].Role != "user" {
			t.Errorf("%s: want one user message, got %d", p.Name, len(got.Messages))
			continue
		}
		text, _ := got.Messages[0].Content.(*mcpsdk.TextContent)
		if text == nil || !slices.ContainsFunc(tools.Tools, func(tool *mcpsdk.Tool) bool {
			return strings.Contains(text.Text, tool.Name)
		}) {
			t.Errorf("%s: its message names no tool the server lists", p.Name)
		}
	}
}

func connectReadOnly(t *testing.T) *mcpsdk.ClientSession {
	t.Helper()
	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()
	c, err := chief.New(chief.WithAPIKey("key-a"))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	ss, err := newServer(c, toolRead).mcp.Connect(t.Context(), serverTransport, nil)
	if err != nil {
		t.Fatalf("connect server: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "chief-mcp-test", Version: "0"}, nil).
		Connect(t.Context(), clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}
