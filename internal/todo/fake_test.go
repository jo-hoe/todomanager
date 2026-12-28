package todo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jo-hoe/todomanager/internal/todo"
)

func TestFake_ListTasks_ReturnsSeededTasks(t *testing.T) {
	tasks := []todo.Task{
		{ID: "1", ProjectID: "p1", Content: "a"},
		{ID: "2", ProjectID: "p1", Content: "b"},
	}
	f := todo.NewFake(tasks)
	got, err := f.ListTasks(context.Background(), "p1")
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("want 2 tasks, got %d", len(got))
	}
}

func TestFake_ListTasks_ReturnsCopy(t *testing.T) {
	tasks := []todo.Task{{ID: "1", ProjectID: "p1"}}
	f := todo.NewFake(tasks)
	got, _ := f.ListTasks(context.Background(), "p1")
	got[0].Content = "mutated"
	// Seed must be unaffected.
	got2, _ := f.ListTasks(context.Background(), "p1")
	if got2[0].Content == "mutated" {
		t.Error("ListTasks should return a copy, not a reference to the seed")
	}
}

func TestFake_ListTasks_ReturnsListErr(t *testing.T) {
	f := todo.NewFake(nil)
	f.ListErr = errors.New("list error")
	_, err := f.ListTasks(context.Background(), "p1")
	if err == nil {
		t.Error("expected error from ListErr")
	}
}

func TestFake_MoveTask_RecordsMoves(t *testing.T) {
	f := todo.NewFake(nil)
	if err := f.MoveTask(context.Background(), "task1", "proj2"); err != nil {
		t.Fatalf("MoveTask: %v", err)
	}
	if len(f.Moves) != 1 {
		t.Fatalf("want 1 move recorded, got %d", len(f.Moves))
	}
	if f.Moves[0].TaskID != "task1" || f.Moves[0].Target != "proj2" {
		t.Errorf("unexpected move: %+v", f.Moves[0])
	}
}

func TestFake_MoveTask_ReturnsMoveErr(t *testing.T) {
	f := todo.NewFake(nil)
	f.MoveErr = errors.New("move error")
	if err := f.MoveTask(context.Background(), "t1", "p1"); err == nil {
		t.Error("expected error from MoveErr")
	}
	if len(f.Moves) != 0 {
		t.Error("no move should be recorded on error")
	}
}

func TestFake_UpdateTask_RecordsUpdates(t *testing.T) {
	f := todo.NewFake(nil)
	update := todo.TaskUpdate{Content: "new title"}
	if err := f.UpdateTask(context.Background(), "task1", update); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if len(f.Updates) != 1 {
		t.Fatalf("want 1 update recorded, got %d", len(f.Updates))
	}
	if f.Updates[0].TaskID != "task1" {
		t.Errorf("want TaskID=task1, got %s", f.Updates[0].TaskID)
	}
	if f.Updates[0].Update.Content != "new title" {
		t.Errorf("want Content=new title, got %s", f.Updates[0].Update.Content)
	}
}

func TestFake_UpdateTask_ReturnsUpdateErr(t *testing.T) {
	f := todo.NewFake(nil)
	f.UpdateErr = errors.New("update error")
	if err := f.UpdateTask(context.Background(), "t1", todo.TaskUpdate{Content: "x"}); err == nil {
		t.Error("expected error from UpdateErr")
	}
	if len(f.Updates) != 0 {
		t.Error("no update should be recorded on error")
	}
}
