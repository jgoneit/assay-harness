---
name: brownfield
description: Change existing code whose current behaviour, callers or data you do not fully know, such as legacy modules, shared tables, or contracts no test pins. Produces the consumers of what you change, the current behaviour pinned where it can be observed, a comparison with real data, and an honest account of what could not be observed.
---

# brownfield

A good result has these parts, each reported in the brief's fold, with what could not be observed among what was not checked; questions go under 정해 주세요. On Track 2, also pass the consumers to the review as context.

- **Consumers**: everything that reads or writes what you change, including what a text search misses: fields an API returns, database columns, serialized formats, code in another language that reads the same bytes, feature flags, and callers several layers away.
- **Current behaviour pinned** at the outer boundary where it can be observed (an API response, a query result, a batch output), each part marked keep, change or unclear. For unclear behaviour, the commit and pull request that introduced it have been read. What the history does not answer becomes `[ASK]` under 정해 주세요, and what you infer is labelled as inference.
- **Real data compared** where you can reach it (schema, sample rows, counts): the nulls, legacy codes, duplicates or unit mismatches that the code does not show, and which assumption the data confirmed.
- **What could not be observed**, said plainly, with what protects it instead: a seam pull request that changes no behaviour, a dry run, a flag or a staged rollout. A test that only exercises mocks is not evidence of current behaviour.
- **Mocks** only at boundaries that are separate in production too, each named in the brief.
