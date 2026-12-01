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
| `monitors/monitors.json` | Once the skill has been used in a session, runs `chief captures wait --notify` for the rest of it, so each recording you finish starts a turn there. It needs the `chief` CLI, which Chief Companion installs from Settings › Coding Agents, or Homebrew does (`brew install --cask Storytell-ai/tap/chief`); without it, or signed out, it does nothing. |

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
- It starts on the skill's first use, not with every session, so only a session where captures came up wakes
  for one.
- `plugin.json` has no `version`, so each commit is one to update to. A version there would hold everyone on
  their copy until it's changed.

Check it with `claude plugin validate integrations/claude-code`, and `claude plugin validate .` at the repository
root, which has the marketplace.
