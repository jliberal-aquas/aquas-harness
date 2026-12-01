"""Extract human prompts, tool calls and final assistant text from Claude Code transcripts.

Usage: python -I extract.py <out.jsonl>
Read-only over the transcripts; writes only <out.jsonl>.
"""
import glob
import json
import os
import sys

ROOT = os.path.expanduser("~/.claude/projects")
PREFIX = "D--Sillicon-Saint-AQUAS-Projects-aquas-harness"

SKIP_PREFIXES = (
    "<command-name>", "<command-message>", "<command-args>", "<local-command",
    "<system-reminder>", "Caveat:", "<bash-input>", "<bash-stdout>", "<bash-stderr>",
    "<task-notification>", "<user-prompt-submit-hook>",
)


def text_of(content):
    if isinstance(content, str):
        return content, False
    parts, has_tool_result = [], False
    for b in content or []:
        if not isinstance(b, dict):
            continue
        if b.get("type") == "tool_result":
            has_tool_result = True
        elif b.get("type") == "text":
            parts.append(b.get("text", ""))
        elif b.get("type") == "image":
            parts.append("[image]")
    return "\n".join(parts), has_tool_result


def short_args(name, inp):
    if not isinstance(inp, dict):
        return ""
    for k in ("command", "file_path", "pattern", "skill", "subagent_type", "description", "url", "query", "action"):
        if k in inp:
            v = str(inp[k])
            extra = ""
            if name == "Agent":
                extra = " | " + str(inp.get("description", ""))
            return (k + "=" + v.replace("\n", " "))[:200] + extra
    return json.dumps(inp, ensure_ascii=False)[:150]


def is_human(d):
    if d.get("type") != "user" or d.get("isSidechain") or d.get("isMeta") or d.get("isCompactSummary"):
        return None
    if d.get("toolUseResult") is not None:
        return None
    txt, has_tr = text_of(d.get("message", {}).get("content"))
    if has_tr:
        return None
    t = txt.strip()
    if not t:
        return None
    if t.startswith(SKIP_PREFIXES) or t.startswith("[Request interrupted"):
        # keep slash commands with args as a prompt
        if t.startswith("<command-name>") or t.startswith("<command-message>"):
            import re
            m = re.search(r"<command-name>(.*?)</command-name>", t, re.S)
            a = re.search(r"<command-args>(.*?)</command-args>", t, re.S)
            if m:
                return "[slash] " + m.group(1).strip() + " " + (a.group(1).strip() if a else "")
        return None
    return t


def main(out):
    rows = []
    files = []
    for d in sorted(glob.glob(os.path.join(ROOT, PREFIX + "*"))):
        for f in glob.glob(os.path.join(d, "*.jsonl")):
            files.append((os.path.basename(d), f))
    for proj, f in files:
        sid = os.path.basename(f)[:-6]
        entries = []
        with open(f, encoding="utf-8") as fh:
            for line in fh:
                try:
                    entries.append(json.loads(line))
                except Exception:
                    pass
        title = None
        tpath = os.path.join(os.path.dirname(f), sid, "custom-title.json")
        if os.path.exists(tpath):
            try:
                title = json.load(open(tpath, encoding="utf-8"))
            except Exception:
                title = None
        for e in entries:
            if e.get("type") == "custom-title":
                title = e.get("customTitle") or title
        cur = None
        seen_uuid = set()
        for e in entries:
            if e.get("uuid") in seen_uuid:
                continue
            seen_uuid.add(e.get("uuid"))
            h = is_human(e)
            if h is not None:
                if cur:
                    rows.append(cur)
                cur = {
                    "project": proj, "session": sid, "title": title,
                    "ts": e.get("timestamp"), "promptSource": e.get("promptSource"),
                    "entrypoint": e.get("entrypoint"), "cwd": e.get("cwd"),
                    "branch": e.get("gitBranch"), "prompt": h,
                    "tools": [], "final_text": "", "texts": 0,
                }
                continue
            if cur is None or e.get("isSidechain"):
                continue
            if e.get("type") == "assistant":
                for b in e.get("message", {}).get("content", []) or []:
                    if not isinstance(b, dict):
                        continue
                    if b.get("type") == "tool_use":
                        cur["tools"].append(b.get("name") + ": " + short_args(b.get("name"), b.get("input")))
                    elif b.get("type") == "text" and b.get("text", "").strip():
                        cur["final_text"] = b["text"]
                        cur["texts"] += 1
                cur["last_ts"] = e.get("timestamp")
        if cur:
            rows.append(cur)
    rows.sort(key=lambda r: r["ts"] or "")
    with open(out, "w", encoding="utf-8") as fo:
        for i, r in enumerate(rows, 1):
            r["n"] = i
            fo.write(json.dumps(r, ensure_ascii=False) + "\n")
    print(len(files), "files;", len(rows), "prompts;", rows[0]["ts"], "->", rows[-1]["ts"])


if __name__ == "__main__":
    main(sys.argv[1])
