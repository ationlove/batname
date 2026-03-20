package batname

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

type FileInfo struct {
	Path     string
	Dir      string
	Name     string
	Ext      string
	NewPath  string
	NewName  string
	NewExt   string
	Conflict int
}

func CollectFiles(config *Config) ([]string, error) {
	var files []string

	absDir, err := filepath.Abs(config.Directory)
	if err != nil {
		return nil, err
	}

	if config.Recursive {
		err = filepath.Walk(absDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			files = append(files, path)
			return nil
		})
	} else {
		entries, err := os.ReadDir(absDir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				files = append(files, filepath.Join(absDir, entry.Name()))
			}
		}
	}

	if err != nil {
		return nil, err
	}

	sort.Slice(files, func(i, j int) bool {
		return naturalLess(files[i], files[j])
	})

	return files, nil
}

func GroupFilesByDir(files []string) map[string][]string {
	groups := make(map[string][]string)
	for _, file := range files {
		dir := filepath.Dir(file)
		groups[dir] = append(groups[dir], file)
	}

	for dir := range groups {
		sort.Slice(groups[dir], func(i, j int) bool {
			return naturalLess(groups[dir][i], groups[dir][j])
		})
	}

	return groups
}

func naturalLess(a, b string) bool {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		charA, charB := rune(a[i]), rune(b[j])

		if unicode.IsDigit(charA) && unicode.IsDigit(charB) {
			numA, nextA := extractNumber(a[i:])
			numB, nextB := extractNumber(b[j:])
			if numA != numB {
				return numA < numB
			}
			i += nextA
			j += nextB
			continue
		}

		if unicode.IsDigit(charA) {
			return true
		}
		if unicode.IsDigit(charB) {
			return false
		}

		ra, rb := strings.ToLower(string(charA)), strings.ToLower(string(charB))
		if ra != rb {
			return ra < rb
		}
		i++
		j++
	}

	return len(a) < len(b)
}

func extractNumber(s string) (int, int) {
	i := 0
	for i < len(s) && unicode.IsDigit(rune(s[i])) {
		i++
	}
	num := 0
	for _, c := range s[:i] {
		num = num*10 + int(c-'0')
	}
	return num, i
}
