package gitutil

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

func ConflictStatuses() (map[string]string, error) {
	out, err := runGit("status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return nil, err
	}
	return parseConflictStatusesPorcelain(out), nil
}

func parseConflictStatusesPorcelain(out string) map[string]string {
	statuses := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if len(line) < 3 {
			continue
		}
		status := line[:2]
		if !isUnmergedStatus(status) {
			continue
		}
		path := strings.TrimSpace(line[3:])
		if idx := strings.Index(path, " -> "); idx >= 0 {
			path = strings.TrimSpace(path[idx+4:])
		}
		if strings.HasPrefix(path, "\"") && strings.HasSuffix(path, "\"") {
			if unquoted, err := strconv.Unquote(path); err == nil {
				path = unquoted
			}
		}
		if path == "" {
			continue
		}
		statuses[path] = status
	}
	return statuses
}

func isUnmergedStatus(status string) bool {
	switch status {
	case "DD", "AU", "UD", "UA", "DU", "AA", "UU":
		return true
	default:
		return false
	}
}

func IsAutoResolvableConflictStatus(status string) bool {
	return strings.TrimSpace(status) == "UU"
}

func IsSubmodulePath(path string) bool {
	out, err := runGit("ls-files", "--stage", "--", path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "160000 ") {
			return true
		}
	}
	return false
}

func IsSymlinkPath(path string) bool {
	fi, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeSymlink != 0
}

func IsLikelyBinaryFile(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	if len(b) == 0 {
		return false
	}
	if len(b) > 8192 {
		b = b[:8192]
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return true
	}
	controlCount := 0
	for _, c := range b {
		if c < 0x09 || (c > 0x0D && c < 0x20) {
			controlCount++
		}
	}
	if controlCount > len(b)/10 {
		return true
	}
	if !utf8.Valid(b) {
		return true
	}
	ext := strings.ToLower(filepath.Ext(path))
	binaryExt := map[string]struct{}{
		".png": {}, ".jpg": {}, ".jpeg": {}, ".gif": {}, ".bmp": {}, ".ico": {},
		".pdf": {}, ".zip": {}, ".gz": {}, ".jar": {}, ".exe": {}, ".dll": {}, ".so": {}, ".dylib": {}, ".bin": {},
	}
	_, ok := binaryExt[ext]
	return ok
}

func ConflictHandoffHint(path, status string) string {
	switch status {
	case "DD":
		return fmt.Sprintf("%s deleted in both branches. Resolve manually.", path)
	case "DU":
		return fmt.Sprintf("%s deleted in current branch and modified in incoming. Decide keep/delete manually.", path)
	case "UD":
		return fmt.Sprintf("%s modified in current branch and deleted in incoming. Decide keep/delete manually.", path)
	case "AU", "UA", "AA":
		return fmt.Sprintf("%s has add/add variant conflict. Manual review recommended.", path)
	default:
		return fmt.Sprintf("%s has unsupported conflict status %s for automatic resolution.", path, status)
	}
}
