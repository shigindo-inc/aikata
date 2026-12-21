package textmerge

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var labels = Labels{Ours: "<<<<<<< ours", Base: "||||||| base", Theirs: ">>>>>>> theirs"}

func TestMerge(t *testing.T) {
	const base = "a\nb\nc\nd\ne\n"
	cases := []struct {
		name                     string
		ours, base, theirs, want string
		conflicts                int
	}{
		{"no change", base, base, base, base, 0},
		{"only ours", "a\nB\nc\nd\ne\n", base, base, "a\nB\nc\nd\ne\n", 0},
		{"only theirs", base, base, "a\nb\nc\nd\n", "a\nb\nc\nd\n", 0},
		{"different places", "A\nb\nc\nd\ne\n", base, "a\nb\nc\nd\ne\nf\n", "A\nb\nc\nd\ne\nf\n", 0},
		{"same change", "a\nX\nc\nd\ne\n", base, "a\nX\nc\nd\ne\n", "a\nX\nc\nd\ne\n", 0},
		{"ours deleted what theirs kept", "a\nd\ne\n", base, "a\nb\nc\nd\nE\n", "a\nd\nE\n", 0},
		{
			"same line", "a\nX\nc\nd\ne\n", base, "a\nY\nc\nd\ne\n",
			"a\n<<<<<<< ours\nX\n||||||| base\nb\n=======\nY\n>>>>>>> theirs\nc\nd\ne\n", 1,
		},
		{
			"two places", "X\nb\nc\nd\nX\n", base, "Y\nb\nc\nd\n",
			"<<<<<<< ours\nX\n||||||| base\na\n=======\nY\n>>>>>>> theirs\nb\nc\nd\n" +
				"<<<<<<< ours\nX\n||||||| base\ne\n=======\n>>>>>>> theirs\n", 2,
		},
		{
			"no base", "X\n", "", "Y\n",
			"<<<<<<< ours\nX\n||||||| base\n=======\nY\n>>>>>>> theirs\n", 1,
		},
		{
			"no newline at the end", "a\nX", "a\nb", "a\nY",
			"a\n<<<<<<< ours\nX\n||||||| base\nb\n=======\nY\n>>>>>>> theirs\n", 1,
		},
		{"empty", "", "", "", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, conflicts := Merge(tc.ours, tc.base, tc.theirs, labels)
			if got != tc.want || conflicts != tc.conflicts {
				t.Errorf("Merge = %d conflicts\n%s\nwant %d conflicts\n%s", conflicts, got, tc.conflicts, tc.want)
			}
		})
	}
}

// Git is the reference for which edits combine. Both sides edit lines of
// the base that are unique, so there is one way to match them.
func TestMerge_AgreesWithGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	rng := rand.New(rand.NewPCG(1, 2))
	dir := t.TempDir()
	for round := range 60 {
		var lines []string
		for i := range 30 {
			lines = append(lines, fmt.Sprintf("line %d\n", i))
		}
		base := strings.Join(lines, "")
		ours, theirs := edit(rng, lines, "ours"), edit(rng, lines, "theirs")

		paths := make([]string, 3)
		for i, body := range []string{ours, base, theirs} {
			paths[i] = filepath.Join(dir, fmt.Sprint(i))
			if err := os.WriteFile(paths[i], []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		// The exit code is the number of conflicts.
		want, err := exec.Command("git", "merge-file", "-p", "--diff3",
			"-L", "ours", "-L", "base", "-L", "theirs", paths[0], paths[1], paths[2]).Output()
		if exitErr := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exitErr) {
			t.Fatal(err)
		}
		if got, _ := Merge(ours, base, theirs, labels); got != string(want) {
			t.Fatalf("round %d: Merge\n%s\ngit\n%s", round, got, want)
		}
	}
}

func edit(rng *rand.Rand, lines []string, side string) string {
	var b strings.Builder
	for i, line := range lines {
		switch rng.IntN(12) {
		case 0:
			fmt.Fprintf(&b, "%s changed %d\n", side, i)
		case 1: // deleted
		case 2:
			fmt.Fprintf(&b, "%s%s added %d\n", line, side, i)
		default:
			b.WriteString(line)
		}
	}
	return b.String()
}
