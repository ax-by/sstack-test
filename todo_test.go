package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func tmpPath(t *testing.T) string {
	return filepath.Join(t.TempDir(), "todos.json")
}

func do(t *testing.T, path string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, path, &out, &errb)
	return code, out.String(), errb.String()
}

func TestLoadMissingAndEmpty(t *testing.T) {
	p := tmpPath(t)
	if items, err := load(p); err != nil || len(items) != 0 {
		t.Fatalf("missing: %v %v", items, err)
	}
	for _, c := range []string{"", "  \n", "[]"} {
		os.WriteFile(p, []byte(c), 0o644)
		if items, err := load(p); err != nil || len(items) != 0 {
			t.Fatalf("content %q: %v %v", c, items, err)
		}
	}
}

func TestLoadBroken(t *testing.T) {
	p := tmpPath(t)
	os.WriteFile(p, []byte("{oops"), 0o644)
	if _, err := load(p); err == nil {
		t.Fatal("want error")
	}
}

func TestAdd(t *testing.T) {
	items, it := add(nil, "a")
	if it.ID != 1 {
		t.Fatalf("id %d", it.ID)
	}
	items, it = add(append(items, Item{ID: 7, Title: "x"}), "b")
	if it.ID != 8 || len(items) != 3 {
		t.Fatalf("%v %v", items, it)
	}
}

func TestRunAddList(t *testing.T) {
	p := tmpPath(t)
	if code, out, _ := do(t, p, "list"); code != 0 || out != "" {
		t.Fatalf("list missing: %d %q", code, out)
	}
	if _, err := os.Stat(p); err == nil {
		t.Fatal("list created file")
	}
	if code, out, _ := do(t, p, "add", "우유", "사기"); code != 0 || out != "1\t우유 사기\n" {
		t.Fatalf("%d %q", code, out)
	}
	do(t, p, "add", "  빨래 ")
	items, _ := load(p)
	want := []Item{{1, "우유 사기"}, {2, "빨래"}}
	if !reflect.DeepEqual(items, want) {
		t.Fatalf("%v", items)
	}
	if code, out, _ := do(t, p, "list"); code != 0 || out != "1\t우유 사기\n2\t빨래\n" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestRunEmptyTitle(t *testing.T) {
	p := tmpPath(t)
	os.WriteFile(p, []byte("[]"), 0o644)
	for _, args := range [][]string{{"add"}, {"add", "  ", ""}} {
		code, _, errs := do(t, p, args...)
		if code != 1 || errs == "" {
			t.Fatalf("%v: %d %q", args, code, errs)
		}
	}
	if b, _ := os.ReadFile(p); string(b) != "[]" {
		t.Fatalf("file changed: %q", b)
	}
}

func TestRunBrokenJSON(t *testing.T) {
	p := tmpPath(t)
	os.WriteFile(p, []byte("not json"), 0o644)
	for _, args := range [][]string{{"add", "x"}, {"list"}} {
		code, out, errs := do(t, p, args...)
		if code != 1 || out != "" || errs == "" {
			t.Fatalf("%v: %d %q %q", args, code, out, errs)
		}
	}
	if b, _ := os.ReadFile(p); string(b) != "not json" {
		t.Fatalf("file changed: %q", b)
	}
}

func TestRunUnknown(t *testing.T) {
	p := tmpPath(t)
	for _, args := range [][]string{nil, {"del", "1"}} {
		code, _, errs := do(t, p, args...)
		if code != 1 || errs == "" {
			t.Fatalf("%v: %d %q", args, code, errs)
		}
	}
	if _, err := os.Stat(p); err == nil {
		t.Fatal("file created")
	}
}

func TestRunTodoFile(t *testing.T) {
	if storagePath("/x/y.json") != "/x/y.json" || storagePath("") != "todos.json" {
		t.Fatal("storagePath")
	}
	p := tmpPath(t)
	do(t, storagePath(p), "add", "a")
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
}
