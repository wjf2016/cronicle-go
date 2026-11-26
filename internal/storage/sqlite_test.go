package storage

import (
	"path/filepath"
	"testing"

	"cronicle-go/internal/model"
)

func TestStoreOpenAndCRUD(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "cronicle.db")
	logDir := filepath.Join(dir, "logs")

	store, initPass, err := Open(dbPath, logDir, 180)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer store.Close()

	if initPass == "" {
		t.Fatalf("expected non-empty initial admin password")
	}

	// 验证默认分类与内置插件
	cats, err := store.ListCategories()
	if err != nil || len(cats) != 1 || cats[0].ID != "general" {
		t.Fatalf("unexpected seed categories: %+v, err=%v", cats, err)
	}
	plugins, err := store.ListPlugins()
	if err != nil || len(plugins) != 3 {
		t.Fatalf("unexpected seed plugins: %+v, err=%v", plugins, err)
	}

	// 事件 CRUD 与队列
	ev := &model.Event{
		Title:    "Daily Check",
		Enabled:  true,
		Category: "general",
		Plugin:   "shellplug",
		Timezone: "Asia/Shanghai",
		Timing:   &model.Timing{Hours: []int{9}, Minutes: []int{0}},
		Params:   map[string]any{"script": "echo hi"},
	}
	if err := store.CreateEvent(ev); err != nil {
		t.Fatalf("CreateEvent failed: %v", err)
	}
	got, err := store.GetEvent(ev.ID)
	if err != nil || got.Title != "Daily Check" {
		t.Fatalf("GetEvent mismatch: %+v, err=%v", got, err)
	}
	if err := store.EnqueueEvent(ev.ID, map[string]any{"id": ev.ID}); err != nil {
		t.Fatalf("EnqueueEvent failed: %v", err)
	}
	counts, err := store.GetEventQueueCounts()
	if err != nil || counts[ev.ID] != 1 {
		t.Fatalf("unexpected queue counts: %+v, err=%v", counts, err)
	}
}
