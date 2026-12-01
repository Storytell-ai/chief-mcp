# Chief for Claude Code

A Claude Code plugin. It connects Claude Code to Chief's hosted MCP server and teaches it to read and follow what
you record with Chief Companion.

```sh
claude plugin marketplace add Storytell-ai/chief-mcp
claude plugin install chief@chief
```

Then run `/mcp`, pick `chief`, and sign in with your Chief account.

| File | What it does |
|---|---|
| `.mcp.json` | Adds the hosted server, `https://mcp.chief.bot/mcp`, signed in with your Chief account. |
| `skills/chief-captures/SKILL.md` | When to read a capture, wait for one, or follow it live, and whose words count as requests. Claude Code loads it only when a capture comes up. |
| `monitors/monitors.json` | Runs `chief captures wait --notify --key $PPID` for the session's life, so each recording you finish starts a turn in the session you last worked in. |
| `hooks/hooks.json` | Reports each prompt and file edit with `chief captures listening --key $PPID`, so the CLI can tell sessions apart and wake only the most recently used one that's still running. |
| `scripts/chief` | Runs the `chief` the monitor and hooks use: the one on your PATH if it's new enough, else Chief Companion's own copy. Without one, or signed out, the plugin still connects the server and the skill, and nothing wakes a session. |

The server's own prompts show up as commands too: `/mcp__plugin_chief_chief__latest_capture` and
`/mcp__plugin_chief_chief__follow_capture`.

For whoever changes it:

- If you added the server yourself with `claude mcp add chief`, remove that one (`claude mcp remove chief`) after
  installing the plugin, or Claude Code lists every tool twice.
- What every MCP client should know lives in the server's instructions and tool descriptions, not here. The skill
  is only the capture workflow on top of them; keep the two from repeating each other.
- Any exit of the monitor's command starts a turn in the session. So whatever `chief` does, missing, too old for
  `--notify`, or signed out, the command ends in a sleep, and its stderr is dropped. `--notify` itself retries
  through network failures and exits only for a rejected sign-in.
- The monitor prints a pointer, never a capture's words: the session reads the capture through the MCP server, where
  its rules about whose words count travel with it.
- Every session runs the monitor, and `--key` picks the one that prints: the most recently prompted or edited
  session that's still running. So one finished recording wakes one session, not every open one.
- `$PPID` is the Claude process for the monitor and the hooks alike. It's written without braces: Claude Code
  substitutes `${…}` in a monitor's command itself.
- `scripts/chief` takes the first `chief` whose `--help` lists `--key`, so a Companion user needs nothing on their
  PATH, and an older Homebrew `chief` is passed over rather than waking every session.
- `plugin.json` has no `version`, so each commit is one to update to. A version there would hold everyone on
  their copy until it's changed.

Check it with `claude plugin validate integrations/claude-code`, and `claude plugin validate .` at the repository
root, which has the marketplace.
