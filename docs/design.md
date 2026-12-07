# aws-login's design

## Four clocks, and which one a sign-in resets

- **Access token** (`~/.aws/sso/cache/<hash>.json`, `expiresAt`): one hour.
  The CLI renews it on its own with the cached `refreshToken` the next time
  a call needs it, which is why the file's `expiresAt` is about an hour
  ahead of its last write and says nothing about when the sign-in ends.
- **Browser sign-in** (AWS calls it the user interactive session): what you
  start by entering your passkey in the access portal. 8 hours by default,
  15 minutes to 90 days at the admin's choice; planlab's is 7 days since
  2026-10-08, set by Max on MAX-1437 for every user of the instance. This is
  the clock that forces a sign-in.
- **The CLI's sign-in** (the refresh token): approved in a browser, and
  bound to that browser's sign-in. "If you already have an active session,
  the existing session is reused and expires when the existing session
  expires" (AWS CLI user guide, `cli-configure-sso-concepts`). Renewals work
  until the browser sign-in ends; then the next renewal fails, for every
  profile on the `sso-session` and every machine whose sign-in was approved
  in that browser at once.
- **Role credentials** (`~/.aws/cli/cache/`, from the permission set):
  issued per profile, up to 12 hours, and they keep working after the
  sign-in ends. A tool that reads them, such as `aws` itself, keeps
  answering; a tool that resolves credentials afresh, such as OpenTofu or an
  SDK, needs the renewal and fails.

`aws sso logout` does not end the browser sign-in. The aws-login of
2026-09 signed out before every sign-in to restart the clock, and three
observations say it never did: the laptop automation's sign-ins after a
sign-out finished with the Mac locked and nothing clicked, so the browser
approved them on its existing sign-in; the mini's sign-in of 2026-11-29
16:27, made right after a sign-out, ended on 2026-12-06 between 07:34 and
13:52, under 7 days later; and that day the laptop's browser needed a
passkey at 13:27, 25 minutes before the mini's renewal failed. To start a new week early, sign out of the access
portal in the browser, then sign each machine in again.

## The decision it makes

A run asks one question first: does the profile's sign-in work? If so, it
reports the identity and signs nothing in. If not, it runs `aws sso login`
and asks again. Nothing is signed out: a sign-out cannot restart the clock,
and it would throw away role credentials that still work for whatever is
running on them.

The question is asked as a process with no cached credentials would ask it:
`aws sts get-caller-identity` with `HOME` at a temporary directory whose
`.aws` links every entry of `~/.aws` except `cli/`. Without the role
credentials the CLI has to fetch new ones, which needs the access token,
which needs a renewal once it is an hour old. Asking through the cache is
how the 2026-09 check reported a sign-in that had ended as working
(2026-12-06: OpenTofu failed while `aws` answered). The SSO token cache
stays linked, so a renewal the check makes lands where every caller reads
it. The answer can be up to an hour late: an access token issued before the
sign-in ended works until its own hour is up. When `aws` cannot reach an
endpoint (botocore's connection and timeout errors name the endpoint URL),
the answer is unknown: the run stops with exit 1 and signs nothing in, since
a sign-in needs the same network.

`internal/signin` owns that decision. `internal/awscli` is the only code
that runs `aws`, and owns the temporary home. `cmd/aws-login` translates
flags.

## Contracts

The laptop's Codex automation (`README.md` § Machines says what it runs)
reads the exit code and the `identity:` line. `TestCompat` pins stdout,
stderr, the exit code and every aws call in order for each case; its stub
answers `sts` from cached role credentials as the real CLI does, so a check
that read them would fail `cached-credentials-only`.

The command line runs on clikit: how help renders, how an argv error reads
and which errors are usage errors belong to clikit. A change there is a
clikit release plus a `go.mod` bump, reviewed through the help pages
(`make golden`).

## History

The tool replaced `~/dotfiles/scripts/.local/bin/aws-login` (last at
dotfiles 230e206d), and `testdata/compat` was first recorded from that
script. The 2026-12-07 change removed the sign-out, `--renew`,
`--session-hours`, `AWS_LOGIN_SESSION_HOURS` and the sign-in stamp under
`~/.local/state/aws-login`, none of which could do what it promised, and
re-recorded every case. A stamp left on disk is no longer read.
