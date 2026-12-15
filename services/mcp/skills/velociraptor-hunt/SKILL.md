---
name: velociraptor-hunt
description: Use when asked to check many endpoints at once with Velociraptor - "which hosts have X", "run this across the fleet", "hunt for Y", or to follow up an existing hunt. Plans the hunt from a hypothesis, tests it on one client, scopes it, creates it paused, starts it only with the user's confirmation, then follows it and analyses the results across hosts.
---

# Hunt across many hosts

Follow `velociraptor-basics` throughout. A hunt runs one artifact on
every client it targets as they come online, so mistakes multiply. Plan
first, test small, then scale.

## 1. State the hypothesis

One sentence that the results can confirm or refute, for example "some
hosts run a service from a user-writable path". Note what a positive row
would look like, and what you will do with the answer.

## 2. Check for existing work

`list_hunts`: a recent hunt with the same artifact may already answer
it. Read its results instead of starting another.

## 3. Choose and test the artifact

1. Find candidates with `list_artifacts` and read them with
   `get_artifact`, as in `velociraptor-basics`.
2. Prefer artifacts that filter on the endpoint (by a regex, a path, a
   hash or a time range) and return few rows per host. An artifact that
   returns everything and leaves the filtering to you multiplies data by
   the number of hosts.
3. If you have the collect tier, run it on one representative client
   first. Check the rows look like you expect, the run time is
   reasonable and the parameters do what you think.

## 4. Scope the targets

Narrow by the client attributes `create_hunt` accepts: labels, excluded
labels, OS and a hostname pattern. Use a client limit for a first wave
if the fleet is large. An artifact written for one OS targets only that
OS automatically.

## 5. Create it paused

`create_hunt` with a clear description: it is what people see in the
hunt list. The hunt is created paused, and the reply gives the number of
clients it would reach. Tell the user that number and the targets
before going on.

## 6. Start it with the user's confirmation

`start_hunt` asks the user to confirm, showing the artifact, targets and
client count. If the AI client can't ask, or the user declines, the hunt
stays paused: tell the user they can start it in the Velociraptor GUI.
Never try to start a hunt any other way.

If the tool's description says the operator turned confirmation off,
`start_hunt` starts the hunt at once. Then get the user's go-ahead in
the conversation first, unless you are running unattended for exactly
this purpose.

## 7. Follow it

`get_hunt` for progress: clients scheduled, finished, with results and
with errors. Hunts finish as clients come online, so a hunt can stay
open for hours or days; report progress rather than waiting. Look at
errored clients with `get_hunt_flows` and `get_collection`.

## 8. Analyse across hosts

- `get_hunt_results` gives the first rows from all clients together.
  For more, page through `get_hunt_flows` and read each client's rows
  with `get_results`, or summarise on the server with `run_vql` if you
  have the query tier (`velociraptor-vql`).
- **Stack, don't scroll.** Count how many hosts share each value (a
  path, a hash, a command line, a parent process). Values that appear on
  almost every host are usually baseline; values on one or two hosts
  are where to look.
- Compare like with like: servers with servers, one OS at a time.
- A host with no rows is "nothing found", not "clean": check it
  finished without error.

## 9. Stop it when done

`stop_hunt` once the question is answered, or if it is collecting far
more than expected. Rows already collected are kept.

## 10. Report

Use `velociraptor-report`: the hypothesis and answer, coverage (clients
targeted, finished, errored, offline), the outliers with evidence, and
the hosts to look at next with `velociraptor-investigate-host`.
