# AI sessions

The Claude Code sessions in which this case was built, exported to Markdown:

- `2026-11-29_main-session.md`: the main session (29 Nov – 6 Dec), from reading the case to delivery.
- `2026-12-06_second-session.md`: a parallel session on 6 Dec.
- `*_subagent-NN.md`: the sub-agents those sessions started (reviewers, evaluators, research, forks).

Reviews by other models (GPT through a separate agent) are in `scc-docs/reviews/`, saved as written.

**How they were exported.** `scripts/export_sessions.py` reads the session files and keeps the prompts,
Claude's answers, every tool call (shortened) and its result (shortened to 600 characters).

**What was redacted** (and why): credentials and tokens of any kind (none were found: the agent never
read `.env`, see `CLAUDE.md`); personal data (the owner's name, e-mail addresses, home paths); the owner's
personal infrastructure (servers, domains, IP addresses, the PaaS, tunnels, mail and calendar tools, ssh
commands) and parts about other projects that happened in the same sessions. Nothing about how this case
was solved was removed. The result was scanned with gitleaks: no leaks.

**Use.** Shared only to evaluate this application; see `README.md` and `LICENSE`.
