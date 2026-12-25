# Architecture

```
.git ──> repo ──> history ──> changelog ──> Markdown
           │         ▲  │
.versemark.json ─> config └──> report, server ──> table, panel
                     │
message <── lint <───┘
```

| Package | Job |
| --- | --- |
| `internal/semver` | versions, their order, and what raising or comparing them means |
| `internal/message` | takes a commit message apart: type, scope, footers, issues, reverts |
| `internal/repo` | reads objects, packs, refs and tags from a `.git` folder; writes small ones for the demo and tests |
| `internal/config` | `.versemark.json` and its defaults |
| `internal/history` | divides commits among releases, pairs reverts, finds the next version, judges old ones |
| `internal/lint` | the rules for messages |
| `internal/changelog` | notes as Markdown, and merging them into a file |
| `internal/project` | one repository as a snapshot, and watching it |
| `internal/demo` | the tea shop |
| `internal/report` | tables, Markdown and JSON for the command line |
| `internal/server` | API, stream and panel |

## Reading a repository

`repo` knows what is needed to walk commits and nothing more. An object is
looked for in the packs first: the fanout table narrows the search in the
index, a binary search finds the offset, and deltas are applied on the way back
up. Loose objects are inflated from their file. Folders in
`objects/info/alternates` are searched, too.

Refs come from `packed-refs` and are overridden by loose files. A `.git` file
leads to the folder of a worktree and `commondir` from there to the shared part.
The commits in `shallow` are treated as if they had no parents.

Nothing in the folder is trusted: objects over 16 MiB, deltas that point outside
their base and chains without end are errors. The tests let git itself pack,
clone and check what `repo` reads and writes.

## Commits and releases

Tags are sorted by version. From the lowest on, each claims all commits below it
that are not claimed yet. That way a fix made on an old release line stays with
the release it was made for when the branch is merged later. A pre-release
whose final version is out is not a release of its own.

The next version is the last stable one raised by the highest level among all
commits since, pre-releases included. It is never lower than a version that a
pre-release announced.

A past release is judged in the same way: the version its commits ask for is
worked out from the one before. Going from 0.x to 1.0.0 always fits, as that is
a decision.

## Merging a changelog

The file is cut at its `## ` headings, leaving code blocks alone. Parts that are
there are never written anew; a missing release becomes a new part in front of
the next older one. A second run therefore changes nothing. The file is written
beside the old one and renamed.

Text from commits is put on one line, and characters that would turn into
markup are escaped, except inside backticks.

## The panel

A snapshot is never changed. When the head, a tag, the settings or the
changelog change, a new one takes its place and the stream tells the page, which
asks again for what it shows. If reading fails, the last good snapshot stays and
the page says what is wrong.

The page is plain JavaScript in modules, without a build step.
