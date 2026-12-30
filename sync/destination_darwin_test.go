package sync

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestBackupTimeTolerance(t *testing.T) {
	src := syscall.Stat_t{Size: 100, Birthtimespec: syscall.Timespec{Sec: 10000}}
	for _, delta := range []int64{-3601, -3600, -1, 0, 1, 3600, 3601} {
		dest := src
		dest.Birthtimespec.Sec += delta
		want := delta == 0 || delta == -3600 || delta == 3600
		if fileIsSameHeuristic(&src, &dest) != want {
			t.Errorf("unexpected match for a difference of %d seconds", delta)
		}
	}
}

func TestQueueRecognizesNumberedBackup(t *testing.T) {
	src := filepath.Join(t.TempDir(), "IMG_0001.CR2")
	dir := t.TempDir()
	dest := filepath.Join(dir, "IMG_0001.CR2")
	if err := os.WriteFile(src, []byte("new photo"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	// A hard link gives the numbered copy the same size and birth time.
	if err := os.Link(src, filepath.Join(dir, "IMG_0001 (2).CR2")); err != nil {
		t.Fatal(err)
	}

	// A repeat backup should skip the file before invoking any copy tools.
	t.Setenv("PATH", t.TempDir())
	s := NewMacOSNativeCpUsingFilesizeAndBirthTime()
	if err := s.Queue(src, dest, QueueOptions{}); err != nil {
		t.Fatal(err)
	}
}
