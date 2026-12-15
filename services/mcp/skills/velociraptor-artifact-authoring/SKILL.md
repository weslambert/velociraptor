---
name: velociraptor-artifact-authoring
description: Use when asked to write, change or review a Velociraptor artifact - "make an artifact that collects X", "turn this VQL into an artifact", "add a parameter to Y". Starts from what existing artifacts already do, designs parameters and sources, validates every query, tests on one client, and hands the result to a person to add to the server.
---

# Write a Velociraptor artifact

Follow `velociraptor-basics` and `velociraptor-vql` throughout. An
artifact is a YAML file: a name, a description, parameters, and one or
more sources, each with a VQL query.

## 1. Don't duplicate

Search `list_artifacts` for the behaviour you need (pass `type` for
anything other than client artifacts) and read the closest
matches with `get_artifact`. If one does the job with different
parameters, use it. If one nearly does, base the new one on it, or call
it from yours (`Artifact.Name(...)` in VQL) rather than copying its
query.

## 2. Design

- **Name.** `<OS>.<Category>.<Thing>`, matching the server's existing
  names: `Windows.`, `Linux.`, `MacOS.` or `Generic.` for anything
  cross-platform. Use `Custom.` as the first part for local artifacts if
  your organisation does.
- **Type.** `CLIENT` for a collection on endpoints, `SERVER` for the
  server, `CLIENT_EVENT` or `SERVER_EVENT` for monitoring.
- **Description.** What it collects, what each source returns, what it
  costs (run time, uploads), and anything it can't see.
- **Parameters.** Everything a user might reasonably change: paths,
  regexes, time ranges, limits. Give each a type and a safe default. Let
  users narrow on the endpoint (regex, glob, hash), so hunts return few
  rows.
- **Sources.** One per kind of result. Use a `precondition` on the OS
  (or on what the query needs) so the artifact skips hosts it doesn't
  apply to instead of failing.
- **Cost and safety.** Avoid uploading files unless that is the point,
  and say so in the description. Never shell out to external programs
  where a VQL plugin does the job.

## 3. Write and validate each query

Write each source's VQL, then `validate_vql` it, with the parameters
declared as `LET` defaults so they resolve. Fix every error before
going on.

## 4. Test it

An artifact has to be on the server before it can be collected. Ask a
person to add the draft (for example as a `Custom.` artifact in the
GUI), then:

1. `get_artifact` to check the server parsed it as intended. Check its
   `implied_permissions` too: anything there (such as `EXECVE`) belongs
   in the description.
2. Run it, according to its type:
   - `CLIENT`: `collect_artifact` on one representative client per OS
     it supports.
   - `SERVER`: `collect_server_artifact` (server tier), then read it
     with `get_collection` and `get_results` with `client_id` set to
     `server`. If the artifact changes the server, ask first.
   - `CLIENT_EVENT` or `SERVER_EVENT`: the MCP tools can't run event
     artifacts. Test the query's logic with `run_vql` on sample data if
     you can, and ask a person to enable it on a test client or the
     server.
3. Check the rows, the run time and the logs, and fix what's wrong.

## 5. Hand it over

Give the user the final YAML, a one-paragraph summary, the clients and
results it was tested with, and anything still open. Adding or changing
artifacts on the server stays with a person.
