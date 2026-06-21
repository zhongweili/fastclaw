package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fastclaw-ai/fastclaw/internal/toolproviders"
)

// RegisterImageGenChain registers the image_gen tool against a provider
// chain. Only registered when at least one provider in the chain has
// credentials configured — so an agent without image-gen keys doesn't see
// a tool it can't use.
func RegisterImageGenChain(r *Registry, chain *toolproviders.Chain) {
	if chain == nil {
		return
	}
	// "none" is a sentinel meaning the admin explicitly opted out of
	// fastclaw's image_gen. Detected anywhere in the chain → don't
	// register the tool at all so the model falls back to its own
	// native image-generation capability (or does without).
	for _, ref := range chain.Order {
		name := ref
		if i := strings.IndexByte(ref, '/'); i >= 0 {
			name = ref[:i]
		}
		if name == "none" {
			return
		}
	}
	if !chain.Available() {
		return
	}
	r.Register("image_gen", "ALWAYS use this tool when the user asks you to generate, draw, paint, create, or render an image. DO NOT use exec or write Python code for image generation. This tool uses a dedicated API (GPT, Gemini, DALL-E, FLUX, etc.) to produce high-quality images quickly from a text description.", map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"prompt": map[string]interface{}{
				"type":        "string",
				"description": "Description of the image to generate",
			},
			"size": map[string]interface{}{
				"type":        "string",
				"description": "Image size (e.g. 1024x1024). Provider-specific.",
			},
			"n": map[string]interface{}{
				"type":        "integer",
				"description": "How many variations (default 1, max 4)",
			},
		},
		"required": []string{"prompt"},
	}, func(ctx context.Context, rawArgs json.RawMessage) (string, error) {
		var args map[string]any
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return "", fmt.Errorf("parse args: %w", err)
		}
		resp, err := chain.Execute(ctx, args)
		if err != nil {
			return "", err
		}
		return resp.Text, nil
	})
}
