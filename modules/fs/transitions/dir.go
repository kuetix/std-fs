package transitions

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kuetix/engine/engine/domain"
	"github.com/kuetix/engine/engine/domain/interfaces"
	"github.com/kuetix/engine/engine/workflow"
)

type dirTransitions struct {
	workflow.BaseServiceTransition
}

func NewDirTransitions() interfaces.ServiceTransitions {
	return &dirTransitions{}
}

// List returns the direct entries of a directory, sorted by name.
func (t *dirTransitions) List(path string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		return fail(err)
	}
	items := make([]interface{}, 0, len(entries))
	for _, e := range entries {
		fi, err := e.Info()
		if err != nil {
			continue // vanished between ReadDir and Info
		}
		items = append(items, infoMap(filepath.Join(path, e.Name()), fi))
	}
	return ok(map[string]interface{}{"path": path, "entries": items, "count": len(items)})
}

// Create makes the directory and any missing parents (mkdir -p). mode is octal, empty = 0755.
func (t *dirTransitions) Create(path, mode string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	perm, err := parseMode(mode, defaultDirMode)
	if err != nil {
		return badRequest(err)
	}
	if err := os.MkdirAll(p, perm); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path})
}

// Remove deletes a directory and everything below it (rm -rf). A missing path is not an error.
// It refuses to remove the filesystem root or the FS_ROOT sandbox itself.
func (t *dirTransitions) Remove(path string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if p == string(filepath.Separator) || p == filepath.Clean(os.Getenv(envRoot)) && os.Getenv(envRoot) != "" {
		return badRequest(os.ErrPermission)
	}
	if err := os.RemoveAll(p); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path})
}

// Glob returns paths matching a shell pattern such as "/var/log/*.log".
func (t *dirTransitions) Glob(pattern string) (r domain.FlowStepResult) {
	p, err := resolve(pattern)
	if err != nil {
		return fail(err)
	}
	matches, err := filepath.Glob(p)
	if err != nil {
		return badRequest(err)
	}
	sort.Strings(matches)
	root := strings.TrimSpace(os.Getenv(envRoot))
	out := make([]interface{}, 0, len(matches))
	for _, m := range matches {
		if root != "" {
			if rel, err := filepath.Rel(filepath.Clean(root), m); err == nil {
				m = string(filepath.Separator) + rel
			}
		}
		out = append(out, m)
	}
	return ok(map[string]interface{}{"pattern": pattern, "matches": out, "count": len(out)})
}

// Walk lists files recursively below path, depth-limited (maxDepth <= 0 = unlimited).
// Entries are paths relative to path; directories carry a trailing "/".
func (t *dirTransitions) Walk(path string, maxDepth int) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if _, err := os.Stat(p); err != nil {
		return fail(err)
	}
	var out []interface{}
	err = filepath.WalkDir(p, func(cur string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return nil // skip unreadable subtrees
		}
		rel, _ := filepath.Rel(p, cur)
		if rel == "." {
			return nil
		}
		depth := strings.Count(rel, string(filepath.Separator)) + 1
		if maxDepth > 0 && depth > maxDepth {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			rel += "/"
		}
		out = append(out, rel)
		return nil
	})
	if err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "entries": out, "count": len(out)})
}

// TempDir creates a unique directory under the system temp dir (or FS_ROOT when set).
func (t *dirTransitions) TempDir(prefix string) (r domain.FlowStepResult) {
	base := ""
	if root := strings.TrimSpace(os.Getenv(envRoot)); root != "" {
		base = filepath.Clean(root)
	}
	p, err := os.MkdirTemp(base, prefix)
	if err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": p})
}
