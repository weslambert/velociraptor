---
name: velociraptor-scope-indicator
description: Use when given an indicator - a file hash, file name or path, IP address, domain, process name, user, registry key, or a YARA or Sigma rule - and asked where else it appears, whether any host has it, or how far an intrusion has spread. Searches existing data first, then the fleet, and reports which hosts are affected and which are not checked.
---

# Scope an indicator across hosts

Follow `velociraptor-basics` throughout. The question is "where does
this appear?", so the answer is a list of hosts in three groups:
affected, checked and clear, and not checked.

## 1. Pin down the indicator

- **Type and exact value.** Normalise it: lowercase hashes, full paths,
  domains without a scheme. Several related indicators (a file, its
  hash, its C2 domain) are searched together.
- **Where it would leave traces.** A file: on disk, in execution
  records. An IP or domain: in connections, DNS caches and logs. A
  process name: running state and execution records. A user: accounts
  and logons.
- **The time window.** Live state only shows what is there now; history
  needs execution records and logs.

## 2. Search what is already collected

Collections and hunts already on the server are the cheapest place to
look, and need no collection.

- With the query tier, search earlier results on the server with
  `run_vql` (`velociraptor-vql`).
- Without it, look for recent hunts with matching artifacts
  (`list_hunts`) and read their results.

Note where you looked and how old that data is.

## 3. Search the hosts

Pick artifacts that **match on the endpoint**: a hash, a path glob, a
regex, a YARA or Sigma rule, a remote address. Find them by searching
for the kind of search ("hash", "glob", "yara", "sigma", "netstat",
"dns", "event log") with `list_artifacts`, and read their parameters
with `get_artifact`.

- One or a few hosts: `collect_artifact` on each.
- Many hosts: `velociraptor-hunt`, with the indicator as the artifact's
  parameter.
- Several indicator types: one search per type, not one artifact that
  collects everything.

Bulk file uploads and memory scans are heavy: propose them and wait.

## 4. Confirm the hits

A match on a name or a path can be a coincidence. For each hit, check
the supporting details: hash as well as name, the full path, the
process that made the connection, the time. Mark hits as confirmed or
possible.

## 5. Report coverage, not just hits

Use `velociraptor-report` with:

| Group | Meaning |
|---|---|
| Affected | Confirmed or possible hits, with evidence |
| Checked, nothing found | The search ran and finished with no match |
| Not checked | Offline, errored, out of scope, or not searched for this indicator type |

The "not checked" group is as important as the hits: say how many hosts
are in it and why. Suggest `velociraptor-investigate-host` for each
affected host.
