package main

import (
	"encoding/json"

	"github.com/gavmor/axe-protocol"
	"github.com/gavmor/wasm-microkernel/abi"
	"github.com/jrswab/axe/axe-plugin-thinking/internal/thinking"
)

// main is required for compilation but not executed in Reactor mode.
func main() {}

//go:wasmexport Metadata
func Metadata() uint64 {
	data, _ := json.Marshal(protocol.ToolDefinition{
		Name:        "hide_thinking",
		Description: "Filters thinking/reasoning tokens from LLM output",
	})
	return abi.ReturnBytes(data)
}

//go:wasmexport Execute
func Execute(offset, length uint32) uint64 {
	return abi.Delegate(offset, length, func(reqBytes []byte) []byte {
		var event protocol.EventDTO
		if err := json.Unmarshal(reqBytes, &event); err != nil {
			res, _ := json.Marshal(protocol.ToolResult{Content: err.Error(), IsError: true})
			return res
		}
		result := thinking.HandleEvent(event)
		res, _ := json.Marshal(result)
		return res
	})
}

//go:wasmexport allocate
func allocate(size uint32) uint32 { return abi.GuestAllocate(size) }
