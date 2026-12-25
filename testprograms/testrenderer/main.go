package main

import (
	"fmt"
	"os"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard-tui/pkg/renderingv2"
)

func main() {
	verb := "%q\n"
	if os.Getenv("DEBUG") == "" {
		verb = "%s\n"
	}
	// rendering ON (mdrender non-nil, as constructed by NewRenderer)
	r := renderingv2.NewRenderer(true, 80)
	rm := renderingv2.Convert(mllm.ChatMessage{Role: "assistant", From: "Orchard", Content: "# Heading\n\n**bold** content\n\n- item\n"})
	fmt.Println("=== ON ===")
	fmt.Printf(verb, r.Render(rm))
	r.ToggleMarkdown() // OFF (nil)
	fmt.Println("=== OFF ===")
	fmt.Printf(verb, r.Render(rm))
}

