# Security and privacy

Rook delegates authentication and coding execution to the official Codex CLI. It does not read or export account credentials. Account identity and usage are managed by Codex.

Coding sessions may send relevant project content to the configured model service. Rook is not an offline model. Use the permissions and account policies appropriate to your project.

Project memory in .rook/memory contains agent-written summaries. It is ordinary local text and is not encrypted. Review it before sharing or committing a project. Do not store secrets there. Rook's own repository ignores .rook; other projects should decide whether to ignore or deliberately version their memory files.

Default interactive sessions use workspace-write with on-request approvals. Noninteractive run uses the workspace sandbox without approval prompts and can modify project files. Read-only sessions do not initialize memory. The unelevated Windows sandbox option has weaker network isolation than elevated sandboxing. No sandbox-bypass mode is exposed by Rook.

The optional runtime download is pinned to an official release and checked against a known SHA-256 value before extraction. The Rook binary is unsigned. This project has not undergone an independent security audit.

Report suspected vulnerabilities privately to the repository owner before publicly posting sensitive evidence. Never include live credentials in an issue.
