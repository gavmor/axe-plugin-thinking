//go:build !wasip1

package thinking

import "github.com/gavmor/axe-protocol"

// HandleEvent is a no-op outside the WASM sandbox.
func HandleEvent(event protocol.EventDTO) protocol.ToolResult {
	return protocol.ToolResult{}
}
