<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="versemark" width="430">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/betulaydurmuss/versemark/actions/workflows/ci.yml"><img src="https://github.com/betulaydurmuss/versemark/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="https://github.com/betulaydurmuss/versemark/actions/workflows/codeql.yml"><img src="https://github.com/betulaydurmuss/versemark/actions/workflows/codeql.yml/badge.svg" alt="codeql"></a>
  <img src="https://img.shields.io/badge/go-1.25-1d1b1a" alt="Go 1.25">
  <img src="https://img.shields.io/badge/license-MIT-1d1b1a" alt="MIT license">
</p>

versemark reads the commits of a git repository and tells which version comes
next and why. It writes release notes, keeps the changelog without touching
what you wrote by hand, and checks commit messages against
[Conventional Commits](https://www.conventionalcommits.org/).

It also looks back: a release that added a feature but only raised the patch
number is pointed out, together with the number that would have fitted.

It is one binary without dependencies. It reads the `.git` folder itself, so
git does not have to be installed, and it never writes there.

![The next release: its number, a staircase of versions and the notes, with commits numbered in the margin](docs/screenshots/next.png)

## Try it

```sh
go install github.com/betulaydurmuss/versemark/cmd/versemark@latest
versemark serve -demo
```

or take a binary from the [releases](https://github.com/betulaydurmuss/versemark/releases).
The panel opens on <http://127.0.0.1:8774> with the made-up history of a tea
shop. In a repository of your own:

```
$ versemark next
WHAT     VALUE
next     v2.0.0
after    v1.2.1
raises   major
because  4fa63b6 breaks something
```

## Commands

| Command | What it does |
| --- | --- |
| `versemark next` | the next version and the reason; `-tag` prints only the tag, `-pre beta` aims at a pre-release |
| `versemark notes` | the notes of the next release, or of one that is out with `-release v1.2.0` |
| `versemark changelog` | the changelog with missing releases added; `-write` changes the file, `-release` adds the next one |
| `versemark releases` | all releases and whether their numbers fit; `-strict` exits 1 when one is too small |
| `versemark check` | remarks on commits since the last release; `-all` for every commit, `-message FILE` for one message |
| `versemark rules` | the rules `check` goes by |
| `versemark init` | writes the settings to `.versemark.json` |
| `versemark serve` | the panel |
| `versemark demo -dir DIR` | a made-up repository to try things on |

Each takes a folder inside the repository, or uses the current one. Most
write a table, `-format markdown` or `-format json`.

### Release

```sh
tag=$(versemark next -tag) || exit 0      # nothing to release
versemark changelog -write -release
git commit -am "chore: release $tag"
git tag "$tag"
```

### Check messages as they are written

Put this into `.git/hooks/commit-msg` and make it executable:

```sh
#!/bin/sh
exec versemark check -message "$1"
```

In CI, `versemark check` exits 1 when a commit since the last release would
make the version or the changelog come out wrong. Fetch the whole history
there (`fetch-depth: 0`); versemark warns when a clone is shallow.

## How the version is found

- Commits belong to the lowest version whose tag reaches them. The rest is not
  released yet.
- `feat` raises the minor number, `fix`, `perf` and `revert` the patch, and a `!` or a
  `BREAKING CHANGE:` footer the major. Before 1.0.0 a breaking change raises
  the minor number.
- A commit that was reverted before the release counts for nothing, and neither
  does its revert. A reverted revert brings it back. The hash has to be in the
  message, as `git revert` writes it, or in a `Refs:` line.
- Merges count for nothing themselves, unless they are marked as breaking.
- Pre-releases count up (`v2.0.0-beta.1`, `beta.2`), and move on when a later
  commit asks for more. Their changes are part of the final release.

## The changelog

Only releases that are missing are added, each in its place. Everything else
stays as it is, down to the line ends. Notes under an `Unreleased` heading
move to the top of the new release. Links to commits, issues and comparisons
follow the remote called origin, for GitHub, GitLab and servers with the same
paths.

![The changelog page marks what would be new in the margin](docs/screenshots/changelog.png)

## Settings

Without a file the usual types hold. `versemark init` writes
`.versemark.json` with all of them; what you leave out keeps its default.

```json
{
  "prefix": "v",
  "zeroMajor": "minor",
  "scopes": ["menu", "orders", "kettle"],
  "maxHeader": 72,
  "types": [
    {"name": "feat", "section": "Added", "bump": "minor"},
    {"name": "fix", "section": "Fixed", "bump": "patch"},
    {"name": "docs", "bump": "none"}
  ]
}
```

| Setting | Default | |
| --- | --- | --- |
| `prefix` | `"v"` | what tags have before the version; other tags are not looked at |
| `first` | `"0.1.0"` | the version of the first release |
| `zeroMajor` | `"minor"` | what a breaking change raises before 1.0.0 |
| `types` | the usual eleven | a type without a `section` stays out of the notes |
| `scopes` | any | scopes that are allowed |
| `maxHeader` | `72` | letters in the first line |
| `repository` | from origin | address for links |
| `changelog` | `"CHANGELOG.md"` | the file |

## The panel

| | |
| --- | --- |
| ![Releases as a staircase and as a list of chapters](docs/screenshots/releases.png) | ![A message with remarks and a better first line](docs/screenshots/message.png) |
| ![Commits with remarks, opened](docs/screenshots/commits.png) | ![Rules with examples](docs/screenshots/rules.png) |

Releases are chapters and commits are verses, so `10:9` is the ninth commit of
the tenth release. The page follows new commits and tags by itself. It only
reads; the changelog is written from the command line.

`versemark serve` listens on loopback. Any other address needs `-listen-any` and
a token (`-token` or `VERSEMARK_TOKEN`). `deploy/docker-compose.yml` runs it in a
container over a read-only mount.

## Limits

- Repositories that use SHA-256 or keep refs in a reftable are refused.
- One version for the whole repository; there is no notion of packages in a
  monorepo beyond choosing a `prefix`.
- `-max-commits` (100000) stops at longer histories.

How it is built: [docs/architecture.md](docs/architecture.md).

## License

[MIT](LICENSE)
