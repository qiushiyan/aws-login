# Working on aws-login

Signs the AWS CLI in to planlab's IAM Identity Center session when the named
profile's sign-in no longer works. A person runs it at the terminal; the
laptop's Codex automation "Refresh planlab-prod AWS SSO" runs it every 8
hours. `docs/design.md` owns
the design; read it before changing behaviour.

- One maintainer's tool: commit on `main`, push at milestones, and keep
  changes proportional to demonstrated failures or requested features.
  Dependencies: the standard library, clikit and Kong.
- **Contracts other repositories depend on:** the exit codes, the
  `identity:` line and `--status` →
  the Codex automation's prompt on the laptop
  (`~/.codex/automations/refresh-planlab-prod-aws-sso/automation.toml`,
  untracked), described in `README.md` § Machines. Pinned by `TestCompat`
  (`cmd/aws-login/testdata/compat`). A change to one updates its consumers in
  the same pass.
- **Nothing is signed out.** A sign-out cannot restart the clock, which runs
  from the browser sign-in, and it throws away role credentials that work
  after the sign-in ends. Held by `TestCompat`, whose pins list each aws call
  in order and whose stub answers no `sso logout`.
- **The sign-in check reads no cached credentials.** `awscli.Identity` runs
  aws with a temporary `HOME` whose `.aws` leaves out `cli/`; a check through
  the role-credential cache reports an ended sign-in as working. Held by
  `TestCompat` (`cached-credentials-only`).
- **aws runs only through `internal/awscli`;** `internal/signin` owns when
  to sign in.
- Tests never touch live state: the real `aws` and its caches. Tests run a
  stub `aws` first on a PATH without the real one, under a temporary `HOME`.
- Ship: `make check`, then `make install`. Callers run `~/.local/bin/aws-login`
  and keep the old build until then; each other machine keeps its own until
  `twin sync aws-login`.
- The command line runs on clikit: how help renders and how argv errors read
  are clikit's (`~/dev/clikit`). Help, results and errors an agent reads
  follow `~/dotfiles/claude/.claude/skills/prompt-engineering/SKILL.md`;
  library questions go to `~/.agents/skills/find-docs/SKILL.md`.

Docs follow `~/dotfiles/docs/documentation-standards.md`, paths written from
the repository root.
