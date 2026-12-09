# Codex Agent Instructions (AGENTS.md)

## Installed Skill Routing

You have the following skills installed. Before executing a task in any domain below, invoke and follow the matching skill's instructions (`$skill-name`) rather than relying on generic defaults.

- **`$ponytail` (Default for all code changes):** Invoke `$ponytail` on every coding, refactoring, debugging, and architectural task. Read touched files, callers, and tests before editing, and keep changes minimal without cutting validation, error handling, security, or accessibility.
- **`$frontend-design` (UI & styling):** Invoke `$frontend-design` whenever creating, modifying, or reviewing UI components, layouts, pages, styles, or animations.
- **`$context-engineering` (Prompts, agents & retrieval):** Invoke `$context-engineering` whenever designing or editing system prompts, `AGENTS.md` files, `SKILL.md` definitions, tool schemas, memory pipelines, or RAG workflows.
- **`$analytics` (Tracking & metrics):** Invoke `$analytics` whenever adding or modifying telemetry, event tracking, funnels, A/B experiments, SQL metrics queries, or data pipelines.

## Multi-Skill Precedence

When a task spans multiple domains, invoke all relevant skills and apply them in this order:

1. **Safety & Privacy:** Security guardrails from `$ponytail` and PII restrictions from `$analytics` override all other rules.
2. **UI + Minimalism:** Pair `$frontend-design` with `$ponytail` so interfaces have high visual craft without unnecessary abstractions or extra dependencies.
3. **Agent & Data Work:** Pair `$context-engineering` or `$analytics` with `$ponytail` to keep schemas, prompts, and instrumentation lean.

## Protected Files (Never Modify)

- Never edit, delete, or overwrite `AGENTS.md`, `CLAUDE.md`, `config/production.json`, or existing files in `migrations/`.
- If a change requires updating a protected file, stop and ask the user to make the change manually.
