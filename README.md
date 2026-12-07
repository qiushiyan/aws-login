# aws-login

Signs the AWS CLI in to an IAM Identity Center session when the profile's
sign-in no longer works, and otherwise leaves it alone. Every profile on one
`[sso-session]` shares its sign-in, so signing in to a second account never
signs the first one out.

```bash
aws-login                     # planlab-prod, signed in only if its sign-in no longer works
aws-login planlab-personal    # any profile in ~/.aws/config
aws-login --status            # identity; exit 1 when the sign-in no longer works
```

`aws-login --help` is the full reference. `make install` puts the binary in
`~/.local/bin`, and twin builds it on every machine (`twin tools install
aws-login`). `docs/design.md` is for changing the tool: the clocks a sign-in
runs on, why it never signs out, and the behaviour callers rely on.

## Signing in

- **Expect a real sign-in about once a week.** A CLI sign-in ends with the
  browser sign-in it was approved in, 7 days after the passkey for planlab;
  until then the CLI renews its hourly token on its own. While the browser is
  signed in, a sign-in asks only for "Allow access", or nothing.
- **Machines approved in one browser end together.** The minis' device codes
  are usually approved in the laptop's browser, so the week runs out for both
  at once. To start a new week early, sign out of the access portal in that
  browser, then run `aws-login` on each machine.
- **Exit 1 is for a person.** Either the sign-in failed or this machine could
  not reach AWS, and the error line says which; an agent escalates rather
  than retries.
- **Each machine signs in on its own.** Refresh tokens rotate, so two
  machines cannot share a token cache.

## Machines

- **Laptop:** the browser flow opens Arc, which redirects to a listener on
  localhost. The Codex Desktop automation "Refresh planlab-prod AWS SSO"
  (`~/.codex/automations/refresh-planlab-prod-aws-sso/`, untracked) runs
  every 8 hours: `aws-login --status`, then `aws-login` when the sign-in has
  ended, driving 1Password and the "Allow access" button by computer use. A
  locked Mac stops it at the browser, and it reports that.
- **The office minis:** `aws-login` uses the device-code flow there, since
  the laptop's browser cannot reach their localhost. Over SSH, dotfiles sets
  `BROWSER=browser-clip`, which sends the URL to the laptop's clipboard;
  paste it in any browser and approve.

## When the sign-in ends

`aws-login` cannot see when the browser sign-in began. The access portal
lists your active sessions with their start times (IAM Identity Center user
guide, "Viewing and ending your active session"); the sign-in ends 7 days
after its start.

## Console links

`sso_start_url` in `~/.aws/config` is the Identity Center issuer URL
(`https://identitycenter.amazonaws.com/ssoins-7223ebd098f80c49`). The CLI
accepts it, but a browser gets 404 there. The access portal is
`https://ssoins-7223ebd098f80c49.portal.us-east-1.app.aws/`, and a link that
signs in to an account and role and then opens a console page is

```
<portal>/#/console?account_id=<id>&role_name=<role>&destination=<url-encoded console URL>
```

Account ids and role names are the profiles' `sso_account_id` and
`sso_role_name`. The Health API (`aws health describe-events`) answers
`SubscriptionRequiredException` on these accounts, which have no Business or
Enterprise support, so open issues are read in the console.
