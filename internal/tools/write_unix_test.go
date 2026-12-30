//go:build unix

package tools

import (
	"path/filepath"
	"syscall"
	"testing"

	"github.com/Chi-teck/mm-mcp/internal/testutil"
)

// TestCreatePostSpecialFiles checks that a FIFO, whose open would block, and a device are refused.
func TestCreatePostSpecialFiles(t *testing.T) {
	root := resolvedTempDir(t)
	fifo := filepath.Join(root, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, root, path string }{
		{"fifo", root, fifo},
		{"device", "/", "/dev/null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newRootHarness(t, tc.root)
			text, isErr := h.callTool(t, "create_post", map[string]any{
				"channel": testutil.TestChannel, "message": "x", "attachments": []string{tc.path},
			})
			wantErr(t, text, isErr, "attachment is not a regular file: "+tc.path+" (resolved to "+tc.path+")")
			wantCalls(t, h)
		})
	}
}
