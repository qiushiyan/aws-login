// Package signin decides when aws-login signs in.
//
// Profiles that share an [sso-session] share one sign-in, so while it lives,
// every profile on it can get credentials. A profile that gets them is left
// alone; only a profile without them goes through aws sso login. Nothing is
// signed out first: a sign-out cannot restart the session's clock, which
// runs from the browser sign-in the CLI's sign-in was approved in, and it
// would throw away role credentials that keep working after the sign-in ends
// (docs/design.md).
package signin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/qiushiyan/aws-login/internal/awscli"
)

// Options is one run.
type Options struct {
	Profile    string
	DeviceCode bool // device-code flow; also chosen on the office minis
	NoBrowser  bool
	Home       string // holds .config/machine
}

// Run is a profile resolved against the AWS config.
type Run struct {
	Options
	aws     awscli.CLI
	out     io.Writer
	session string // the profile's sso_session, "" for a legacy profile
}

// UnknownProfileError: the profile is not in the AWS config. Nothing was
// signed in.
type UnknownProfileError struct {
	Profile string
	Known   []string
}

func (e *UnknownProfileError) Error() string {
	return fmt.Sprintf("no profile '%s' in ~/.aws/config; known profiles: %s", e.Profile, strings.Join(e.Known, ", "))
}

// ErrNoCredentials: --status found the profile without a working sign-in,
// and has said so.
var ErrNoCredentials = errors.New("no working sign-in")

// Open checks the profile against the AWS config before anything is signed
// in. out receives the report.
func Open(ctx context.Context, aws awscli.CLI, o Options, out io.Writer) (*Run, error) {
	known := aws.Profiles(ctx)
	if !slices.Contains(known, o.Profile) {
		return nil, &UnknownProfileError{Profile: o.Profile, Known: known}
	}
	return &Run{Options: o, aws: aws, out: out, session: aws.SSOSession(ctx, o.Profile)}, nil
}

func (r *Run) printf(format string, a ...any) { fmt.Fprintf(r.out, format, a...) }

// Status reports whether the profile's sign-in works without signing
// anything in. It returns ErrNoCredentials, after saying so, when it does
// not.
func (r *Run) Status(ctx context.Context) error {
	r.printf("profile:    %s", r.Profile)
	if r.session != "" {
		r.printf(" (sso-session %s)", r.session)
	}
	r.printf("\n")
	arn, err := r.aws.Identity(ctx, r.Profile)
	if err != nil {
		return fmt.Errorf("%w, so the sign-in was not checked; check this machine's network", err)
	}
	if arn == "" {
		r.printf("credentials: none — run: aws-login %s\n", r.Profile)
		return ErrNoCredentials
	}
	r.printf("identity:   %s\n", arn)
	return nil
}

// Login leaves a profile whose sign-in works alone, and otherwise signs in
// and verifies.
func (r *Run) Login(ctx context.Context) error {
	arn, err := r.aws.Identity(ctx, r.Profile)
	if err != nil {
		return unchecked(err)
	}
	if arn != "" {
		r.printf("already signed in; nothing to do")
		if r.session != "" {
			r.printf(" (every profile on sso-session %s shares this sign-in)", r.session)
		}
		r.printf("\nidentity:   %s\n", arn)
		return nil
	}

	args := awscli.LoginArgs(r.Profile, r.DeviceCode || onMini(r.Home), r.NoBrowser)
	r.printf("==> aws %s\n", strings.Join(args, " "))
	if err := r.aws.Login(ctx, args); err != nil {
		how := fmt.Sprintf("exit %d", awscli.ExitCode(err))
		if awscli.ExitCode(err) < 0 {
			how = err.Error()
		}
		return fmt.Errorf("login failed (%s); '%s' has no working sign-in until a login succeeds", how, r.Profile)
	}

	r.printf("==> aws sts get-caller-identity --profile %s (with no cached credentials)\n", r.Profile)
	arn, err = r.aws.Identity(ctx, r.Profile)
	if err != nil {
		return fmt.Errorf("signed in, but %w to verify it; run aws-login --status once the network is back", err)
	}
	if arn == "" {
		return fmt.Errorf("login reported success but '%s' cannot get credentials; check the profile's account and role in ~/.aws/config", r.Profile)
	}
	r.printf("identity:   %s\n", arn)
	return nil
}

// unchecked is the error for a check that could not run. Signing in would
// not help: the sign-in needs the same network.
func unchecked(err error) error {
	return fmt.Errorf("%w, so the sign-in was not checked and nothing was signed in; check this machine's network", err)
}

// onMini reports whether this is one of the office minis, whose localhost
// listener the laptop's browser cannot reach, so the device-code flow is the
// default there. ~/.config/machine holds mac, mini or mini2.
func onMini(home string) bool {
	data, err := os.ReadFile(filepath.Join(home, ".config", "machine"))
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(data)), "mini")
}
