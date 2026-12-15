# Skills for the MCP server

The MCP server gives an AI agent tools. These skills teach it how to
use them for common DFIR work.

| Skill | Use |
|---|---|
| `velociraptor-basics` | Conventions every task follows; the others build on it |
| `velociraptor-investigate-host` | Triage or investigate one endpoint |
| `velociraptor-hunt` | Plan, run and analyse a hunt |
| `velociraptor-scope-indicator` | Find where an indicator appears |
| `velociraptor-vql` | Write, validate and run VQL |
| `velociraptor-artifact-authoring` | Write and test an artifact |
| `velociraptor-report` | Write up findings with evidence |

The skills describe workflows, not particular artifacts. They tell the
agent to discover the artifacts each server has (`list_artifacts`,
`get_artifact`), so they work with any deployment, including one with
its own custom artifacts.

Skills are guidance. What must not happen is enforced by Velociraptor's
permissions and by the MCP server's tiers, limits and confirmations,
whether or not a skill is loaded.

## Install

The skills use the Agent Skills format (a folder with a `SKILL.md`), so
the same files work in several agents. Copy each folder to:

| Agent | Folder |
|---|---|
| Claude Code | `~/.claude/skills/` (all projects) or `.claude/skills/` (one project) |
| OpenCode | `~/.config/opencode/skills/`; it also reads `~/.claude/skills/` and `~/.agents/skills/` |
| Other Agent Skills clients | `~/.agents/skills/`, or see the client's documentation |

For example, from this folder:

```
mkdir -p ~/.claude/skills && cp -R velociraptor-* ~/.claude/skills/
```

Use the skills from the same Velociraptor version as the `velociraptor
mcp` binary: they name its tools and arguments.

## Changing them

`skills_test.go` checks that every tool, argument and reply field a
skill names in backticks exists, and that the tier table in
`velociraptor-basics` lists every tool. When a tool changes, update the
skills in the same change.
