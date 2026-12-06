"""Export this case's Claude Code sessions to readable Markdown, redacted.

Kept: the prompts, Claude's answers, which tools it used and what came back (shortened).
Removed: credentials and tokens, personal data (owner's name, e-mails, home paths), the owner's
infrastructure (hosts, domains, IPs, PaaS/tunnel/mail tools, ssh) and parts about other projects.
"""
import json, re, sys, os, glob

SRC = os.path.expanduser("~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase")
SESSIONS = {"916f9fec-adf8-519e-a570-c35bc5feab10": "2026-11-29_main-session",
            "57ceb7ec-6309-4e97-91ee-5c81190b9488": "2026-12-06_second-session"}
OUT = sys.argv[1]

DROP_TOOLS = re.compile(r"Coolify|cloudflare|Microsoft_365|semih-iphone|Google_Drive|Google_Calendar|Todoist|revenuecat|sentry", re.I)
OTHER_PROJECT = re.compile(r"iphone|\bse3\b|wireguard|jailbreak|tiktok|appstore\+\+|apple configurator|imazing", re.I)
INFRA_CMD = re.compile(r"\bssh\b|elitebook|coolify|cloudflared|tailscale", re.I)

SUBS = [
    (re.compile(r"sk-ant-[A-Za-z0-9_\-]{8,}"), "[REDACTED_API_KEY]"),
    (re.compile(r"\b(ghp|gho|ghu|ghs|github_pat)_[A-Za-z0-9_]{10,}"), "[REDACTED_TOKEN]"),
    (re.compile(r"\bAKIA[0-9A-Z]{16}\b"), "[REDACTED_TOKEN]"),
    (re.compile(r"AGE-SECRET-KEY-[0-9A-Z]+"), "[REDACTED_KEY]"),
    (re.compile(r"\bxox[abpr]-[A-Za-z0-9-]+"), "[REDACTED_TOKEN]"),
    (re.compile(r"(?i)\b(bearer|token|password|passwd|secret)([\"':= ]+)[A-Za-z0-9_\-\.]{16,}"), r"\1\2[REDACTED]"),
    (re.compile(r"eyJ[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,}"), "[REDACTED_JWT]"),
    (re.compile(r"[A-Za-z0-9._%+\-]+@(?!anthropic\.com|users\.noreply\.github\.com|example\.(com|test|org))[A-Za-z0-9.\-]+\.[A-Za-z]{2,}"), "[email]"),
    (re.compile(r"/Users/rsemihkoc\w*"), "~"),
    (re.compile(r"/home/[a-z]+"), "~"),
    (re.compile(r"R[ıi]za Semih Koca|R[ıi]za Semih|Semih Koca|Rıza|\bSemih\b"), "[owner]"),
    (re.compile(r"Kübra Nur Karasu|Kübra Nur|Kübra|Karasu|Miray Acar|Miray|\bAcar\b"), "[recruiter]"),
    (re.compile(r"[A-Za-z0-9.\-]*rsemihkoca\.com"), "[domain]"),
    (re.compile(r"elitebook[\w\-]*", re.I), "[host]"),
    (re.compile(r"\b(?!127\.0\.0\.1\b)(?!0\.0\.0\.0\b)(?:\d{1,3}\.){3}\d{1,3}\b"), "[ip]"),
    (re.compile(r"coolify[\w\-]*", re.I), "[paas]"),
    (re.compile(r"cloudflared?|tailscale", re.I), "[tunnel]"),
    (re.compile(r"\b[a-z0-9]{24}\b(?=[_-]|\b)"), "[id]"),  # PaaS resource ids
]

def redact(text: str) -> str:
    for rx, rep in SUBS:
        text = rx.sub(rep, text)
    return text

def short(s: str, n: int) -> str:
    s = s if isinstance(s, str) else json.dumps(s, ensure_ascii=False)
    return s if len(s) <= n else s[:n] + f" … [{len(s) - n} more characters]"

def text_of(content) -> str:
    if isinstance(content, str):
        return content
    parts = []
    for c in content or []:
        if isinstance(c, dict) and c.get("type") == "text":
            parts.append(c.get("text", ""))
        elif isinstance(c, dict) and c.get("type") == "tool_result":
            parts.append(text_of(c.get("content")))
    return "\n".join(parts)

def export(path: str, title: str) -> str:
    out = [f"# {title}\n", "Exported from Claude Code and redacted (see ai-sessions/README.md).\n"]
    dropped_ids = set()
    for line in open(path):
        try:
            d = json.loads(line)
        except Exception:
            continue
        kind, msg, ts = d.get("type"), d.get("message") or {}, (d.get("timestamp") or "")[:16].replace("T", " ")
        content = msg.get("content")
        if kind == "user":
            if isinstance(content, list) and any(isinstance(c, dict) and c.get("type") == "tool_result" for c in content):
                for c in content:
                    if not isinstance(c, dict) or c.get("type") != "tool_result":
                        continue
                    if c.get("tool_use_id") in dropped_ids:
                        out.append("> result: [redacted: personal infrastructure]\n")
                        continue
                    r = text_of(c.get("content"))
                    if OTHER_PROJECT.search(r):
                        out.append("> result: [redacted: another project]\n")
                        continue
                    out.append("> result: " + redact(short(r, 600)).replace("\n", "\n> ") + "\n")
                continue
            t = text_of(content)
            if not t.strip() or t.startswith("<command-") or t.startswith("<local-command"):
                continue
            if OTHER_PROJECT.search(t):
                t = "[redacted: about another project]"
            out.append(f"\n## User · {ts}\n\n{redact(t)}\n")
        elif kind == "assistant" and isinstance(content, list):
            for c in content:
                if not isinstance(c, dict):
                    continue
                if c.get("type") == "text" and c.get("text", "").strip():
                    t = c["text"]
                    if OTHER_PROJECT.search(t):
                        t = "[redacted: about another project]"
                    out.append(f"\n### Claude · {ts}\n\n{redact(t)}\n")
                elif c.get("type") == "tool_use":
                    name, inp = c.get("name", ""), c.get("input", {})
                    blob = json.dumps(inp, ensure_ascii=False)
                    if DROP_TOOLS.search(name) or INFRA_CMD.search(blob) or OTHER_PROJECT.search(blob):
                        dropped_ids.add(c.get("id"))
                        out.append(f"\n> tool: {name if not DROP_TOOLS.search(name) else '[infrastructure tool]'} — [redacted: personal infrastructure or another project]\n")
                        continue
                    desc = inp.get("description") or inp.get("command") or inp.get("file_path") or inp.get("prompt") or blob
                    out.append(f"\n> tool: {name} — " + redact(short(desc, 400)).replace("\n", "\n> ") + "\n")
    return "\n".join(out)

os.makedirs(OUT, exist_ok=True)
for sid, title in SESSIONS.items():
    md = export(os.path.join(SRC, sid + ".jsonl"), title)
    open(os.path.join(OUT, title + ".md"), "w").write(md)
    sub = os.path.join(SRC, sid, "subagents")
    for i, f in enumerate(sorted(glob.glob(os.path.join(sub, "*.jsonl")))):
        name = f"{title}_subagent-{i + 1:02d}"
        open(os.path.join(OUT, name + ".md"), "w").write(export(f, name))
print("ok")
