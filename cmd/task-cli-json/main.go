package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"example.com/go-practice-01/internal/persistence"
	"example.com/go-practice-01/internal/tasks"
)

func main() {
	path := os.Getenv("TASKS_FILE")
	if path == "" {
		path = "tasks.json"
	}

	state, err := persistence.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка загрузки %s: %v\n", path, err)
		os.Exit(1)
	}

	store := tasks.NewMemoryStore()
	if err := store.Restore(state); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка восстановления состояния: %v\n", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Printf("Менеджер задач (файл: %s). Команды: add, list, done, delete, exit\n", path)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		cmd := strings.TrimSpace(scanner.Text())

		switch cmd {
		case "add":
			fmt.Print("Название: ")
			if !scanner.Scan() {
				return
			}
			title := scanner.Text()

			fmt.Print("Приоритет (1-3): ")
			if !scanner.Scan() {
				return
			}
			prio, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err != nil {
				fmt.Println("Ошибка: введите число от 1 до 3")
				continue
			}

			task, err := store.Add(title, prio)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			if err := persistence.Save(path, store.Snapshot()); err != nil {
				fmt.Fprintf(os.Stderr, "Критическая ошибка сохранения: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Добавлена задача #%d\n", task.ID)

		case "list":
			list := store.List()
			if len(list) == 0 {
				fmt.Println("Список задач пуст.")
				continue
			}
			for _, t := range list {
				fmt.Printf("[%d] (%s) [P:%d] %s\n", t.ID, t.Status, t.Priority, t.Title)
			}

		case "done":
			fmt.Print("ID задачи: ")
			if !scanner.Scan() {
				return
			}
			id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err != nil {
				fmt.Println("Ошибка: введите числовой ID")
				continue
			}
			if err := store.Complete(id); err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			if err := persistence.Save(path, store.Snapshot()); err != nil {
				fmt.Fprintf(os.Stderr, "Критическая ошибка сохранения: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Задача выполнена.")

		case "delete":
			fmt.Print("ID задачи: ")
			if !scanner.Scan() {
				return
			}
			id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err != nil {
				fmt.Println("Ошибка: введите числовой ID")
				continue
			}
			if err := store.Delete(id); err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			if err := persistence.Save(path, store.Snapshot()); err != nil {
				fmt.Fprintf(os.Stderr, "Критическая ошибка сохранения: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Задача удалена.")

		case "exit":
			fmt.Println("Выход.")
			return

		default:
			fmt.Println("Неизвестная команда. Доступны: add, list, done, delete, exit")
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка чтения ввода: %v\n", err)
		os.Exit(1)
	}

}
