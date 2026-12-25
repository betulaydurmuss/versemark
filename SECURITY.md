# Security policy

## Reporting

Please report problems in private through
[GitHub security advisories](https://github.com/betulaydurmuss/versemark/security/advisories/new).
You will get an answer within a week. The newest release is supported.

## What it touches

- versemark runs no other program, not even git, so hooks, filters and settings
  of a repository are never executed.
- It opens no connection of its own.
- It never writes to `.git`, except in the new folder that `demo` makes.
  `changelog -write` writes the changelog and `init` the settings; the name of the
  changelog cannot hold a folder, and a link in its place is refused.

## Repositories are untrusted

- Objects, deltas and the number of commits are limited, so that a crafted
  repository cannot fill memory or run forever.
- `.git` files and `objects/info/alternates` may point to other folders, as they
  do for git. Only objects and refs are read from there.
- Text from commits is escaped in Markdown, and control characters are taken out
  of tables. Look over the notes before you publish them all the same: they say
  what the commits say.
- A name and password in the address of the remote are never shown or written.

## The panel

- It listens on 127.0.0.1:8774 by default. Any other address needs `-listen-any`
  and a token (`-token` or `VERSEMARK_TOKEN`), which is compared in constant
  time.
- Without a token, requests are only answered under a loopback name, and
  requests from other sites are refused.
- It is served with a strict Content Security Policy: no inline script, no
  inline style, no outside origin. Text from commits is only ever shown as text.
- It never writes to disk. Mail addresses of authors are not read.
