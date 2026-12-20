package hostrunnerstartup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func opened(t *testing.T, f *os.File, err error) *os.File {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func pipeline(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	return opened(t, r, err), opened(t, w, err)
}

func root(t *testing.T, dir string, size int64, mode os.FileMode, linked bool) *os.File {
	t.Helper()
	f, err := os.CreateTemp(dir, "image")
	opened(t, f, err)
	if err = f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	if err = f.Chmod(mode); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := os.Open(f.Name())
	opened(t, r, err)
	if !linked {
		if err = os.Remove(f.Name()); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func build(t *testing.T, dir, variant string) string {
	t.Helper()
	out := filepath.Join(dir, variant)
	cmd := exec.CommandContext(t.Context(), "/usr/bin/clang", "-std=c17", "-Wall", "-Wextra", "-Werror", "-I", dir, "-D"+variant, "native/startup.c", "native/probe.c", "-o", out) //nolint:gosec // Fixed repository sources and disposable test paths.
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	return out
}

func TestStructuralOnly(t *testing.T) {
	dir := t.TempDir()
	n, err := os.Open(os.DevNull)
	const size = 134217728
	slots := []*os.File{opened(t, n, err), nil, nil, nil, root(t, dir, size, 0400, false), nil, nil, nil}
	var drains []*os.File
	var inputs []*os.File
	for _, i := range []int{1, 2, 7} {
		r, w := pipeline(t)
		slots[i] = w
		drains = append(drains, r)
	}
	for _, i := range []int{3, 5, 6} {
		r, w := pipeline(t)
		slots[i] = r
		if _, err := w.Write([]byte{42}); err != nil {
			t.Fatal(err)
		}
		inputs = append(inputs, r)
	}
	// Hold both ends throughout. Never derive the expected record in the child.
	var header strings.Builder
	header.WriteString("static const struct inventory record = {{\n")
	for _, f := range slots {
		fd := int(f.Fd())
		var s unix.Stat_t
		if err := unix.Fstat(fd, &s); err != nil {
			t.Fatal(err)
		}
		flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&header, "{%d,%dULL,%d,%d,%d,true},\n", s.Dev, s.Ino, s.Rdev, s.Mode&unix.S_IFMT, flags&unix.O_ACCMODE)
	}
	header.WriteString("}};\n")
	if err = os.WriteFile(filepath.Join(dir, "record.h"), []byte(header.String()), 0600); err != nil {
		t.Fatal(err)
	}
	normal, diagnostic, unit := build(t, dir, "NORMAL"), build(t, dir, "REASONS"), build(t, dir, "UNIT")
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	unix.CloseOnExec(pair[0])
	unix.CloseOnExec(pair[1])
	sock := opened(t, os.NewFile(uintptr(pair[0]), "socket"), nil)
	peer := opened(t, os.NewFile(uintptr(pair[1]), "peer"), nil)
	drains = append(drains, peer)
	r, w := pipeline(t)
	drains = append(drains, r)
	file, err := os.CreateTemp(dir, "output")
	opened(t, file, err)
	type test struct {
		name        string
		code        int
		slot        int
		replacement *os.File
		env         string
	}
	cases := []test{
		{"exact", 1, -1, nil, ""}, {"argv0", 2, -1, nil, ""}, {"argument", 2, -1, nil, ""},
		{"dyld", 3, -1, nil, "DYLD_CAPSULE_TEST=1"}, {"encoding", 3, -1, nil, "__CF_USER_TEXT_ENCODING=untrusted"}, {"other", 3, -1, nil, "HOME=/tmp"},
		{"cwd", 4, -1, nil, ""}, {"missing", 5, 7, nil, ""},
		{"stdin", 6, 0, r, ""}, {"stdout", 6, 1, file, ""}, {"stderr", 6, 2, sock, ""},
		{"control socket", 6, 3, sock, ""}, {"root pipe", 6, 4, r, ""}, {"source file", 6, 5, slots[4], ""},
		{"input socket", 6, 6, sock, ""}, {"completion file", 6, 7, file, ""},
		{"reader", 7, 1, r, ""}, {"writer", 7, 5, w, ""},
		{"alias outputs", 9, 2, slots[1], ""}, {"alias inputs", 9, 6, slots[5], ""},
		{"short", 10, 4, root(t, dir, 1, 0400, false), ""}, {"linked", 10, 4, root(t, dir, size, 0400, true), ""},
		{"permissions", 10, 4, root(t, dir, size, 0600, false), ""},
		{"root replacement", 11, 4, root(t, dir, size, 0400, false), ""}, {"substitute", 11, 3, r, ""}, {"substitute output", 11, 7, w, ""},
		{"extra duplicate", 12, 8, slots[1], ""}, {"extra pipe", 12, 8, w, ""}, {"extra socket", 12, 8, sock, ""}, {"extra file", 12, 8, file, ""}, {"high", 12, 128, file, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := append([]*os.File{}, slots...)
			if tc.slot >= 0 {
				for len(files) <= tc.slot {
					files = append(files, nil)
				}
				files[tc.slot] = tc.replacement
			}
			variants := map[string]int{normal: 125, diagnostic: tc.code}
			if tc.name == "exact" {
				variants[normal] = 0
				variants[unit] = 0
			}
			for binary, want := range variants {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, binary) //nolint:gosec // Only the test probes compiled above.
				cmd.Args = []string{"capsule-host-runner"}
				cmd.Dir = "/"
				cmd.Env = []string{}
				if tc.env != "" {
					cmd.Env = []string{tc.env}
				}
				switch tc.name {
				case "argv0":
					cmd.Args[0] = "other"
				case "argument":
					cmd.Args = append(cmd.Args, "--help")
				case "cwd":
					cmd.Dir = dir
				}
				cmd.Stdin, cmd.Stdout, cmd.Stderr = files[0], files[1], files[2]
				cmd.ExtraFiles = files[3:]
				err := cmd.Run()
				var exit *exec.ExitError
				if err != nil && !errors.As(err, &exit) {
					t.Fatal(err)
				}
				if got := cmd.ProcessState.ExitCode(); got != want {
					t.Errorf("%s got %d want %d", filepath.Base(binary), got, want)
				}
			}
		})
	}
	for _, f := range inputs {
		fd := int(f.Fd())
		if err := unix.SetNonblock(fd, true); err != nil {
			t.Fatal(err)
		}
		var canary [1]byte
		if n, err := unix.Read(fd, canary[:]); err != nil || n != 1 || canary[0] != 42 {
			t.Error("input consumed")
		}
	}
	if off, err := slots[4].Seek(0, 1); err != nil || off != 0 {
		t.Error("root offset changed")
	}
	for _, f := range drains {
		fd := int(f.Fd())
		if err := unix.SetNonblock(fd, true); err != nil {
			t.Fatal(err)
		}
		if _, err := unix.Read(fd, make([]byte, 1)); !errors.Is(err, unix.EAGAIN) {
			t.Errorf("unexpected output: %v", err)
		}
	}
	if info, err := file.Stat(); err != nil || info.Size() != 0 {
		t.Error("file changed")
	}
}
