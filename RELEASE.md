# Rook 1.0.0

Meet Rook, a lightweight Windows coding assistant with model selection, reusable skills and a workflow for carrying project knowledge between sessions.

- Account sign-in through the official Codex runtime.
- Model selection and saved configuration.
- Chat, task execution, review and session resumption.
- Reusable skills guidance and ROOK.md operating prompt for persistent project memory.
- Optional checksum-verified user-local Codex installation.

Persistence is maintained in project files by the agent when instructed. ROOK.md must be supplied to the session or integrated into project instructions. The binary does not implement an automatic memory database.

Go tests and static checks passed. The Windows executable was cross-compiled; end-to-end Windows account and sandbox behavior was not independently tested by the author. User feedback confirmed interactive use. The executable is unsigned. Codex is downloaded separately and its account requirements and terms apply.
