# Rook 1.1.0

Rook now automatically loads its embedded operating prompt. Writable coding sessions initialize project memory, preserve existing notes and instruct the agent to maintain current state, decisions and a handoff. No initial prompt paste is needed.

Read-only and review sessions preserve existing memory without creating new files. Resume receives the operating instructions as well. Summaries are maintained by the model; abrupt interruption can prevent the final update.

Added tests for prompt injection, existing memory preservation and read-only behavior. Go tests and static checks passed. Windows executable cross-compiled; live Windows execution of this update remains unverified. Binary is unsigned.

Security review of tracked text in all existing commits found no credential patterns or private project paths. This is a scoped review, not a comprehensive security audit. See SECURITY.md for data handling details.
