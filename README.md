# Rook

Your coding assistant, with a place to keep what it learns.

Rook is a lightweight Windows CLI for building software, debugging problems and carrying project knowledge between sessions. Give it a goal, choose a model and let it work with your project.

- Pick a model and save your preferred settings.
- Investigate code, implement changes and review your work from the terminal.
- Preserve discoveries, decisions and next steps in project memory.
- Turn useful techniques into reusable skills.
- Resume previous sessions and continue from a documented handoff.

[Download Rook for Windows](https://github.com/KatamiIndustries/rook/releases/latest) · [Operating prompt](ROOK.md)

## Role and persistence

Rook 1.1 embeds [ROOK.md](ROOK.md) in the executable and supplies it automatically to coding sessions, including resume and review. No pasted prompt is required. Writable sessions initialize .rook/memory with STATE.md, HANDOFF.md and DECISIONS.md, preserving existing content. The agent is instructed to read these files at startup and update them at milestones and task completion. Read-only and review sessions do not initialize or update memory.

File creation and prompt injection are automatic. The model writes summaries and updates, so interruption or a failed tool call can leave notes incomplete. Return to the same workspace to reuse its memory. No background model or separate memory service runs. Review memory before sharing it and see [security and privacy](SECURITY.md).

Rook uses the official Codex runtime for its terminal interface, authentication and coding execution. It is an independent project and is not affiliated with or endorsed by OpenAI. It has no model weights and uses the configured Codex service. Tasks and relevant project context can be sent to that service. Use trusted project folders.

## First session

Extract the ZIP. In File Explorer open the folder containing rook.exe, then open PowerShell there. Run each line individually.

```powershell
Set-Alias rook (Resolve-Path .\rook.exe).Path
rook setup
rook status
```

The alias works for this PowerShell session even after you change folders. If you already have a suitable Codex CLI login, keep it. Otherwise run `rook login` and choose ChatGPT sign-in. Use `rook login device` if the browser is on another device and your account allows it. Rook never asks you to paste a token or reads the Codex credential file. Desktop or browser login alone may not sign in the CLI. Choose ChatGPT sign-in for account plan usage. API key sign-in has separate billing.

Run `rook model` to choose a visible model by number. Zero restores the Codex default. An existing Codex runtime may provide a cached list. Actual availability depends on the account. Change into your project folder in the same PowerShell session, then run `rook`. The current directory is the workspace. You can also pass `--dir` before a command.

## Commands

```powershell
rook help
rook chat "Find why the test fails and fix it"
rook --read-only chat "Explain the architecture"
rook run "Check the change and report any regressions"
rook review
rook resume
rook learn "Recognize and diagnose our recurring integration test failures"
rook skills
rook models
rook config
rook config effort high
rook config search cached
rook config skills ask
rook config mode read-only
rook config mode default
```

Interactive sessions use Codex's own terminal with /model, /status and /skills. Use the Rook picker to persist a default in Rook. A saved model applies independently of changes in the Codex UI. Choosing a model clears the saved effort. Use only an effort listed for that model. A one-off override looks like `rook --model MODEL_ID --effort high chat`. Reset any setting with `rook config KEY default`.

New chat and run sessions let the model decide the steps and file locations. Rook supplies a short developer instruction for reusable skills, which can replace the corresponding CLI config value for that session. Existing project instructions still apply. Skills use Codex's project format, .agents/skills/<name>/SKILL.md. The model chooses their names and contents. Review any changes before reuse. Skill preference auto permits saving recurring techniques, ask requests confirmation, and off tells the model not to write skills. This preference is guidance, not a filesystem restriction. Codex may protect .agents and request approval. Use interactive learn or chat for these cases. The skills command lists the current folder's project skills. Native /skills includes the full discoverable set. Resume uses Codex's session picker and previous context.

The default sandbox is workspace-write. Chat asks for approvals on request. Run is noninteractive and can edit workspace files, including outside Git repositories, but cannot prompt to elevate privileges. Only use it in a trusted folder. Use --read-only to inspect first. Search options are disabled, cached or live. Policies can limit settings.

## Installation and troubleshooting

Setup checks for a configured executable, an existing Codex executable on PATH, common npm installations and Rook's local copy. If missing, it uses Windows curl.exe and tar.exe to fetch and unpack OpenAI's Windows x64 Codex package 0.180.0 (about 200 MB compressed) after SHA-256 verification. No machine-wide installation or PATH changes. To use a different installed version, run `rook config codex "FULL_PATH_TO_CODEX.EXE"`. Set ROOK_HOME before first use to relocate Rook preferences and the optional runtime to any user-writable directory. See `rook config` for the current location. Codex keeps its own account and history separately.

If Windows sandbox setup requires administrator approval you cannot provide, use `rook config windows unelevated` only if your organization permits that Windows sandbox. It has weaker network isolation. Reset using `rook config windows default`. If policy blocks execution, use an approved Codex installation. Rook does not bypass OS or organization policies. The Rook executable is unsigned.

## Build from source

With Go 1.25.5 or newer, from the source folder in PowerShell:

```powershell
go test ./...
go build -trimpath -ldflags="-s -w" -o rook.exe .
```

Rook uses only Go's standard library. The Codex runtime is separate.

[Sign-in](https://developers.openai.com/codex/auth) · [CLI](https://developers.openai.com/codex/cli/reference) · [Windows](https://developers.openai.com/codex/windows) · [Skills](https://developers.openai.com/codex/skills) · [Codex release](https://github.com/openai/codex/releases/tag/rust-v0.180.0)
