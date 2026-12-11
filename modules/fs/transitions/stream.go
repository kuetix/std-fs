package transitions

import (
	"bufio"
	"encoding/base64"
	"io"
	"os"
	"strings"

	"github.com/kuetix/engine/engine/domain"
	"github.com/kuetix/engine/engine/domain/interfaces"
	"github.com/kuetix/engine/engine/workflow"
)

// maxChunk caps a single ReadRange so a workflow can't pull a huge file into memory.
const maxChunk = 8 << 20

type streamTransitions struct {
	workflow.BaseServiceTransition
}

func NewStreamTransitions() interfaces.ServiceTransitions {
	return &streamTransitions{}
}

// ReadRange reads up to length bytes starting at offset. It returns the chunk
// as base64 ("data", binary-safe) and as "text", plus "eof" and "next_offset"
// so a workflow can loop over a large file chunk by chunk.
func (t *streamTransitions) ReadRange(path string, offset, length int) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if offset < 0 || length <= 0 || length > maxChunk {
		return badRequest(os.ErrInvalid)
	}
	f, err := os.Open(p)
	if err != nil {
		return fail(err)
	}
	defer f.Close()
	buf := make([]byte, length)
	n, err := f.ReadAt(buf, int64(offset))
	if err != nil && err != io.EOF {
		return fail(err)
	}
	buf = buf[:n]
	return ok(map[string]interface{}{
		"path":        path,
		"data":        base64.StdEncoding.EncodeToString(buf),
		"text":        string(buf),
		"read":        n,
		"next_offset": offset + n,
		"eof":         err == io.EOF,
	})
}

// WriteBase64 decodes base64 data and writes it at offset (file created if
// missing, not truncated), enabling binary and chunked writes.
func (t *streamTransitions) WriteBase64(path, data string, offset int) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if offset < 0 {
		return badRequest(os.ErrInvalid)
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return badRequest(err)
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE, defaultFileMode)
	if err != nil {
		return fail(err)
	}
	n, err := f.WriteAt(raw, int64(offset))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "written": n, "next_offset": offset + n})
}

// ReadLines streams the file line by line and returns count lines starting at
// 0-based line start, without loading the whole file. "eof" is true when the
// end of the file was reached.
func (t *streamTransitions) ReadLines(path string, start, count int) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if start < 0 || count <= 0 {
		return badRequest(os.ErrInvalid)
	}
	f, err := os.Open(p)
	if err != nil {
		return fail(err)
	}
	defer f.Close()

	sc := newScanner(f)
	lines := make([]interface{}, 0, min(count, 1024))
	i := 0
	for sc.Scan() {
		if i >= start {
			if len(lines) == count {
				// one more line exists beyond the window
				return ok(map[string]interface{}{"path": path, "lines": lines, "count": len(lines), "next_line": start + count, "eof": false})
			}
			lines = append(lines, sc.Text())
		}
		i++
	}
	if err := sc.Err(); err != nil {
		return fail(err)
	}
	return ok(map[string]interface{}{"path": path, "lines": lines, "count": len(lines), "next_line": start + len(lines), "eof": true})
}

// Tail returns the last n lines of the file (like `tail -n`).
func (t *streamTransitions) Tail(path string, n int) (r domain.FlowStepResult) {
	p, err := resolve(path)
	if err != nil {
		return fail(err)
	}
	if n <= 0 {
		return badRequest(os.ErrInvalid)
	}
	f, err := os.Open(p)
	if err != nil {
		return fail(err)
	}
	defer f.Close()

	ring := make([]string, 0, n)
	sc := newScanner(f)
	for sc.Scan() {
		if len(ring) == n {
			ring = ring[1:]
		}
		ring = append(ring, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return fail(err)
	}
	lines := make([]interface{}, len(ring))
	for i, l := range ring {
		lines[i] = l
	}
	return ok(map[string]interface{}{"path": path, "lines": lines, "count": len(lines)})
}

// AppendLine appends text plus a trailing newline (added only if text lacks one).
func (t *streamTransitions) AppendLine(path, text string) (r domain.FlowStepResult) {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return writeFile(path, text, "", os.O_WRONLY|os.O_CREATE|os.O_APPEND)
}

func newScanner(r io.Reader) *bufio.Scanner {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 16<<20) // allow lines up to 16 MiB
	return sc
}
