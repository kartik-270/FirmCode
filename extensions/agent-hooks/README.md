# AI Agent Hooks

Lightweight configurations that invoke `guardline scan --changed --json --quiet` after an AI coding agent finishes modifying files, feeding findings back so the agent can self-heal before human review.

- `claude-code/` — Claude Code `Stop` / `PostToolUse` hook config
- `cursor/` — Cursor agent hook config
- `copilot/` — GitHub Copilot agent mode integration
- `windsurf/` — Windsurf integration
