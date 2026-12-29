package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMemoryPreserved(t *testing.T) {
	root := t.TempDir()
	if e := prepareMemory(root, false); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(root, ".rook")); !os.IsNotExist(e) {
		t.Fatal("read-only wrote files")
	}
	if e := prepareMemory(root, true); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(root, ".rook", "memory", "STATE.md")
	if e := os.WriteFile(p, []byte("verified user state"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := prepareMemory(root, true); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "verified user state" {
		t.Fatal("existing memory overwritten")
	}
}
func TestPromptEverySession(t *testing.T) {
	prefs = map[string]string{}
	for _, a := range []string{"chat", "run", "resume", "review", "learn"} {
		args, e := arguments(a, "goal")
		if e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(strings.Join(args, " "), "You are Rook") || !strings.Contains(strings.Join(args, " "), ".rook/memory") {
			t.Fatal(a)
		}
	}
	prefs["mode"] = "read-only"
	a, _ := arguments("chat", "")
	if !strings.Contains(strings.Join(a, " "), "Do not create or update memory") {
		t.Fatal(a)
	}
}
