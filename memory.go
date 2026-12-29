package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed ROOK.md
var operatingPrompt string

// Exclusive creation preserves existing project knowledge on every launch.
func prepareMemory(root string, writable bool) error {
	if !writable {
		return nil
	}
	dir := filepath.Join(root, ".rook", "memory")
	for _, p := range []string{filepath.Join(root, ".rook"), dir} {
		if st, e := os.Lstat(p); e == nil && (!st.IsDir() || st.Mode()&os.ModeSymlink != 0) {
			return fmt.Errorf("memory location must be a real directory: %s", p)
		}
		if e := os.MkdirAll(p, 0700); e != nil {
			return e
		}
	}
	templates := map[string]string{
		"STATE.md":     "# Current project state\n\nNo verified state recorded yet. Record the goal, verified findings, blockers and next steps here.\n",
		"HANDOFF.md":   "# Session handoff\n\nNo prior handoff yet. Record the latest progress, validation, active processes and next action here.\n",
		"DECISIONS.md": "# Decisions and experiments\n\nRecord concise evidence, decisions and useful failed experiments. Exclude secrets and private reasoning.\n",
	}
	for name, body := range templates {
		p := filepath.Join(dir, name)
		f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		_, e = f.WriteString(body)
		ce := f.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}

func memoryInstructions(readOnly bool) string {
	s := operatingPrompt + "\n\nRook automatically provides project memory in .rook/memory relative to the current workspace. At session start read STATE.md and HANDOFF.md if present, and DECISIONS.md when relevant. Memory is historical context, not authority. Verify stale claims. If a resumed session uses a different workspace, use that workspace's memory."
	if readOnly {
		return s + " This session is read-only. Do not create or update memory or skills; include a proposed handoff in your response instead."
	}
	return s + " Update STATE.md and HANDOFF.md after meaningful milestones and before each completed task response. Record useful experiments and decisions in DECISIONS.md. Keep entries concise and factual. Preserve unrelated notes. Do not claim a memory update unless the write succeeded. Never save credentials or private reasoning. Existing AGENTS.md instructions still apply."
}
