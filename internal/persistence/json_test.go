package persistence

import (
	"os"
	"path/filepath"
	"testing"

	"example.com/go-practice-01/internal/tasks"
)

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")

	// 1. Загрузка несуществующего файла
	state, err := Load(path)
	if err != nil {
		t.Fatalf("ожидалась успешная загрузка несуществующего файла, получена ошибка: %v", err)
	}
	if state.NextID != 1 || len(state.Tasks) != 0 {
		t.Fatalf("некорректное начальное состояние: %+v", state)
	}

	// 2. Сохранение и повторная загрузка
	store := tasks.NewMemoryStore()
	if _, err := store.Add("Первая задача", 2); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, store.Snapshot()); err != nil {
		t.Fatalf("ошибка сохранения: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("ошибка загрузки сохранённого файла: %v", err)
	}
	if loaded.NextID != 2 || len(loaded.Tasks) != 1 || loaded.Tasks[0].Title != "Первая задача" {
		t.Fatalf("загруженные данные не совпадают: %+v", loaded)
	}

	// 3. Проверка повреждённого JSON
	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte("{oops"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(badPath); err == nil {
		t.Fatal("ожидалась ошибка при загрузке повреждённого JSON, но её не было")
	}
}
