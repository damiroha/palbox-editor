package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestApplyPreparedBacksUpAndReplaces(t *testing.T) {
	world, backups := sampleApply(t)
	result, err := applyPrepared(world, backups, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if result.Files != 2 {
		t.Fatalf("applied %d files, want 2", result.Files)
	}
	checkSaveText(t, world.level.path, "edited level")
	checkSaveText(t, world.players[0].path, "edited player")
	checkSaveText(t, filepath.Join(result.BackupPath, "Level.sav"), "original level")
	checkSaveText(t, filepath.Join(result.BackupPath, "Players", "01.sav"), "original player")
}

func TestApplyPreparedRejectsStaleWorldOnPlayerOnlyEdit(t *testing.T) {
	world, backups := sampleApply(t)
	world.levelChanged = false
	if err := os.WriteFile(world.level.path, []byte("newer level"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := applyPrepared(world, backups, func() error { return nil }); err == nil {
		t.Fatal("applied player save from a stale world")
	}
	checkSaveText(t, world.level.path, "newer level")
	checkSaveText(t, world.players[0].path, "original player")
}

func TestApplyPreparedRollsBackWhenReplacementIsBlocked(t *testing.T) {
	world, backups := sampleApply(t)
	var locked windows.Handle
	_, err := applyPrepared(world, backups, func() error {
		path, err := windows.UTF16PtrFromString(world.level.path)
		if err != nil {
			return err
		}
		locked, err = windows.CreateFile(path, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
		return err
	})
	if locked != 0 && locked != windows.InvalidHandle {
		defer windows.CloseHandle(locked)
	}
	if err == nil {
		t.Fatal("expected locked world file to block replacement")
	}
	checkSaveText(t, world.level.path, "original level")
	checkSaveText(t, world.players[0].path, "original player")
}

func sampleApply(t *testing.T) (*preparedWorld, string) {
	t.Helper()
	world := t.TempDir()
	setup := func(relative, original, edited string) preparedSave {
		path := filepath.Join(world, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
			t.Fatal(err)
		}
		return preparedSave{path: path, digest: fmt.Sprintf("%x", sha256.Sum256([]byte(original))), data: []byte(edited)}
	}
	return &preparedWorld{
		level:        setup("Level.sav", "original level", "edited level"),
		levelChanged: true,
		players:      []preparedSave{setup(filepath.Join("Players", "01.sav"), "original player", "edited player")},
	}, t.TempDir()
}

func checkSaveText(t *testing.T, path, expected string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != expected {
		t.Fatalf("read %s: got %q, want %q, err: %v", path, data, expected, err)
	}
}
