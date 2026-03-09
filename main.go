package main

import (
	"context"
	"fmt"
	"os"

	"github.com/cajoy/hap-agent-support/handlers"
	"github.com/cajoy/hap-sdk-go/agent"
	"github.com/cajoy/hap-sdk-go/config"
	"github.com/cajoy/hap-sdk-go/llm"
	"github.com/cajoy/hap-sdk-go/memory"
)

func main() {
	cfg := config.MustLoad("agent.config.yaml")

	// Load system prompt
	promptData, err := os.ReadFile("prompts/system.md")
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FATAL] failed to load system prompt: %s\n", err)
		os.Exit(1)
	}

	// Initialize knowledge store and index
	kb := memory.NewLocalKnowledgeStore("knowledge")
	if err := kb.Index(context.Background(), nil); err != nil {
		fmt.Fprintf(os.Stderr, "[FATAL] failed to index knowledge base: %s\n", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "[INFO] Knowledge base indexed")

	// Initialize LLM client from config
	llmClient := llm.FromConfig(&cfg.LLM)

	// Create support handler
	handler := &handlers.SupportHandler{
		SystemPrompt: string(promptData),
	}

	// Build and run agent — SDK handles lifecycle, heartbeat, signals, stdin dispatch
	a := agent.New(
		agent.WithManifest("hap.yaml"),
		agent.WithConfig(cfg),
		agent.WithKnowledge(kb),
		agent.WithLLM(llmClient),
		agent.WithHandlers(handler),
	)

	a.Run()
}
