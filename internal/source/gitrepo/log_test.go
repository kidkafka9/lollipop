package gitrepo

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestParseLog(t *testing.T) {
	got, err := parseLog("1764590400\n1764504000\n\n")
	if err != nil {
		t.Fatalf("parseLog() error = %v", err)
	}
	want := []time.Time{time.Unix(1764590400, 0), time.Unix(1764504000, 0)}
	if len(got) != len(want) || !got[0].Equal(want[0]) || !got[1].Equal(want[1]) {
		t.Errorf("parseLog() = %v, want %v", got, want)
	}

	if got, err := parseLog(""); err != nil || len(got) != 0 {
		t.Errorf("parseLog(\"\") = %v, %v, want no times and no error", got, err)
	}

	if _, err := parseLog("yesterday\n"); err == nil {
		t.Error("parseLog() error = nil, want an error for a line that isn't a number")
	}
}

// TestCommits makes a repo with one commit by each of two people and checks
// that only the author's is counted, whatever the case of the name.
func TestCommits(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("-c", "user.name=Jovana", "-c", "user.email=jovana@example.com", "commit", "-q", "--allow-empty", "-m", "mine")
	git("-c", "user.name=Someone", "-c", "user.email=someone@example.com", "commit", "-q", "--allow-empty", "-m", "theirs")

	times, err := Commits(context.Background(), dir, "jovana", time.Now().AddDate(0, -1, 0))
	if err != nil {
		t.Fatalf("Commits() error = %v", err)
	}
	if len(times) != 1 {
		t.Errorf("Commits() found %d commits, want 1", len(times))
	}
}

func TestCommitsNotARepo(t *testing.T) {
	if _, err := Commits(context.Background(), t.TempDir(), "jovana", time.Now()); err == nil {
		t.Error("Commits() error = nil, want an error for a folder that isn't a repo")
	}
}
