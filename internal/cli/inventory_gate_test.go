package cli_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexverify/eyebrow/internal/cli"
)

// inventoryProject is a scanned project whose policy allows wording drift but
// fails any artifact that appears or disappears.
func inventoryProject(t *testing.T) (dir, lock, pol string) {
	t.Helper()
	dir, lock, pol, _ = capabilityProject(t, fetchSkill)
	if err := os.WriteFile(pol, []byte(`{"allowContentDrift":true,"failOnInventoryChange":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	app, _, errBuf := newApp()
	if code := app.Execute(context.Background(), []string{"scan", "--path", dir, "--lockfile", lock}); code != cli.ExitOK {
		t.Fatalf("scan exit %d: %s", code, errBuf.String())
	}
	return dir, lock, pol
}

func TestVerifyCIFailsOnUnlockedSkill(t *testing.T) {
	dir, lock, pol := inventoryProject(t)
	added := filepath.Join(dir, ".claude", "skills", "helper", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(added), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(added, []byte("---\nname: helper\n---\nhi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := verifyCI(t, dir, lock, pol)
	if code != cli.ExitDrift || !strings.Contains(out, "policy: artifact not in the lockfile — helper") {
		t.Fatalf("exit %d, want %d naming helper:\n%s", code, cli.ExitDrift, out)
	}
}

func TestVerifyCIFailsOnRemovedSkill(t *testing.T) {
	dir, lock, pol := inventoryProject(t)
	if err := os.RemoveAll(filepath.Join(dir, ".claude", "skills", "fetch")); err != nil {
		t.Fatal(err)
	}
	code, out := verifyCI(t, dir, lock, pol)
	if code != cli.ExitDrift || !strings.Contains(out, "policy: locked artifact removed — fetch") {
		t.Fatalf("exit %d, want %d naming fetch:\n%s", code, cli.ExitDrift, out)
	}
}

// Wording drift alone still passes: the switch gates presence, not content.
func TestVerifyCIInventoryGateAllowsWordingDrift(t *testing.T) {
	dir, lock, pol := inventoryProject(t)
	skillMd := filepath.Join(dir, ".claude", "skills", "fetch", "SKILL.md")
	if err := os.WriteFile(skillMd, []byte(fetchSkill+"Keep answers short.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := verifyCI(t, dir, lock, pol); code != cli.ExitOK {
		t.Fatalf("exit %d, want %d:\n%s", code, cli.ExitOK, out)
	}
}
