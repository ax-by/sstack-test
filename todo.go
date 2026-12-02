package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const usage = "사용법: todo add <제목> | todo list"

// Item은 할 일 하나다.
type Item struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// load는 path의 할 일 목록을 읽는다. 파일이 없거나 비어 있으면 빈 목록이다.
func load(path string) ([]Item, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	var items []Item
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("%s: 올바른 JSON이 아닙니다: %w", path, err)
	}
	return items, nil
}

// save는 임시 파일에 쓴 뒤 교체해 기존 파일이 깨지지 않게 한다.
func save(path string, items []Item) error {
	if items == nil {
		items = []Item{}
	}
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".todo-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// add는 최대 id + 1을 부여한 새 항목을 덧붙인 목록과 그 항목을 돌려준다.
func add(items []Item, title string) ([]Item, Item) {
	maxID := 0
	for _, it := range items {
		if it.ID > maxID {
			maxID = it.ID
		}
	}
	item := Item{ID: maxID + 1, Title: title}
	return append(items, item), item
}

// storagePath는 TODO_FILE 값에서 저장 파일 경로를 고른다.
func storagePath(env string) string {
	if env != "" {
		return env
	}
	return "todos.json"
}

// run은 명령을 처리하고 종료 코드를 돌려준다.
func run(args []string, path string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 1
	}
	switch args[0] {
	case "add":
		title := strings.TrimSpace(strings.Join(args[1:], " "))
		if title == "" {
			fmt.Fprintln(stderr, "제목이 필요합니다.", usage)
			return 1
		}
		items, err := load(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		items, item := add(items, title)
		if err := save(path, items); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "%d\t%s\n", item.ID, item.Title)
		return 0
	case "list":
		items, err := load(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		slices.SortFunc(items, func(a, b Item) int { return a.ID - b.ID })
		for _, it := range items {
			fmt.Fprintf(stdout, "%d\t%s\n", it.ID, it.Title)
		}
		return 0
	default:
		fmt.Fprintf(stderr, "알 수 없는 명령: %s\n%s\n", args[0], usage)
		return 1
	}
}
