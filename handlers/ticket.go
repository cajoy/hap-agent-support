package handlers

import (
	"fmt"
	"strings"

	"github.com/cajoy/hap-sdk-go/agent"
)

// SupportHandler processes support questions using knowledge base + LLM.
type SupportHandler struct {
	SystemPrompt string
}

func (h *SupportHandler) Name() string { return "support" }

func (h *SupportHandler) Handle(ctx *agent.Context, msg agent.Message) error {
	// Search knowledge base
	var knowledgeCtx strings.Builder
	if kb := ctx.Knowledge(); kb != nil {
		docs, err := kb.Query(ctx, msg.Text, 3)
		if err != nil {
			return fmt.Errorf("knowledge search: %w", err)
		}
		if len(docs) > 0 {
			knowledgeCtx.WriteString("## Relevant Documentation\n\n")
			for _, doc := range docs {
				knowledgeCtx.WriteString(fmt.Sprintf("### %s\n%s\n\n", doc.Title, doc.Content))
			}
		}
	}

	systemMsg := h.SystemPrompt
	if knowledgeCtx.Len() > 0 {
		systemMsg += "\n\n" + knowledgeCtx.String()
	}

	// Call LLM
	llmClient := ctx.LLM()
	if llmClient == nil {
		return fmt.Errorf("LLM client not configured")
	}

	response, err := llmClient.SimpleComplete(ctx, systemMsg, msg.Text)
	if err != nil {
		return fmt.Errorf("LLM completion: %w", err)
	}

	return ctx.Reply(response)
}
