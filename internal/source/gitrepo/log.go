package gitrepo

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Commits returns when each commit by author since the given time was made,
// on any branch of the repository at path. author is matched the way
// git log --author matches it, but ignoring case: part of the name or the
// email is enough, so "jovana" finds "Jovana Ciric <jovana@…>".
func Commits(ctx context.Context, path, author string, since time.Time) ([]time.Time, error) {
	cmd := exec.CommandContext(ctx,
		"git", "--no-optional-locks", "-C", path,
		"log", "--all",
		"--regexp-ignore-case",
		"--author="+author,
		"--since="+since.Format(time.RFC3339),
		"--format=%at", // the author date, as seconds since 1970
	)

	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			if stderr := strings.TrimSpace(string(exitErr.Stderr)); stderr != "" {
				return nil, fmt.Errorf("git log failed for repo %s: %s: %w", path, stderr, err)
			}
		}
		return nil, fmt.Errorf("git log failed for repo %s: %w", path, err)
	}
	return parseLog(string(out))
}

// parseLog reads one Unix time per line, as printed by --format=%at. Empty
// lines are skipped.
func parseLog(out string) ([]time.Time, error) {
	var times []time.Time
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		sec, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("git log: %q is not a time: %w", line, err)
		}
		times = append(times, time.Unix(sec, 0))
	}
	return times, nil
}
