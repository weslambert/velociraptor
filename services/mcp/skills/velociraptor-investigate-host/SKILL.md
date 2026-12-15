---
name: velociraptor-investigate-host
description: Use when asked to triage, check or investigate one endpoint with Velociraptor, for example "is this host compromised", "what's unusual on X", "what happened on this machine around 14:00", or "look into this alert on host Y". Turns the question into evidence to gather, finds the artifacts that hold it on this server, collects, correlates and reports with evidence.
---

# Investigate one host

Follow `velociraptor-basics` throughout. This skill is about the order of
work, not about particular artifacts: find the artifacts on the server
for each step, as `velociraptor-basics` describes.

## 1. Frame the question

Write down, before collecting anything:

- **The question.** "Is it compromised" is too broad to finish; turn it
  into checkable questions, for example "is anything persisting that
  shouldn't", "what ran from user-writable paths", "who logged on".
- **What prompted it.** An alert, a report, an indicator. Carry any
  indicator (process, hash, IP, domain, path, user) through every step.
- **The time window.** Around an alert time, or recent activity. Many
  artifacts take a time range: use it.
- **Limits.** Whether you may collect at all, and whether heavier
  collections (file uploads, memory) need asking first.

## 2. Identify the host

`find_clients`, then `get_client`: record client ID, hostname, OS and
release, labels and last seen. If it is offline, say so and work from
existing collections only.

## 3. Gather evidence, lightest first

Work through the evidence areas the question needs, in this order.
Earlier areas are cheap and live; later ones are heavier or historical.

| Area | What it answers | Words to search artifacts with |
|---|---|---|
| Host | OS, uptime, users, agent | client info, users |
| Running state | What is running now, from where, by whom | process, pslist, services |
| Network | Listening ports, connections, DNS | netstat, connections, DNS cache |
| Persistence | What starts automatically | persistence, autoruns, scheduled task, service, cron, launchd, startup |
| Execution history | What ran before, and when | execution, prefetch, amcache, shimcache, shell history, bash history |
| Accounts and logons | Who is there and who signed in | users, logon, authentication, sudo, last |
| Logs | What the system recorded | event log, journal, syslog, unified log |
| Files | Recent or suspicious files | file finder, glob, recent files, timeline |

For each area:

1. Check `list_collections` for a recent run you can reuse.
2. Otherwise find an artifact for the client's OS (`list_artifacts`,
   then `get_artifact`) and collect it. Start independent collections
   together and follow them, rather than one at a time.
3. Read only the columns that bear on the question.

Stop adding areas once the question is answered either way. Say which
areas you skipped.

## 4. Look for what doesn't fit

What counts as unusual depends on the host's role, so compare with what
the host should be doing. Signs that usually deserve a closer look:

- Programs running from user-writable, temporary or hidden locations.
- System program names in the wrong place, or with the wrong parent.
- Scripting engines with encoded, obfuscated or download-and-run command
  lines.
- Document, browser or server processes starting shells.
- Binaries deleted from disk but still running.
- Listeners or outbound connections from programs that shouldn't use the
  network.
- Persistence entries pointing at user-writable paths, or created
  recently.
- New or unexpected accounts, privileges or logons at odd times.
- Any match for the indicator you were given.

## 5. Correlate

Join findings across areas on process ID, path, user and time. A
process that also has a network connection, a persistence entry and an
execution record is far stronger than any one of those alone. Build a
short timeline of the events you can date.

## 6. Decide the next step

- Nothing found in what was collected: say so, with the gaps.
- Something found on this host: check whether it appears elsewhere with
  `velociraptor-scope-indicator`.
- Heavier evidence needed (files, memory, a full triage collection):
  propose it and wait for a go-ahead.

Never isolate a host, delete files or run remediation without the
user's explicit go-ahead for that specific action.

## 7. Report

Use `velociraptor-report`: the verdict with a confidence, findings with
evidence, the timeline, the gaps and the suggested next steps.
