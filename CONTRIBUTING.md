# Contributing

Thank you for wanting to help.

- Keep to the standard library; versemark has no dependencies and should stay
  that way.
- Run `gofmt`, `make lint` and `make test` before sending a change. The tests of
  `internal/repo` use git where it is installed.
- A new rule needs an entry in `internal/lint/rules.go`. Its examples are its test
  and its documentation: the bad one has to raise this rule and nothing else.
- versemark never runs git and never writes to a repository. Changes that would
  are not taken.
- Names and addresses in code, tests and documents are made up or come from the
  documentation ranges, such as `.example` and 192.0.2.0/24.

Commits follow [Conventional Commits](https://www.conventionalcommits.org/);
`versemark check` tells whether they do.
