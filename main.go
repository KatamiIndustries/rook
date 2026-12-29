package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const help = `Rook 1.1.0  /  Windows coding agent
  rook setup                   Find Codex or install a verified local copy
  rook login [device]          Sign in through Codex
  rook status                  Check account, workspace and settings
  rook models                  Show available models and reasoning levels
  rook model                   Pick a model by number
  rook config                  Show saved defaults
  rook config KEY VALUE        Save a preference, or use "default" to reset
  rook                         Start a coding session in this folder
  rook chat "goal"             Begin with a goal
  rook run "goal"              One task, then exit, no approval prompts
  rook resume                  Pick a previous Codex session
  rook learn "capability"      Ask the agent to build a project skill
  rook skills                  List local project skills
  rook review                  Review the current working tree with Codex

  Options before command  --dir FOLDER   --model ID   --effort LEVEL   --read-only
  Preferences             model, effort, mode, search, skills, windows, codex
  In a session            /model  /status  /skills  /quit`

var base, configFile string
var prefs map[string]string
var input = bufio.NewReader(os.Stdin)
var allowed = map[string]string{
	"model": "model ID", "effort": "none minimal low medium high xhigh max ultra persistent", "mode": "workspace-write read-only",
	"search": "disabled cached live", "skills": "auto ask off", "windows": "auto unelevated elevated", "codex": "absolute path to codex.exe",
}

func fail(s string) error { return errors.New(s) }
func get(k, f string) string {
	if v := prefs[k]; v != "" {
		return v
	}
	return f
}
func show() {
	fmt.Println("ROOK   /   " + cwd())
	for _, k := range []string{"model", "effort", "mode", "search", "skills", "windows", "codex"} {
		fmt.Printf("  %-9s %-18s  %s\n", k, get(k, map[string]string{"model": "Codex default", "effort": "Codex default", "mode": "workspace-write", "search": "Codex default", "skills": "auto", "windows": "auto", "codex": "auto"}[k]), allowed[k])
	}
	fmt.Println("Settings:", configFile)
}
func cwd() string { d, _ := os.Getwd(); return d }
func set(k, v string) error {
	opts, ok := allowed[k]
	if !ok {
		return fail("Unknown preference. See rook config.")
	}
	if v == "default" {
		delete(prefs, k)
		return nil
	}
	if strings.TrimSpace(v) == "" || strings.ContainsAny(v, "\n\r\x00") {
		return fail("Empty or invalid value")
	}
	switch k {
	case "codex":
		if !filepath.IsAbs(v) || !file(v) || (runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(v), ".exe")) {
			return fail("Choose an existing executable by absolute path.")
		}
	case "model":
		if strings.HasPrefix(v, "-") || strings.ContainsAny(v, " \t") {
			return fail("Expected a model ID")
		}
	default:
		if !strings.Contains(" "+opts+" ", " "+v+" ") || strings.Contains(v, " ") {
			return fail("Choose one of: " + opts)
		}
	}
	prefs[k] = v
	return nil
}
func save() error {
	if e := os.MkdirAll(base, 0700); e != nil {
		return e
	}
	data, e := json.MarshalIndent(prefs, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(base, "preferences-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), configFile)
}
func file(p string) bool { s, e := os.Stat(p); return e == nil && s.Mode().IsRegular() }
func findExe(dir string) string {
	var found string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
		if e == nil && !d.IsDir() && strings.EqualFold(d.Name(), "codex.exe") {
			found = p
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
func locate() string {
	if p := prefs["codex"]; p != "" {
		if file(p) {
			return p
		}
		return ""
	}
	name := "codex"
	if runtime.GOOS == "windows" {
		name = "codex.exe"
	}
	if p, e := exec.LookPath(name); e == nil && filepath.IsAbs(p) {
		return p
	}
	if runtime.GOOS == "windows" {
		if p, e := exec.LookPath("codex.cmd"); e == nil && filepath.IsAbs(p) {
			if exe := findExe(filepath.Join(filepath.Dir(p), "node_modules", "@openai", "codex")); exe != "" {
				return exe
			}
		}
	}
	return findExe(filepath.Join(base, "runtime"))
}
func run(exe string, args ...string) error {
	c := exec.Command(exe, args...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
func setup() error {
	if p := locate(); p != "" {
		fmt.Println("Found", p)
		return run(p, "--version")
	}
	if prefs["codex"] != "" {
		return fail("Configured executable is missing. Run rook config codex default.")
	}
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		return fail("Automatic setup requires Windows x64.")
	}
	if e := os.MkdirAll(base, 0700); e != nil {
		return e
	}
	tmp, e := os.MkdirTemp(base, "staging-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	const url = "https://github.com/openai/codex/releases/download/rust-v0.180.0/codex-package-x86_64-pc-windows-msvc.tar.gz"
	const digest = "d2a45511115ca306fe7827d55e202af3ac25a200962a6ac4cdbb35a621dcfa8b"
	sys := filepath.Join(os.Getenv("SystemRoot"), "System32")
	archive := filepath.Join(tmp, "codex.tar.gz")
	fmt.Println("Downloading official Codex 0.180.0 for your user (~200 MB)...")
	if e = run(filepath.Join(sys, "curl.exe"), "--fail", "--location", "--retry", "2", "--proto", "=https", "--proto-redir", "=https", "--output", archive, url); e != nil {
		return e
	}
	f, e := os.Open(archive)
	if e != nil {
		return e
	}
	h := sha256.New()
	_, e = io.Copy(h, f)
	f.Close()
	if e != nil {
		return e
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != digest {
		return fail("SHA-256 mismatch. Download discarded.")
	}
	dir := filepath.Join(tmp, "unpacked")
	if e = os.Mkdir(dir, 0700); e != nil {
		return e
	}
	if e = run(filepath.Join(sys, "tar.exe"), "-xzf", archive, "-C", dir); e != nil {
		return e
	}
	exe := findExe(dir)
	if exe == "" {
		return fail("No codex.exe in package.")
	}
	if e = run(exe, "--version"); e != nil {
		return e
	}
	return os.Rename(dir, filepath.Join(base, "runtime"))
}

type model struct {
	ID, Model, DisplayName    string
	IsDefault                 bool
	SupportedReasoningEfforts []struct{ ReasoningEffort string }
}

func (m model) name() string {
	if m.Model != "" {
		return m.Model
	}
	return m.ID
}
func models(exe string) ([]model, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "app-server")
	w, e := cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	r, e := cmd.StdoutPipe()
	if e != nil {
		return nil, e
	}
	cmd.Stderr = os.Stderr
	if e = cmd.Start(); e != nil {
		return nil, e
	}
	defer func() { w.Close(); cmd.Process.Kill(); cmd.Wait() }()
	enc := json.NewEncoder(w)
	dec := json.NewDecoder(r)
	rpc := func(id int, method string, params any, out any) error {
		call := map[string]any{"method": method, "params": params}
		if id > 0 {
			call["id"] = id
		}
		if err := enc.Encode(call); err != nil {
			return err
		}
		if id == 0 {
			return nil
		}
		for {
			var msg struct {
				ID     any
				Result json.RawMessage
				Error  *struct{ Message string }
			}
			if err := dec.Decode(&msg); err != nil {
				return fmt.Errorf("Codex model lookup: %w. Try /model inside rook chat", err)
			}
			if msg.ID != float64(id) {
				continue
			}
			if msg.Error != nil {
				return fail(msg.Error.Message)
			}
			if out == nil {
				return nil
			}
			return json.Unmarshal(msg.Result, out)
		}
	}
	if e = rpc(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "rook", "title": "Rook", "version": "1.0.0"}}, nil); e != nil {
		return nil, e
	}
	if e = rpc(0, "initialized", map[string]any{}, nil); e != nil {
		return nil, e
	}
	var res []model
	cursor := ""
	for i := 2; i < 22; i++ {
		q := map[string]any{"limit": 100, "includeHidden": false}
		if cursor != "" {
			q["cursor"] = cursor
		}
		var page struct {
			Data       []model
			NextCursor string
		}
		if e = rpc(i, "model/list", q, &page); e != nil {
			return nil, e
		}
		res = append(res, page.Data...)
		cursor = page.NextCursor
		if cursor == "" {
			break
		}
	}
	if len(res) == 0 {
		return nil, fail("No visible models. Check rook status or use /model.")
	}
	return res, nil
}
func pick(exe string, choose bool) error {
	ms, e := models(exe)
	if e != nil {
		return e
	}
	for i, m := range ms {
		mark := " "
		if m.name() == prefs["model"] || prefs["model"] == "" && m.IsDefault {
			mark = "*"
		}
		var levels []string
		for _, l := range m.SupportedReasoningEfforts {
			levels = append(levels, l.ReasoningEffort)
		}
		fmt.Printf("%s %2d  %-28s %s\n", mark, i+1, m.name(), strings.Join(levels, " / "))
	}
	if !choose {
		return nil
	}
	fmt.Print("Pick a number, 0 for Codex default or Enter to cancel > ")
	s, _ := input.ReadString('\n')
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	n, e := strconv.Atoi(s)
	if e != nil || n < 0 || n > len(ms) {
		return fail("Invalid selection.")
	}
	id := "default"
	if n > 0 {
		id = ms[n-1].name()
	}
	if e = set("model", id); e != nil {
		return e
	}
	delete(prefs, "effort")
	fmt.Println("Model:", id, "  Effort: model default")
	return save()
}

func arguments(action, task string) ([]string, error) {
	args := []string{"--sandbox", get("mode", "workspace-write")}
	cfg := func(key, v string) { args = append(args, "-c", key+"="+strconv.Quote(v)) }
	if id := prefs["model"]; id != "" {
		args = append(args, "--model", id)
	}
	if level := prefs["effort"]; level != "" {
		cfg("model_reasoning_effort", level)
	}
	if search := prefs["search"]; search != "" {
		cfg("web_search", search)
	}
	if win := get("windows", "auto"); win != "auto" && runtime.GOOS == "windows" {
		cfg("windows.sandbox", win)
	}
	policy := get("skills", "auto")
	if prefs["mode"] == "read-only" || action == "review" {
		policy = "off"
	}
	if action == "learn" && (policy == "off" || prefs["mode"] == "read-only") {
		return nil, fail("Skill creation requires writable mode and skills auto or ask.")
	}
	{
		msg := memoryInstructions(prefs["mode"] == "read-only" || action == "review")
		switch policy {
		case "auto":
			msg += " When an approach has proved useful and is likely to recur, you may create or improve a focused, portable project skill in .agents/skills/<your-chosen-name>/SKILL.md with name and description front matter. Avoid duplicates. Report skill changes."
		case "ask":
			msg += " Ask before saving or changing project skills unless explicitly requested."
		case "off":
			msg += " Do not create or edit skills."
		}
		cfg("developer_instructions", msg)
	}
	if action == "run" {
		if task == "" {
			return nil, fail("Usage: rook run \"goal\"")
		}
		args = append(args, "--ask-for-approval", "never", "exec", "--skip-git-repo-check", "--", task)
		return args, nil
	}
	args = append(args, "--ask-for-approval", "on-request")
	switch action {
	case "review":
		args = append(args, "review", "--uncommitted")
	case "resume":
		args = append(args, "resume")
	case "chat", "learn":
		if action == "learn" {
			if task == "" {
				return nil, fail("Usage: rook learn \"capability\"")
			}
			task = "Create or improve a reusable project skill for the following goal. Choose its name and implementation. Use the Codex skill format in .agents/skills and validate it. Goal: " + task
		}
		if task != "" {
			args = append(args, "--", task)
		}
	default:
		return nil, fail("Unknown action. See rook help.")
	}
	return args, nil
}
func skills() error {
	matches, e := filepath.Glob(filepath.Join(".agents", "skills", "*", "SKILL.md"))
	if e != nil {
		return e
	}
	if len(matches) == 0 {
		fmt.Println("No skills in this folder. Try rook learn \"capability\".")
	}
	for _, f := range matches {
		fmt.Println(f)
	}
	return nil
}
func dispatch(args []string) error {
	dir := ""
	original := map[string]string{}
	for k, v := range prefs {
		original[k] = v
	}
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		opt := args[0]
		args = args[1:]
		switch opt {
		case "-h", "--help":
			fmt.Println(help)
			return nil
		case "--version":
			fmt.Println("Rook 1.1.0")
			return nil
		case "--read-only":
			prefs["mode"] = "read-only"
		case "--dir", "--model", "--effort":
			if len(args) == 0 {
				return fail("Missing value after " + opt)
			}
			if opt == "--dir" {
				dir = args[0]
			} else {
				if opt == "--model" {
					delete(prefs, "effort")
				}
				if e := set(opt[2:], args[0]); e != nil {
					return e
				}
			}
			args = args[1:]
		default:
			return fail("Unknown option " + opt + ". See rook help.")
		}
	}
	if dir != "" {
		if e := os.Chdir(dir); e != nil {
			return e
		}
	}
	action := "chat"
	if len(args) > 0 {
		action = args[0]
		args = args[1:]
	}
	if action == "config" || action == "model" {
		prefs = original
	}
	switch action {
	case "help":
		fmt.Println(help)
		return nil
	case "setup":
		return setup()
	case "config":
		if len(args) == 0 {
			show()
			return nil
		}
		if len(args) != 2 {
			return fail("Usage: rook config KEY VALUE")
		}
		if args[0] == "model" {
			delete(prefs, "effort")
		}
		if e := set(args[0], args[1]); e != nil {
			return e
		}
		if e := save(); e != nil {
			return e
		}
		show()
		return nil
	case "skills":
		return skills()
	}
	exe := locate()
	if exe == "" {
		return fail("Codex unavailable. Run rook setup or rook config codex <absolute-exe-path>.")
	}
	switch action {
	case "login":
		if len(args) == 0 {
			return run(exe, "login")
		}
		if len(args) == 1 && args[0] == "device" {
			return run(exe, "login", "--device-auth")
		}
		return fail("Usage: rook login [device]")
	case "status":
		show()
		fmt.Println("Runtime:", exe)
		if e := run(exe, "--version"); e != nil {
			return e
		}
		return run(exe, "login", "status")
	case "models", "model":
		return pick(exe, action == "model")
	}
	if (action == "review" || action == "resume") && len(args) > 0 {
		return fail("Unexpected extra argument.")
	}
	a, e := arguments(action, strings.Join(args, " "))
	if e != nil {
		return e
	}
	if e = prepareMemory(cwd(), prefs["mode"] != "read-only" && action != "review"); e != nil {
		return e
	}
	fmt.Fprintf(os.Stderr, "Rook  /  %s  /  %s  /  %s\n", cwd(), get("model", "Codex default"), get("mode", "workspace-write"))
	return run(exe, a...)
}
func start() error {
	base = os.Getenv("ROOK_HOME")
	if base == "" {
		home, e := os.UserConfigDir()
		if e != nil {
			return e
		}
		base = filepath.Join(home, "Rook")
	}
	var e error
	base, e = filepath.Abs(base)
	if e != nil {
		return e
	}
	configFile = filepath.Join(base, "settings.json")
	prefs = map[string]string{}
	if d, er := os.ReadFile(configFile); er == nil {
		var existing map[string]string
		if e = json.Unmarshal(d, &existing); e != nil {
			return fmt.Errorf("Read %s: %w", configFile, e)
		}
		for k, v := range existing {
			if k == "codex" && filepath.IsAbs(v) {
				prefs[k] = v
				continue
			}
			if e = set(k, v); e != nil {
				return e
			}
		}
	} else if !os.IsNotExist(er) {
		return er
	}
	return dispatch(os.Args[1:])
}
func main() {
	if e := start(); e != nil {
		if x, ok := e.(*exec.ExitError); ok {
			fmt.Fprintln(os.Stderr, "Rook:", e)
			os.Exit(x.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "Rook:", e)
		os.Exit(1)
	}
}
