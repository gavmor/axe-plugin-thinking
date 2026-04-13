package main_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gavmor/axe-protocol"
	"github.com/gavmor/wasm-microkernel/abi"
	"github.com/gavmor/wasm-microkernel/plugintest"
)

// buildPlugin compiles the plugin to a temporary .wasm file and returns its bytes.
func buildPlugin(t *testing.T) []byte {
	t.Helper()

	wasmPath := filepath.Join(t.TempDir(), "thinking.wasm")

	cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", wasmPath, ".")
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build plugin: %v\n%s", err, out)
	}

	data, err := os.ReadFile(wasmPath)
	if err != nil {
		t.Fatalf("failed to read built wasm: %v", err)
	}
	return data
}

func TestPlugin_ABIConformance(t *testing.T) {
	wasmBytes := buildPlugin(t)

	h := plugintest.New(t)
	defer h.Close()

	requiredExports := []string{"Metadata", "Execute", "allocate"}
	if err := abi.ValidateABI(wasmBytes, requiredExports, h.MockedFuncs()); err != nil {
		t.Fatalf("ABI validation failed: %v", err)
	}
}

func TestPlugin_Metadata(t *testing.T) {
	wasmBytes := buildPlugin(t)
	ctx := context.Background()

	h := plugintest.New(t)
	defer h.Close()

	if err := h.Load(ctx, wasmBytes); err != nil {
		t.Fatalf("failed to load plugin: %v", err)
	}

	data, err := h.CallExport(ctx, "Metadata")
	if err != nil {
		t.Fatalf("Call Metadata failed: %v", err)
	}

	var def protocol.ToolDefinition
	if err := json.Unmarshal(data, &def); err != nil {
		t.Fatalf("failed to unmarshal metadata: %v", err)
	}

	if def.Name != "hide_thinking" {
		t.Errorf("expected tool name 'hide_thinking', got %q", def.Name)
	}
	if def.Description == "" {
		t.Error("expected non-empty description")
	}
}

func TestPlugin_Execute_HidesThinking(t *testing.T) {
	wasmBytes := buildPlugin(t)
	ctx := context.Background()

	h := plugintest.New(t)
	defer h.Close()

	if err := h.Load(ctx, wasmBytes); err != nil {
		t.Fatalf("failed to load plugin: %v", err)
	}

	payload, _ := json.Marshal(protocol.EventDTO{Type: "thinking"})

	ptr, err := h.Allocate(ctx, uint32(len(payload)))
	if err != nil {
		t.Fatalf("failed to allocate memory: %v", err)
	}

	if !abi.WriteGuestBuffer(ctx, h.Module, ptr, payload) {
		t.Fatal("failed to write payload to guest memory")
	}

	resData, err := h.CallExport(ctx, "Execute", uint64(ptr), uint64(len(payload)))
	if err != nil {
		t.Fatalf("Execute call failed: %v", err)
	}

	var result protocol.ToolResult
	if err := json.Unmarshal(resData, &result); err != nil {
		t.Fatalf("failed to unmarshal result: %v", err)
	}

	if result.IsError {
		t.Fatalf("plugin returned error: %s", result.Content)
	}

	if result.Content != "" {
		t.Errorf("expected empty content (hidden), got %q", result.Content)
	}
}
