// Package awscli runs the aws command for aws-login. Queries drop their
// stderr, as the shell script's 2>/dev/null did; the sign-in writes to the
// caller's terminal, where the person signing in reads the device code or
// the browser prompt.
package awscli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CLI runs aws from PATH. Stdin, Stdout and Stderr are what the sign-in
// inherits; Home is the home directory whose ~/.aws the probe links.
type CLI struct {
	Stdin          io.Reader
	Stdout, Stderr io.Writer
	Home           string
}

// query runs aws and returns its trimmed stdout; stderr is discarded.
func (CLI) query(ctx context.Context, args ...string) (string, error) {
	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, "aws", args...)
	cmd.Stdout = &out
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

// Profiles lists the profiles in the AWS config. A failed listing is an
// empty list, which no profile name matches.
func (c CLI) Profiles(ctx context.Context) []string {
	out, err := c.query(ctx, "configure", "list-profiles")
	if err != nil || out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}

// SSOSession is the profile's sso_session, or "" for a profile without one.
func (c CLI) SSOSession(ctx context.Context, profile string) string {
	out, err := c.query(ctx, "configure", "get", "sso_session", "--profile", profile)
	if err != nil {
		return ""
	}
	return out
}

// ErrUnreachable: aws could not reach AWS, so whether the sign-in works is
// unknown.
var ErrUnreachable = errors.New("could not reach AWS")

// Identity is the ARN the profile's credentials resolve to, "" when they do
// not resolve, or ErrUnreachable when aws could not reach an endpoint. It
// asks as a process with no cached credentials does, such as OpenTofu or an
// SDK: aws runs with HOME at a temporary directory whose .aws links every
// entry of ~/.aws except cli/, where the CLI caches role credentials. Those
// outlive the sign-in by up to 12 hours, so asking through them would report
// a sign-in that has ended as working. The SSO token cache stays linked: the
// call renews the hourly token from the sign-in, and the renewal lands where
// every other caller reads it.
func (c CLI) Identity(ctx context.Context, profile string) (string, error) {
	home, err := c.probeHome()
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(home)
	var out, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "aws", "sts", "get-caller-identity", "--profile", profile, "--output", "text", "--query", "Arn")
	cmd.Env = append(os.Environ(), "HOME="+home)
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if cmd.Run() != nil {
		// botocore's connection and timeout errors all name the endpoint URL;
		// an ended sign-in or a missing profile does not.
		if strings.Contains(stderr.String(), "endpoint URL") {
			return "", ErrUnreachable
		}
		return "", nil
	}
	return strings.TrimSpace(out.String()), nil
}

// probeHome makes the temporary home Identity runs aws in. The caller
// removes it; RemoveAll removes the links, not what they point to.
func (c CLI) probeHome() (string, error) {
	home, err := os.MkdirTemp("", "aws-login-probe-")
	if err != nil {
		return "", err
	}
	dot := filepath.Join(home, ".aws")
	if err := os.Mkdir(dot, 0o700); err != nil {
		os.RemoveAll(home)
		return "", err
	}
	entries, _ := os.ReadDir(filepath.Join(c.Home, ".aws")) // none: aws finds no config, as it would
	for _, e := range entries {
		if e.Name() == "cli" {
			continue
		}
		if err := os.Symlink(filepath.Join(c.Home, ".aws", e.Name()), filepath.Join(dot, e.Name())); err != nil {
			os.RemoveAll(home)
			return "", err
		}
	}
	return home, nil
}

func (c CLI) passthrough(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "aws", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = c.Stdin, c.Stdout, c.Stderr
	return cmd.Run()
}

// LoginArgs are the arguments of aws sso login for profile.
func LoginArgs(profile string, deviceCode, noBrowser bool) []string {
	args := []string{"sso", "login", "--profile", profile}
	if deviceCode {
		args = append(args, "--use-device-code")
	}
	if noBrowser {
		args = append(args, "--no-browser")
	}
	return args
}

// Login runs aws sso login with args from LoginArgs.
func (c CLI) Login(ctx context.Context, args []string) error { return c.passthrough(ctx, args...) }

// ExitCode is the status a failed command exited with, or -1 when it did not
// run or was killed.
func ExitCode(err error) int {
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		return ee.ExitCode()
	}
	return -1
}
