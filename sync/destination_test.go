package sync

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupDestination(t *testing.T) {
	index := make(backupIndex)
	dir := t.TempDir()
	original := filepath.Join(dir, "IMG_0001.CR2")
	second := filepath.Join(dir, "IMG_0001 (2).CR2")
	third := filepath.Join(dir, "IMG_0001 (3).CR2")

	check := func(size int64, want string, backedUp bool) {
		t.Helper()
		got, same, err := index.backupDestination(original, func(info os.FileInfo) bool {
			return info.Size() == size
		})
		if err != nil || got != want || same != backedUp {
			t.Fatalf("got (%q, %v, %v), want (%q, %v, nil)", got, same, err, want, backedUp)
		}
	}

	check(3, original, false)
	if err := os.WriteFile(original, []byte("one"), 0600); err != nil {
		t.Fatal(err)
	}
	check(3, original, true)
	check(5, second, false)
	if err := os.WriteFile(second, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	check(5, second, true)
	check(8, third, false)
}

func TestBackupDestinationSkipsDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clip")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	got, same, err := make(backupIndex).backupDestination(path, func(os.FileInfo) bool {
		t.Fatal("a directory is not a backup file")
		return true
	})
	if err != nil || same || got != path+" (2)" {
		t.Fatalf("unexpected destination (%q, %v, %v)", got, same, err)
	}
}

func TestBackupDestinationWithGaps(t *testing.T) {
	index := make(backupIndex)
	dir := t.TempDir()
	original := filepath.Join(dir, "IMG.raw.CR2")
	third := filepath.Join(dir, "IMG.raw (3).CR2")
	if err := os.WriteFile(third, []byte("photo"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, haveOriginal := range []bool{false, true} {
		if haveOriginal {
			if err := os.WriteFile(original, []byte("old"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		got, same, err := index.backupDestination(original, func(info os.FileInfo) bool {
			return info.Size() == 5
		})
		if err != nil || !same || got != third {
			t.Errorf("missing numbered backup with original present=%v: (%q, %v, %v)", haveOriginal, got, same, err)
		}
	}
	got, same, err := index.backupDestination(original, func(os.FileInfo) bool { return false })
	if err != nil || same || got != filepath.Join(dir, "IMG.raw (2).CR2") {
		t.Errorf("expected first free name, got (%q, %v, %v)", got, same, err)
	}
}
