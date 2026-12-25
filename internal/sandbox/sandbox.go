// Package sandbox owns a single disposable PostgreSQL instance per lease.
package sandbox

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Pin the image index, including the toolchain that interprets the archive.
const Image = "postgres:17-bookworm@sha256:b05ed042e6779f57c6a9b67eb475035c254a7ac8b6dfb1280491aa5bd83da3b8"
const Label = "io.revault.drill"

//go:embed start.sh
var startScript string

//go:embed bootstrap.sql
var bootstrap string

var validID = regexp.MustCompile("^[0-9a-f]{64}$")
var ErrDependency = errors.New("required Docker CLI, Linux engine or pinned PostgreSQL image unavailable")
var ErrCleanup = errors.New("could not confirm container removal")

type Instance struct {
	Token     string
	id        string
	endpoint  string
	attempted bool
	uncertain bool
}

func New() *Instance {
	var b [16]byte
	rand.Read(b[:])
	return &Instance{Token: hex.EncodeToString(b[:])}
}

// No shell is used on the host. Never forward diagnostics from untrusted
// archives, which may contain statements, row data or terminal escape codes.
func command(ctx context.Context, input io.Reader, output io.Writer, args ...string) error {
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdin, cmd.Stdout = input, output
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("docker %s: %w", args[0], err)
	}
	return nil
}

func localEndpoint(endpoint string) bool {
	return strings.HasPrefix(endpoint, "unix:///") || strings.HasPrefix(endpoint, "npipe:////./pipe/")
}

func (s *Instance) docker(ctx context.Context, input io.Reader, output io.Writer, args ...string) error {
	return command(ctx, input, output, append([]string{"--host", s.endpoint}, args...)...)
}

func (s *Instance) Start(ctx context.Context, missingImage bool) error {
	// Pin the local endpoint for cleanup even if the active context changes.
	var endpoint bytes.Buffer
	if err := command(ctx, nil, &endpoint, "context", "inspect", "--format", "{{.Endpoints.docker.Host}}"); err != nil {
		return ErrDependency
	}
	s.endpoint = strings.TrimSpace(endpoint.String())
	if !localEndpoint(s.endpoint) {
		return ErrDependency
	}
	image := Image
	if missingImage {
		image = "revault-missing-" + s.Token + ":absent"
	}
	if err := s.docker(ctx, nil, nil, "image", "inspect", "--format", "{{.Id}}", image); err != nil {
		return ErrDependency
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// The daemon can commit a create after the client exits. Allow the
	// request to settle before reconciling its label, even on cancellation.
	createCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	var out bytes.Buffer
	s.attempted = true
	err := s.docker(createCtx, nil, &out, "create", "--pull=never", "--network=none",
		"--label", Label+"="+s.Token, "--name", "revault-"+s.Token,
		"--user=postgres", "--cap-drop=ALL", "--security-opt=no-new-privileges",
		"--pids-limit=128", "--memory=4g", "--cpus=2", "--read-only", "--log-driver=none",
		"--tmpfs=/var/lib/postgresql/data:rw,nosuid,nodev,noexec,size=3g,uid=999,gid=999,mode=0700",
		"--tmpfs=/var/run/postgresql:rw,nosuid,nodev,noexec,size=1m,uid=999,gid=999,mode=0700",
		"--tmpfs=/tmp:rw,nosuid,nodev,noexec,size=32m,uid=999,gid=999,mode=0700",
		"--env=PGPASSFILE=/tmp/pgpass", "--entrypoint=/bin/sh", image, "-ec", startScript)
	if err != nil {
		s.uncertain = createCtx.Err() != nil
		return err
	}
	s.id = strings.TrimSpace(out.String())
	if !validID.MatchString(s.id) {
		s.uncertain = true
		return errors.New("invalid container ID")
	}
	if err = s.docker(ctx, nil, nil, "start", s.id); err != nil {
		return err
	}
	// Probe the final server, not a transient entrypoint initialization server.
	const ready = "until pg_isready -q -U postgres -d postgres; do sleep 0.1; done"
	if err = s.run(ctx, nil, nil, "sh", "-ec", ready); err != nil {
		return err
	}
	return s.psql(ctx, "postgres", "postgres", bootstrap, nil)
}

// Close has a fresh deadline even if verification was cancelled. A create
// command may have reached Docker without returning its ID to the caller.
func (s *Instance) Close() error {
	if !s.attempted {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var id string
	for attempt := 0; attempt < 3; attempt++ {
		var ids bytes.Buffer
		if err := s.docker(ctx, nil, &ids, "ps", "--all", "--quiet", "--no-trunc", "--filter", "label="+Label+"="+s.Token); err == nil {
			id = strings.TrimSpace(ids.String())
			if id != "" {
				break
			}
			if !s.uncertain {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ErrCleanup
		case <-time.After(250 * time.Millisecond):
		}
	}
	if !validID.MatchString(id) || (validID.MatchString(s.id) && id != s.id) {
		return ErrCleanup
	}
	if err := s.docker(ctx, nil, nil, "rm", "--force", "--volumes", id); err != nil {
		return ErrCleanup
	}
	return nil
}

func (s *Instance) run(ctx context.Context, in io.Reader, out io.Writer, args ...string) error {
	return s.docker(ctx, in, out, append([]string{"exec", "-i", s.id}, args...)...)
}

func (s *Instance) psql(ctx context.Context, role, db, sql string, out io.Writer) error {
	return s.run(ctx, strings.NewReader(sql), out, "psql", "-X", "-qAt", "-w", "-v", "ON_ERROR_STOP=1", "-U", role, "-d", db)
}

func (s *Instance) Seed(ctx context.Context, sql string) error {
	return s.psql(ctx, "rv_loader", "drill", sql, nil)
}

func (s *Instance) Dump(ctx context.Context, out io.Writer) error {
	return s.run(ctx, nil, out, "pg_dump", "-w", "-U", "rv_loader", "-Fc", "-d", "drill")
}

func (s *Instance) Restore(ctx context.Context, in io.Reader) error {
	return s.run(ctx, in, nil, "pg_restore", "-w", "-U", "rv_loader", "-d", "drill", "--format=custom",
		"--no-owner", "--no-acl", "--no-tablespaces", "--single-transaction", "--exit-on-error")
}

type boundedBuffer struct{ buf bytes.Buffer }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > 1<<20 {
		return 0, errors.New("validation output exceeded 1 MiB")
	}
	return b.buf.Write(p)
}

func (s *Instance) Validate(ctx context.Context, sql string) (string, error) {
	var out boundedBuffer
	err := s.psql(ctx, "rv_reader", "drill", sql, &out)
	return out.buf.String(), err
}
