package _115_open

import (
	"testing"
	"time"

	sdk "github.com/OpenListTeam/115-sdk-go"
)

func TestOfflineTaskStatusReportsListedTask(t *testing.T) {
	now := time.Now()
	start := now.Add(-time.Hour)
	tasks := []sdk.OfflineTask{
		{InfoHash: "other", Status: 2, PercentDone: 100},
		{InfoHash: "gid", Status: 1, PercentDone: 42, Size: 1024},
	}

	s := offlineTaskStatus(tasks, "gid", &start, now)
	if s == nil {
		t.Fatal("status is nil")
	}
	if s.Progress != 42 || s.TotalBytes != 1024 || s.Completed || s.Err != nil {
		t.Fatalf("unexpected status: %+v", s)
	}
}

func TestOfflineTaskStatusReportsCompletedAndFailedTasks(t *testing.T) {
	now := time.Now()
	start := now.Add(-time.Hour)

	done := offlineTaskStatus([]sdk.OfflineTask{{InfoHash: "gid", Status: 2, PercentDone: 100}}, "gid", &start, now)
	if !done.Completed || done.Err != nil {
		t.Fatalf("completed task: unexpected status: %+v", done)
	}

	failed := offlineTaskStatus([]sdk.OfflineTask{{InfoHash: "gid", Status: -1}}, "gid", &start, now)
	if failed.Completed || failed.Err == nil {
		t.Fatalf("failed task: unexpected status: %+v", failed)
	}
}

func TestOfflineTaskStatusWaitsForNewTaskToBeListed(t *testing.T) {
	now := time.Now()
	start := now.Add(-3 * time.Second)

	s := offlineTaskStatus(nil, "gid", &start, now)
	if s == nil {
		t.Fatal("status is nil")
	}
	if s.Completed || s.Err != nil {
		t.Fatalf("a task missing within the grace period must keep waiting: %+v", s)
	}
}

func TestOfflineTaskStatusReportsDeletedTaskAfterGracePeriod(t *testing.T) {
	now := time.Now()
	start := now.Add(-newTaskGracePeriod)

	s := offlineTaskStatus([]sdk.OfflineTask{{InfoHash: "other", Status: 1}}, "gid", &start, now)
	if s == nil {
		t.Fatal("status is nil")
	}
	if s.Completed || s.Err == nil {
		t.Fatalf("a task missing after the grace period must be reported as deleted: %+v", s)
	}
}

func TestOfflineTaskStatusWithoutStartTimeReportsDeletedTask(t *testing.T) {
	s := offlineTaskStatus(nil, "gid", nil, time.Now())
	if s == nil {
		t.Fatal("status is nil")
	}
	if s.Err == nil {
		t.Fatalf("a missing task without a start time must be reported as deleted: %+v", s)
	}
}
