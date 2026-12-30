package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Index only numbered copies, once per destination folder for this backup.
// Always check the filesystem directly before choosing an unused name.
type backupIndex map[string]map[string][]int

func (index backupIndex) numbers(dest string) ([]int, error) {
	dir := filepath.Dir(dest)
	byName, ok := index[dir]
	if !ok {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		byName = make(map[string][]int)
		for _, entry := range entries {
			name := entry.Name()
			ext := filepath.Ext(name)
			stem, ok := strings.CutSuffix(strings.TrimSuffix(name, ext), ")")
			i := strings.LastIndex(stem, " (")
			if !ok || i < 0 {
				continue
			}
			n, err := strconv.Atoi(stem[i+2:])
			if err != nil || n < 2 || strconv.Itoa(n) != stem[i+2:] {
				continue
			}
			key := strings.ToLower(stem[:i] + ext)
			byName[key] = append(byName[key], n)
		}
		if index != nil {
			index[dir] = byName
		}
	}
	return byName[strings.ToLower(filepath.Base(dest))], nil
}

func (index backupIndex) backupDestination(dest string, matches func(os.FileInfo) bool) (string, bool, error) {
	ext := filepath.Ext(dest)
	stem := strings.TrimSuffix(dest, ext)
	numbered := func(n int) string { return fmt.Sprintf("%s (%d)%s", stem, n, ext) }

	candidate := dest
	for n := 1; ; n++ {
		info, err := os.Lstat(candidate)
		if os.IsNotExist(err) {
			// A previous copy may still exist beyond a gap in the numbering.
			numbers, err := index.numbers(dest)
			if err != nil {
				return "", false, err
			}
			for _, k := range numbers {
				if k <= n {
					continue
				}
				path := numbered(k)
				existing, err := os.Lstat(path)
				if os.IsNotExist(err) {
					continue
				}
				if err != nil {
					return "", false, err
				}
				if existing.Mode().IsRegular() && matches(existing) {
					return path, true, nil
				}
			}
			return candidate, false, nil
		}
		if err != nil {
			return "", false, err
		}
		if info.Mode().IsRegular() && matches(info) {
			return candidate, true, nil
		}
		candidate = numbered(n + 1)
	}
}
