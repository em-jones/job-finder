package tasks_test

import (
	"testing"

	"github.com/em-jones/job-finder/v2/internal/tasks"
)

func TestAddOne(t *testing.T) {
	got := tasks.AddOne(2)
	want := 3
	if got != want {
		t.Errorf("AddOne(2) = %d; want %d", got, want)
	}
}
