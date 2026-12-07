package signin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOnMini(t *testing.T) {
	for machine, want := range map[string]bool{"mini\n": true, "mini2": true, "mac\n": false, "": false} {
		home := t.TempDir()
		if machine != "" {
			os.MkdirAll(filepath.Join(home, ".config"), 0o755)
			os.WriteFile(filepath.Join(home, ".config", "machine"), []byte(machine), 0o644)
		}
		if got := onMini(home); got != want {
			t.Errorf("machine %q: onMini %v, want %v", machine, got, want)
		}
	}
}
