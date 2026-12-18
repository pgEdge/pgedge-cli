package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/clitest"
	"github.com/spf13/cobra"
)

// copyTree copies every document gendocs reads into a temp directory
// laid out like the repository, and moves the test into it, so a test
// can corrupt a page without touching the committed one.
func copyTree(t *testing.T) string {
	t.Helper()
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	paths := make([]string, 0, 16)
	for _, tgt := range targets() {
		paths = append(paths, tgt.path)
	}
	for _, tgt := range pageTargets {
		paths = append(paths, tgt.path)
	}
	for _, p := range paths {
		raw, err := os.ReadFile(filepath.Join(repo, p)) //nolint:gosec // G304: paths come from gendocs' own target tables
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

// corrupt replaces old with new in path, failing if old is absent so a
// mutation that did not land cannot pass as "no drift found".
func corrupt(t *testing.T, path, old, replacement string) {
	t.Helper()
	raw, err := os.ReadFile(path) //nolint:gosec // G304: a fixture path in the test's temp tree
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("%s does not contain %q; the mutation would not land",
			path, old)
	}
	out := strings.Replace(string(raw), old, replacement, 1)
	if err := os.WriteFile(path, []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}
}

const (
	llmsPage  = "internal/starfleet/managed/llms/region.txt"
	llmsLine  = "**Usage:** `pgedge starfleet managed region <command>`"
	humanPage = "docs/reference/starfleet-managed.md"
	humanLine = "**Usage:** `pgedge starfleet managed backup <command>`"
)

// The committed tree is what `make docs-check` runs against in CI, so
// a clean copy of it must report no drift.
func TestCheckPassesOnTheCommittedTree(t *testing.T) {
	copyTree(t)
	if err := run(true, false); err != nil {
		t.Fatalf("check on the committed tree: %v", err)
	}
}

// Check mode reports drift in both kinds of page and writes nothing,
// and a rewrite then repairs both.
func TestCheckReportsDriftAndRewriteRepairsIt(t *testing.T) {
	copyTree(t)
	corrupt(t, llmsPage, llmsLine, "**Usage:** stale")
	corrupt(t, humanPage, humanLine, "**Usage:** stale")

	err := run(true, false)
	if err == nil {
		t.Fatal("check passed over two corrupted generated blocks")
	}
	for _, p := range []string{llmsPage, humanPage} {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("check error %q does not name %s", err, p)
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			t.Fatal(rerr)
		}
		if !strings.Contains(string(raw), "**Usage:** stale") {
			t.Errorf("check rewrote %s; it must only report", p)
		}
	}

	if err := run(false, false); err != nil {
		t.Fatalf("rewrite: %v", err)
	}
	if err := run(true, false); err != nil {
		t.Fatalf("check after the rewrite still reports drift: %v", err)
	}
}

// A page whose file is missing is an error, not a silent skip.
func TestRunFailsOnAMissingPage(t *testing.T) {
	dir := copyTree(t)
	if err := os.Remove(filepath.Join(dir, humanPage)); err != nil {
		t.Fatal(err)
	}
	if err := run(true, false); err == nil {
		t.Fatal("check passed with a reference page missing")
	}
}

// ownedBy gives a command to the LONGEST scope prefixing its path, so a
// sub-resource's page takes its commands from the module's index.
func TestOwnedByPicksTheLongestScope(t *testing.T) {
	root, err := clitest.FullTree()
	if err != nil {
		t.Fatal(err)
	}
	find := func(path ...string) *cobra.Command {
		c, _, ferr := root.Find(path)
		if ferr != nil {
			t.Fatal(ferr)
		}
		return c
	}
	list := find("starfleet", "managed", "database", "list")
	mcp := find("starfleet", "managed", "database", "mcp")
	all := []*cobra.Command{list, mcp}
	scopes := []string{"", "starfleet managed",
		"starfleet managed database", "starfleet managed database mcp"}

	got := ownedBy(all, scopes, "starfleet managed database")
	if len(got) != 1 || got[0] != list {
		t.Errorf("database scope owns %v, want only database list", got)
	}
	got = ownedBy(all, scopes, "starfleet managed database mcp")
	if len(got) != 1 || got[0] != mcp {
		t.Errorf("mcp scope owns %v, want only database mcp", got)
	}
	if got = ownedBy(all, scopes, "starfleet managed"); len(got) != 0 {
		t.Errorf("module scope owns %v, want nothing a longer scope "+
			"claims", got)
	}
}
