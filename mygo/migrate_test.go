package main

import (
	"path/filepath"
	"testing"

	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/platform"
)

func TestOnlyAReleaseReadsTheFlutterData(t *testing.T) {
	if release != "" {
		t.Skip("a release build")
	}
	dirs := platform.Dirs{Home: t.TempDir()}
	if got := flutterData(dirs); got != "" {
		t.Fatalf("a dev build imports from %s", got)
	}
	release = "1"
	defer func() { release = "" }()
	if got := flutterData(dirs); filepath.Base(got) != "YesPlayMusic" {
		t.Fatalf("a release imports from %s", got)
	}
}
