package citest

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeDocker has one integration image, cx-it:abc, and no container. It
// records each image removal in $REMOVED.
const fakeDocker = `#!/usr/bin/env bash
case "$1 $2" in
  "images "*) echo cx-it:abc ;;
  "create "*) echo lock ;;
  "image rm") echo "$3" >>"$REMOVED" ;;
  "image inspect")
    case "$4" in
      *LastTagTime*) echo "$TAGGED" ;;
      *Created*) echo "sha256:1 $CREATED" ;;
    esac ;;
esac
`

func TestReaperImageTagTime(t *testing.T) {
	const layout = "2006-01-02 15:04:05.99 -0700 MST"
	now := time.Now().UTC()
	old, recent := now.Add(-48*time.Hour), now.Add(-time.Minute)
	cases := []struct {
		name, tagged string
		removed      bool
		says         string
	}{
		{"unparseable tag time", "not a time", false, "its tag time does not parse: not a time"},
		{"never tagged", "0001-01-01 00:00:00 +0000 UTC", true, "reap  image cx-it:abc"},
		{"tagged long ago", old.Format(layout), true, "reap  image cx-it:abc"},
		{"just retagged", recent.Format(layout), false, "created or tagged within"},
		{
			"just retagged, zone without a name",
			recent.In(time.FixedZone("-03", -3*60*60)).Format(layout), false, "created or tagged within",
		},
		{"no tag time", "", false, "its tag time could not be read"},
		{"only a fraction", ".123", false, "its tag time does not parse: .123"},
		{"a word date accepts", "now", false, "its tag time does not parse: now"},
		{
			"just retagged, RFC 3339",
			recent.In(time.FixedZone("", -3*60*60)).Format(time.RFC3339Nano), false, "created or tagged within",
		},
		{"tagged long ago, RFC 3339", old.Format(time.RFC3339Nano), true, "reap  image cx-it:abc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			removed := filepath.Join(dir, "removed")
			writeFile(t, filepath.Join(dir, "docker"), fakeDocker, 0o755)

			cmd := exec.Command("bash", script(t, "reap-stale-ci-stacks.sh"), "cx-")
			cmd.Env = append(os.Environ(),
				"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"REMOVED="+removed, "TAGGED="+tc.tagged,
				"CREATED="+old.Format(time.RFC3339Nano),
				"REAP_DRY_RUN=0", "REAP_IMAGE_MIN_AGE=7200", "REAP_LOCK_WAIT=5")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("reaper: %v\n%s", err, out)
			}
			if !strings.Contains(string(out), tc.says) {
				t.Errorf("want %q in the output, got:\n%s", tc.says, out)
			}
			got, err := os.ReadFile(removed)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("read the removals: %v", err)
			}
			if (string(got) == "cx-it:abc\n") != tc.removed {
				t.Errorf("removed = %q, want removal %v; output:\n%s", got, tc.removed, out)
			}
		})
	}
}
