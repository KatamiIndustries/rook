package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGoals(t *testing.T) {
	prefs = map[string]string{"model": "example", "effort": "high", "mode": "read-only"}
	goal := "--test ; & $env:PATH | print \"x\"\nα"
	for _, action := range []string{"run", "chat"} {
		a, e := arguments(action, goal)
		if e != nil || a[len(a)-1] != goal || a[len(a)-2] != "--" || !slices.Contains(a, "read-only") || !slices.Contains(a, "example") {
			t.Fatal(a, e)
		}
		if action == "run" && !slices.Contains(a, "never") {
			t.Fatal(a)
		}
	}
	if _, e := arguments("learn", goal); e == nil {
		t.Fatal("read only")
	}
}
func TestSkill(t *testing.T) {
	prefs = map[string]string{}
	a, e := arguments("learn", "testing")
	if e != nil || !strings.Contains(a[len(a)-1], ".agents/skills") {
		t.Fatal(a, e)
	}
	prefs["skills"] = "off"
	if _, e := arguments("learn", "topic"); e == nil {
		t.Fatal("disabled")
	}
}
func TestPrefs(t *testing.T) {
	prefs = map[string]string{}
	base = t.TempDir()
	configFile = filepath.Join(base, "settings.json")
	if set("mode", "danger-full-access") == nil || set("mode", "") == nil || set("effort", "max") != nil {
		t.Fatal("invalid config")
	}
	if e := save(); e != nil {
		t.Fatal(e)
	}
	if e := dispatch([]string{"--read-only", "config", "search", "disabled"}); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(configFile)
	if e != nil || strings.Contains(string(b), "read-only") || !strings.Contains(string(b), "disabled") {
		t.Fatal(e, string(b))
	}
}
func TestLocator(t *testing.T) {
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "bundle", "bin")
	os.MkdirAll(dir, 0700)
	p := filepath.Join(dir, "codex.exe")
	os.WriteFile(p, nil, 0600)
	if findExe(tmp) != p {
		t.Fatal(tmp)
	}
}
