package handoff

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A line of any length in the pinned list or the weights loses nothing that
// comes after it. A scanner stops at one longer than 64 KiB.
func TestALongLineLosesNothingAfterIt(t *testing.T) {
	long := "# " + strings.Repeat("why ", 1<<15) + "\n"
	dir := t.TempDir()
	pins := filepath.Join(dir, "PINNED")
	weights := filepath.Join(dir, "SIGNIFICANCE")
	for path, text := range map[string]string{
		pins:    "20\n" + long + "21\n",
		weights: long + "marks 0.75\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := ReadPins(pins); len(got) != 2 || !got[20] || !got[21] {
		t.Errorf("pins: %v", got)
	}
	if got := ReadWeights(weights)["marks"]; got != 0.75 {
		t.Errorf("marks: %v", got)
	}
}
