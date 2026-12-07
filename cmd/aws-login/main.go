// aws-login signs the AWS CLI in to planlab's IAM Identity Center session
// when the named profile's sign-in no longer works, and otherwise leaves it
// alone.
package main

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/alecthomas/kong"
	"github.com/qiushiyan/clikit"

	"github.com/qiushiyan/aws-login/internal/awscli"
	"github.com/qiushiyan/aws-login/internal/signin"
)

type CLI struct {
	Profile string `arg:"" optional:"" default:"planlab-prod" help:"Profile from ~/.aws/config to sign in, or to report with --status."`

	Status bool `help:"Report whether the profile's sign-in works, without signing in. Exits 1 when it does not."`

	UseDeviceCode bool `help:"Sign in with a code entered in any browser instead of a browser redirect to this machine. Always on for the office minis, whose localhost the laptop's browser cannot reach."`
	NoBrowser     bool `help:"Print the sign-in URL instead of opening a browser."`
}

func (CLI) Help() string {
	return `
All planlab profiles share one Identity Center sign-in (the [sso-session
planlab] block in ~/.aws/config): while it lives, every profile on it can
get credentials, and the AWS CLI renews its hourly token on its own.

A sign-in lasts as long as the browser sign-in it was approved in, which
planlab's Identity Center ends 7 days after you enter your passkey; the
organisation sets that length. Signing the CLI out and in again does not
restart it while the browser is still signed in; the new sign-in joins the
browser's and ends with it. Role credentials a profile already holds keep
working for up to 12 hours after the sign-in ends, so a command that only
reads them can succeed while the sign-in is over.

aws-login checks the sign-in itself: it runs aws sts get-caller-identity as
a process with no cached credentials would, which needs the sign-in to
renew. If that works, nothing happens. If not, it runs aws sso login, which
asks only for "Allow access" while the browser is signed in and for the
full sign-in, passkey included, once the week is up; then it checks again.

Exit 1 means a person has to sign in, or this machine could not reach AWS
and nothing was checked; the error line says which. Retrying a failed
sign-in without a person only repeats the prompt. A run that signed in or
found the sign-in working prints an identity: line.`
}

func (CLI) HelpSections() []clikit.Section {
	return []clikit.Section{
		{Title: "Files", Body: `
~/.config/machine
    mac, mini or mini2. A value starting with mini turns on
    --use-device-code.`},
		{Title: "Examples", Body: `
aws-login                      planlab-prod, signing in only if its sign-in no longer works
aws-login planlab-personal     another account on the same sign-in
aws-login --status             identity; exit 1 when the sign-in no longer works`},
	}
}

func (c *CLI) Run(ctx *kong.Context, stdin io.Reader) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	bg := context.Background()
	aws := awscli.CLI{Stdin: stdin, Stdout: ctx.Stdout, Stderr: ctx.Stderr, Home: home}
	run, err := signin.Open(bg, aws, signin.Options{
		Profile:    c.Profile,
		DeviceCode: c.UseDeviceCode,
		NoBrowser:  c.NoBrowser,
		Home:       home,
	}, ctx.Stdout)
	if err != nil {
		return err
	}
	if c.Status {
		return run.Status(bg)
	}
	return run.Login(bg)
}

var app = clikit.App{
	Name:        "aws-login",
	Description: "aws-login signs the AWS CLI in to an IAM Identity Center session when the profile's sign-in no longer works.",
	New:         func() any { return &CLI{} },
	ExitCodes: map[int]string{
		1: "the sign-in or its verification failed, --status found no working sign-in, or AWS could not be reached",
		2: "bad arguments, or a profile not in ~/.aws/config; nothing was signed in",
	},
	Outcome: func(err error) error {
		if _, ok := errors.AsType[*signin.UnknownProfileError](err); ok {
			return clikit.Usage(err)
		}
		if errors.Is(err, signin.ErrNoCredentials) {
			return clikit.Exit(1)
		}
		return err
	},
}

func main() { os.Exit(app.Run(os.Args[1:])) }
