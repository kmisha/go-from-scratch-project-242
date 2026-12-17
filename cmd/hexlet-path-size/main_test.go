package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	for name, n := range map[string]int{"file": 1536, ".dot": 1, "sub/file": 2, ".hidden/file": 4, "sub/.dot": 8} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, make([]byte, n), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "sub", "loop")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		flags      []string
		path, size string
	}{
		{nil, dir, "1536B"},
		{[]string{"-a"}, dir, "1537B"},
		{[]string{"-r"}, dir, "1538B"},
		{[]string{"--recursive", "--all"}, dir, "1551B"},
		{[]string{"-H"}, dir, "1.5KB"},
		{[]string{"--human"}, filepath.Join(dir, "file"), "1.5KB"},
		{[]string{"-r", "-a", "-H"}, dir, "1.5KB"},
	} {
		var out, stderr bytes.Buffer
		code := run(append(tc.flags, tc.path), &out, &stderr)
		if code != 0 || out.String() != tc.size+"\t"+tc.path+"\n" {
			t.Errorf("%v: %d %q %s", tc, code, out.String(), stderr.String())
		}
	}
	for _, args := range [][]string{nil, {dir, dir}, {"--invalid"}, {filepath.Join(dir, "missing")}} {
		var out, stderr bytes.Buffer
		if run(args, &out, &stderr) == 0 || stderr.Len() == 0 || out.Len() != 0 {
			t.Errorf("expected error for %v", args)
		}
	}
}
