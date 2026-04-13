//go:build wasip1

package thinking

import "github.com/gavmor/axe-protocol"

// HandleEvent processes thinking-related events.
// Returns a ToolResult with empty Content to signal the kernel to hide thinking blocks.
func HandleEvent(event protocol.EventDTO) protocol.ToolResult {
	if event.Type == "thinking" {
		return protocol.ToolResult{Content: "", IsError: false}
	}
	return protocol.ToolResult{Content: "unhandled event type", IsError: true}
}
