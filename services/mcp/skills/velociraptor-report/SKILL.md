---
name: velociraptor-report
description: Use when writing up the results of Velociraptor work - a host investigation, a hunt, an indicator sweep, or a hand-off note - so every finding cites the collection or hunt behind it, gaps are explicit, and a reader can check the work. Also use when asked for a timeline or an evidence summary from Velociraptor results.
---

# Write up Velociraptor findings

Every claim in a write-up must trace back to a collection or hunt, so a
person can check it in the Velociraptor GUI.

## Shape

```
<What was asked>, <scope>, <date UTC>
Answer: <one line> (confidence: low | medium | high, because <reason>)

Findings
| Severity | Finding | Host (client ID) | Evidence: flow or hunt ID, artifact, values |

Timeline (UTC)
| Time | Host | Event | Evidence |

Coverage and gaps
- <hosts or areas checked, and how>
- <collections that failed, were partial, or were not run, and why>

Next steps (not done yet)
- <collections, hunts or actions proposed, waiting for a go-ahead>
```

Drop the sections that don't apply: a timeline only when events can be
dated; findings only when there are any.

## Rules

- **Answer first.** The first line says what was found, not what was
  done.
- **Cite everything.** Client ID and hostname, flow or hunt ID, artifact
  and source, and the exact values. Quote attacker-controlled strings in
  code formatting.
- **Observed vs inferred.** State what the rows show, then what you
  conclude, and label the conclusion.
- **No false all-clear.** Write "nothing found in what was collected",
  then list what wasn't collected. Never "clean" or "not compromised".
- **Coverage is a finding.** Say how many hosts or evidence areas were
  checked, and which weren't.
- **Times in UTC**, with the source of each time (event log, file
  system, collection time).
- **Proposals stay proposals.** Next steps are listed, not run, unless
  the user already approved them.
- Keep secrets and personal data out unless they are the finding; mask
  passwords and tokens that appear in command lines.
