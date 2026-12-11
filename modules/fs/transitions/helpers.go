package transitions

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kuetix/engine/engine/domain"
)

// Sandbox: when FS_ROOT is set, every path handed to a transition is
// interpreted relative to that directory and may not escape it ("..").
// Without FS_ROOT paths are used as given. Note this is lexical confinement;
// it does not resolve symlinks that point outside the root.
const envRoot = "FS_ROOT"

const (
	defaultFileMode = 0o644
	defaultDirMode  = 0o755
)

var errEmptyPath = errors.New("path is required")

// resolve maps a workflow-supplied path to the real path, applying FS_ROOT.
func resolve(p string) (string, error) {
	if strings.TrimSpace(p) == "" {
		return "", errEmptyPath
	}
	root := strings.TrimSpace(os.Getenv(envRoot))
	if root == "" {
		return filepath.Clean(p), nil
	}
	root = filepath.Clean(root)
	full := filepath.Join(root, filepath.Clean(string(filepath.Separator)+p))
	if full != root && !strings.HasPrefix(full, root+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes FS_ROOT", p)
	}
	return full, nil
}

// resolve2 resolves two paths (src, dst) at once.
func resolve2(a, b string) (string, string, error) {
	ra, err := resolve(a)
	if err != nil {
		return "", "", err
	}
	rb, err := resolve(b)
	if err != nil {
		return "", "", err
	}
	return ra, rb, nil
}

// parseMode parses an octal mode string such as "0644" or "755"; empty gives def.
func parseMode(s string, def os.FileMode) (os.FileMode, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return def, nil
	}
	v, err := strconv.ParseUint(s, 8, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid octal mode %q", s)
	}
	return os.FileMode(v) & os.ModePerm, nil
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return http.StatusNotFound
	case errors.Is(err, os.ErrExist):
		return http.StatusConflict
	case errors.Is(err, os.ErrPermission):
		return http.StatusForbidden
	case errors.Is(err, errEmptyPath):
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

func fail(err error) (r domain.FlowStepResult) {
	r.Error = err
	r.StatusCode = statusFor(err)
	return
}

func badRequest(err error) (r domain.FlowStepResult) {
	r.Error = err
	r.StatusCode = http.StatusBadRequest
	return
}

func ok(resp map[string]interface{}) (r domain.FlowStepResult) {
	r.Success = true
	r.StatusCode = http.StatusOK
	r.Response = resp
	return
}

func infoMap(path string, fi os.FileInfo) map[string]interface{} {
	m := map[string]interface{}{
		"path":     path,
		"name":     fi.Name(),
		"size":     fi.Size(),
		"mode":     fmt.Sprintf("%04o", fi.Mode().Perm()),
		"modified": fi.ModTime().UTC().Format("2006-01-02T15:04:05Z07:00"),
		"is_dir":   fi.IsDir(),
		"is_link":  fi.Mode()&os.ModeSymlink != 0,
		"type":     fi.Mode().Type().String(),
	}
	addOwner(m, fi)
	return m
}
