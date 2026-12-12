package txn

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func temp(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root, filepath.Join(root, "state")
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0640); err != nil {
		t.Fatal(err)
	}
}

func want(t *testing.T, path string, data []byte) {
	t.Helper()
	b, err := os.ReadFile(path)
	if data == nil && errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil || !same(b, data) {
		t.Fatalf("%s = %q (%v), want %q", path, b, err, data)
	}
}

func TestApplyRollback(t *testing.T) {
	root, state := temp(t)
	a, b, c := filepath.Join(root, "a"), filepath.Join(root, "sub", "new"), filepath.Join(root, "empty")
	put(t, a, "original")
	put(t, c, "")
	orig, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	batch := []Change{{a, []byte("original"), []byte("new")}, {b, nil, []byte{}}, {c, []byte{}, nil}}
	id, err := Apply(state, batch, func() error {
		for _, e := range batch {
			want(t, e.Path, e.After)
		}
		return nil
	})
	if err != nil || id == "" {
		t.Fatalf("id=%q err=%v", id, err)
	}
	put(t, b, "local")
	if _, err := Rollback(state); err == nil {
		t.Fatal("overwrote local edits")
	}
	want(t, a, []byte("new"))
	want(t, b, []byte("local"))
	want(t, c, nil)
	put(t, b, "")
	if got, err := Rollback(state); err != nil || got != id {
		t.Fatalf("id=%q err=%v", got, err)
	}
	for _, e := range batch {
		want(t, e.Path, e.Before)
	}
	if info, err := os.Stat(a); err != nil || info.Mode().Perm() != orig.Mode().Perm() {
		t.Fatalf("mode restoration: %v", err)
	}
	if _, err := Rollback(state); err == nil {
		t.Fatal("duplicate rollback")
	}
}

func TestStaleAndFailedVerify(t *testing.T) {
	root, state := temp(t)
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	put(t, a, "before")
	batch := []Change{{a, []byte("before"), []byte("after")}, {b, []byte("missing"), nil}}
	if id, err := Apply(state, batch, nil); err == nil || id != "" {
		t.Fatal("accepted stale plan")
	}
	want(t, a, []byte("before"))
	verifyErr := errors.New("verification failed")
	if _, err := Apply(state, batch[:1], func() error { return verifyErr }); !errors.Is(err, verifyErr) {
		t.Fatal(err)
	}
	want(t, a, []byte("before"))
	if _, err := Apply(state, batch[:1], func() error { put(t, a, "concurrent"); return nil }); err == nil {
		t.Fatal("missed concurrent edit")
	}
	want(t, a, []byte("concurrent"))
	if _, err := Apply(state, nil, nil); err == nil {
		t.Fatal("accepted new action during incomplete recovery")
	}
	if _, err := Rollback(state); err == nil {
		t.Fatal("overwrote concurrent edit")
	}
}

func TestResumeAndCorruption(t *testing.T) {
	root, state := temp(t)
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	batch := []Change{{a, nil, []byte("A")}, {b, nil, []byte("B")}}
	id, err := Apply(state, batch, nil)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(state, "txn", id)
	if err := os.Rename(file+applied, file+pending); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	if _, err := Rollback(state); err != nil {
		t.Fatal(err)
	}
	want(t, a, nil)
	want(t, b, nil)
	id, err = Apply(state, batch, nil)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(state, "txn", id+applied), "corrupt")
	if _, err := Rollback(state); err == nil {
		t.Fatal("accepted corrupt journal")
	}
	want(t, a, []byte("A"))
	want(t, b, []byte("B"))
}

func TestRejectUnsafePaths(t *testing.T) {
	root, state := temp(t)
	for _, path := range []string{"relative", root, filepath.Join(state, "txn", "reserved")} {
		if _, err := Apply(state, []Change{{path, nil, []byte("X")}}, nil); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
}
func TestRejectLinks(t *testing.T) {
	root, state := temp(t)
	link := filepath.Join(root, "link")
	if err := os.Symlink(root, link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	for _, path := range []string{link, filepath.Join(link, "target")} {
		if _, err := Apply(state, []Change{{path, nil, []byte("X")}}, nil); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
}
