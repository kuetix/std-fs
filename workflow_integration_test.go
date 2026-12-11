package fs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kuetix/std-fs/modules"

	"github.com/kuetix/engine"
	"github.com/kuetix/engine/engine/domain"
	engineModule "github.com/kuetix/engine/modules"
)

func runWorkflow(t *testing.T, name string, args map[string]interface{}) (int, map[string]interface{}) {
	t.Helper()
	engineModule.Enable()
	modules.Enable()

	responses := engine.RunWorkflow("production", &domain.Options{
		EngineName: "fs-test",
		ConfigName: "engine",
		Workflow:   "@fs/" + name,
		Amount:     1,
		Retry:      1,
		LogPath:    "stdout",
		Context:    map[string]interface{}{"args": args},
	})
	res, ok := responses[name]
	if !ok {
		t.Fatalf("workflow %q: no response returned", name)
	}
	m, _ := res.Response.(map[string]interface{})
	return res.StatusCode, m
}

func TestAllWorkflowsEndToEnd(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FS_ROOT", root) // sandbox: workflows see "/" as root
	p := func(s string) string { return filepath.Join(root, s) }

	expect := func(name string, want int, args map[string]interface{}) map[string]interface{} {
		t.Helper()
		code, resp := runWorkflow(t, name, args)
		if code != want {
			t.Fatalf("%s: want status %d, got %d (%#v)", name, want, code, resp)
		}
		return resp
	}

	expect("mkdir", 200, map[string]interface{}{"path": "/a/b"})
	expect("write", 200, map[string]interface{}{"path": "/a/b/f.txt", "content": "one\ntwo\nthree\n"})
	if b, _ := os.ReadFile(p("a/b/f.txt")); string(b) != "one\ntwo\nthree\n" {
		t.Fatalf("write: unexpected content %q", b)
	}
	if got := expect("read", 200, map[string]interface{}{"path": "/a/b/f.txt"})["content"]; got != "one\ntwo\nthree\n" {
		t.Fatalf("read: %#v", got)
	}
	expect("append", 200, map[string]interface{}{"path": "/a/b/f.txt", "content": "four\n"})
	expect("appendline", 200, map[string]interface{}{"path": "/a/b/f.txt", "text": "five"})

	lines := expect("tail", 200, map[string]interface{}{"path": "/a/b/f.txt", "n": 2})["lines"].([]interface{})
	if len(lines) != 2 || lines[0] != "four" || lines[1] != "five" {
		t.Fatalf("tail: %#v", lines)
	}
	rl := expect("readlines", 200, map[string]interface{}{"path": "/a/b/f.txt", "start": 1, "count": 2})
	if l := rl["lines"].([]interface{}); len(l) != 2 || l[0] != "two" || rl["eof"] != false {
		t.Fatalf("readlines: %#v", rl)
	}
	rr := expect("readrange", 200, map[string]interface{}{"path": "/a/b/f.txt", "offset": 4, "length": 3})
	if rr["text"] != "two" || rr["next_offset"] != 7 {
		t.Fatalf("readrange: %#v", rr)
	}

	if e := expect("exists", 200, map[string]interface{}{"path": "/a/b/f.txt"})["exists"]; e != true {
		t.Fatalf("exists: %#v", e)
	}
	if e := expect("exists", 200, map[string]interface{}{"path": "/nope"})["exists"]; e != false {
		t.Fatalf("exists(missing): %#v", e)
	}
	if sz := expect("stat", 200, map[string]interface{}{"path": "/a/b/f.txt"})["size"]; sz != int64(24) {
		t.Fatalf("stat size: %#v", sz)
	}
	expect("stat", 404, map[string]interface{}{"path": "/nope"})

	expect("copy", 200, map[string]interface{}{"src": "/a/b/f.txt", "dst": "/a/copy.txt"})
	expect("move", 200, map[string]interface{}{"src": "/a/copy.txt", "dst": "/a/moved.txt"})
	expect("touch", 200, map[string]interface{}{"path": "/a/touched"})
	if n := expect("list", 200, map[string]interface{}{"path": "/a"})["count"]; n != 3 {
		t.Fatalf("list: %#v", n)
	}
	if n := expect("walk", 200, map[string]interface{}{"path": "/a"})["count"]; n != 4 {
		t.Fatalf("walk: %#v", n)
	}
	if n := expect("glob", 200, map[string]interface{}{"pattern": "/a/*.txt"})["count"]; n != 1 {
		t.Fatalf("glob: %#v", n)
	}

	expect("delete", 200, map[string]interface{}{"path": "/a/moved.txt"})
	expect("delete", 404, map[string]interface{}{"path": "/a/moved.txt"})
	expect("rmdir", 200, map[string]interface{}{"path": "/a"})
	if _, err := os.Stat(p("a")); !os.IsNotExist(err) {
		t.Fatalf("rmdir: dir still exists")
	}
}

func TestSandboxEscapeIsConfined(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(filepath.Dir(root), "fs-escape-probe")
	t.Cleanup(func() { os.Remove(outside) })
	t.Setenv("FS_ROOT", root)

	code, _ := runWorkflow(t, "write", map[string]interface{}{"path": "../fs-escape-probe", "content": "x"})
	if code != 200 {
		t.Fatalf("expected confined write to succeed inside root, got %d", code)
	}
	if _, err := os.Stat(outside); err == nil {
		t.Fatalf("write escaped FS_ROOT")
	}
	if _, err := os.Stat(filepath.Join(root, "fs-escape-probe")); err != nil {
		t.Fatalf("expected file inside root: %v", err)
	}
}
