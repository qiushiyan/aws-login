# 2026-12-07: what ends a sign-in, and what a sign-out does

Why aws-login checks the sign-in without cached credentials and never signs
out (`docs/design.md`). Times are GMT; the mini is qiushi-mini-2.

## Observations

- **A sign-out does not end the browser sign-in.** The laptop automation ran
  `aws sso logout`, then `aws sso login`, every 8 hours. On 2026-12-05 13:29,
  2026-12-06 21:32 and 2026-12-07 05:31 the sign-in finished seconds after
  Arc opened, with the Mac locked and nothing clicked: the browser approved it
  on the sign-in it already held. Source: the automation's Codex thread on the
  laptop, `~/.codex/sessions/2026/09/25/rollout-2026-09-25T21-14-34-01a0da34-95b9-7932-8237-ffdea73af5aa.jsonl`.
- **A CLI sign-in ends with the browser sign-in it joined.** aws-login signed
  the mini out and in on 2026-11-29 at 16:27. Its renewals worked until
  2026-12-06 07:34 and failed by 13:52, under 7 days later, so it had joined
  a browser sign-in begun before 16:27. That day the laptop's automation
  needed a passkey at 13:27, 25 minutes before the mini's renewal failed.
- **Cached role credentials hide an ended sign-in.** On 2026-12-06 at 13:52
  OpenTofu failed with `refresh cached SSO token failed` while
  `aws sts get-caller-identity` answered from role credentials cached at 07:34
  (ProductionEngineer, 12 hours).
- **The session lasts days.** The mini's sign-in of 2026-12-06 14:19 still
  renewed on 2026-12-07 at 09:59, with no sign-in between. MAX-1437 records
  the setting: 8 hours until 2026-10-08, 7 days since, for every user of the
  instance.
- **botocore renews the token only when it fetches role credentials.** It
  loads the SSO token on a role-credential cache miss (`credentials.py`,
  `_get_cached_credentials` calling `SSOCredentialFetcher._get_credentials`)
  and renews it once inside 15 minutes of expiry or past it (`tokens.py`,
  `SSOTokenProvider._refresher`), AWS CLI 2.43.0.

## Not established

What ended the laptop's browser sign-ins on 2026-11-21 and 2026-11-22, when
the automation needed a passkey runs only 8 hours apart; the run log does
not say.
