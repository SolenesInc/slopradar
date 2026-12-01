package oxc

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestGoAcceptsEveryPlatformArchiveAsCgoLinkerInput(t *testing.T) {
	platforms, err := os.ReadDir("lib")
	if err != nil {
		t.Fatal(err)
	}
	if len(platforms) == 0 {
		t.Fatal("lib holds no platform archives")
	}
	for _, platform := range platforms {
		goos, goarch, ok := strings.Cut(platform.Name(), "_")
		if !platform.IsDir() || !ok {
			t.Fatalf("lib/%s is not a <goos>_<goarch> archive directory", platform.Name())
		}
		t.Run(platform.Name(), func(t *testing.T) {
			t.Parallel()
			build := exec.Command("go", "build", "-a", "-n", ".")
			build.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=1")
			if output, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build %s/%s: %v\n%s", goos, goarch, err, lastLine(output))
			}
		})
	}
}

func lastLine(output []byte) string {
	trimmed := strings.TrimRight(string(output), "\n")
	return trimmed[strings.LastIndex(trimmed, "\n")+1:]
}
