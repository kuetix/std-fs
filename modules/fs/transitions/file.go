package transitions

import (
	"io"
	"os"
	"time"

	"github.com/kuetix/engine/engine/domain"
	"github.com/kuetix/engine/engine/domain/interfaces"
	"github.com/kuetix/engine/engine/workflow"
)

type fileTransitions struct {
	workflow.BaseServiceTransition
}

func NewFileTransitions() interfaces.ServiceTransitions {
	return &fileTransitions{}
}

// Read returns the whole file as text.
func (t *fileTransitions) Read(path string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "content": string(b), "size": len(b)})
}

// Write creates or truncates the file and writes content. mode is octal
// ("0644", empty = 0644); it only applies when the file is created.
func (t *fileTransitions) Write(path, content, mode string) (r domain.FlowStepResult) {
	return writeFile(path, content, mode, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
}

// Append appends content to the file, creating it if needed.
func (t *fileTransitions) Append(path, content, mode string) (r domain.FlowStepResult) {
	return writeFile(path, content, mode, os.O_WRONLY|os.O_CREATE|os.O_APPEND)
}

// Create writes content only if the file does not exist yet (409 otherwise).
func (t *fileTransitions) Create(path, content, mode string) (r domain.FlowStepResult) {
	return writeFile(path, content, mode, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
}

func writeFile(path, content, mode string, flag int) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	perm, err := parseMode(mode, defaultFileMode)
	if err != nil {
		return badRequest(err)
	}
	f, err := os.OpenFile(p, flag, perm)
	if err != nil {
		return fail(err)
	}
	n, err := f.WriteString(content)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "written": n})
}

// Exists reports whether the path exists. It succeeds either way; check the
// "exists" field. (Use Stat when a missing file should take the failure branch.)
func (t *fileTransitions) Exists(path string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	_, err = os.Stat(p)
	if err != nil && !os.IsNotExist(err) {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "exists": err == nil})
}

// Stat returns metadata (size, mode, mtime, type, owner on unix). Missing path = 404.
func (t *fileTransitions) Stat(path string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	fi, err := os.Lstat(p)
	if err != nil {
		return fail(err)
	}
	return ok(infoMap(path, fi))
}

// Delete removes a single file or an empty directory. Missing path = 404.
func (t *fileTransitions) Delete(path string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if err := os.Remove(p); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path})
}

// Copy copies a regular file's contents and permission bits. An existing dst is overwritten.
func (t *fileTransitions) Copy(src, dst string) (r domain.FlowStepResult) {
	s, d, err := resolve2(src, dst)
	if err != nil {
		return fail(err)
	}
	in, err := os.Open(s)
	if err != nil {
		return fail(err)
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return fail(err)
	}
	if !fi.Mode().IsRegular() {
		return badRequest(&os.PathError{Op: "copy", Path: src, Err: os.ErrInvalid})
	}
	out, err := os.OpenFile(d, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fi.Mode().Perm())
	if err != nil {
		return fail(err)
	}
	n, err := io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"src": src, "dst": dst, "copied": n})
}

// Move renames src to dst (files or directories). Fails across filesystems.
func (t *fileTransitions) Move(src, dst string) (r domain.FlowStepResult) {
	s, d, err := resolve2(src, dst)
	if err != nil {
		return fail(err)
	}
	if err := os.Rename(s, d); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"src": src, "dst": dst})
}

// Touch creates an empty file or updates mtime/atime of an existing one.
func (t *fileTransitions) Touch(path string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	now := time.Now()
	if err := os.Chtimes(p, now, now); err != nil {
		if !os.IsNotExist(err) {
			return fail(err)
		}
		f, cerr := os.OpenFile(p, os.O_WRONLY|os.O_CREATE, defaultFileMode)
		if cerr != nil {
			return fail(cerr)
		}
		f.Close()
	}
	return ok(map[string]interface{}{"path": path})
}

// Truncate resizes the file to size bytes (extending with zeros if larger).
func (t *fileTransitions) Truncate(path string, size int) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if size < 0 {
		return badRequest(os.ErrInvalid)
	}
	if err := os.Truncate(p, int64(size)); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "size": size})
}

// Chmod sets permission bits; mode is octal ("0640").
func (t *fileTransitions) Chmod(path, mode string) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	perm, err := parseMode(mode, 0)
	if err != nil || mode == "" {
		if err == nil {
			err = os.ErrInvalid
		}
		return badRequest(err)
	}
	if err := os.Chmod(p, perm); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "mode": mode})
}

// Chown sets numeric owner and group; pass -1 to leave either unchanged. Unix only.
func (t *fileTransitions) Chown(path string, uid, gid int) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if err := os.Chown(p, uid, gid); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "uid": uid, "gid": gid})
}
