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

	// 验证每分钟规则 (空 Timing 结构体) 与按需执行 (nil Timing) 在存储层不混淆
	everyMinEv := &model.Event{
		Title:    "Every Minute",
		Enabled:  true,
		Category: "general",
		Plugin:   "testplug",
		Timezone: "Asia/Shanghai",
		Timing:   &model.Timing{},
		Params:   map[string]any{},
	}
	if err := store.CreateEvent(everyMinEv); err != nil {
		t.Fatalf("CreateEvent everyMin failed: %v", err)
	}
	gotMin, err := store.GetEvent(everyMinEv.ID)
	if err != nil || gotMin.Timing == nil {
		t.Fatalf("expected non-nil Timing for every-minute event, got %+v, err=%v", gotMin, err)
	}

	onDemandEv := &model.Event{
		Title:    "On Demand",
		Enabled:  true,
		Category: "general",
		Plugin:   "testplug",
		Timezone: "Asia/Shanghai",
		Timing:   nil,
		Params:   map[string]any{},
	}
	if err := store.CreateEvent(onDemandEv); err != nil {
		t.Fatalf("CreateEvent onDemand failed: %v", err)
	}
	gotDemand, err := store.GetEvent(onDemandEv.ID)
	if err != nil || gotDemand.Timing != nil {
		t.Fatalf("expected nil Timing for on-demand event, got %+v, err=%v", gotDemand, err)
	}
}
