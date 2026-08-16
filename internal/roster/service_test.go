package roster

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestGenerateSatisfiesCoverageAndRest(t *testing.T) {
	service := NewService(11 * time.Hour)
	availability := []Window{{Start: mustTime("2031-03-03T00:00:00Z"), End: mustTime("2031-03-10T00:00:00Z")}}
	for _, employee := range []Employee{
		{ID: "e-anna", Skills: []string{"cashier", "lead"}, Availability: availability, MaxWeeklyMinutes: 2400},
		{ID: "e-bo", Skills: []string{"cashier"}, Availability: availability, MaxWeeklyMinutes: 2400},
		{ID: "e-chen", Skills: []string{"lead"}, Availability: availability, MaxWeeklyMinutes: 2400},
	} {
		if err := service.AddEmployee(employee); err != nil {
			t.Fatal(err)
		}
	}
	for _, shift := range []Shift{
		{ID: "morning", Start: mustTime("2031-03-03T08:00:00Z"), End: mustTime("2031-03-03T16:00:00Z"), Needs: map[string]int{"lead": 1, "cashier": 1}},
		{ID: "next", Start: mustTime("2031-03-04T08:00:00Z"), End: mustTime("2031-03-04T16:00:00Z"), Needs: map[string]int{"lead": 1, "cashier": 1}},
	} {
		if err := service.AddShift(shift); err != nil {
			t.Fatal(err)
		}
	}
	assignments, err := service.Generate([]string{"next", "morning"})
	if err != nil {
		t.Fatal(err)
	}
	if len(assignments) != 4 {
		t.Fatalf("got %d assignments, want 4", len(assignments))
	}
	if got := len(service.Snapshot().Assignments); got != 4 {
		t.Fatalf("snapshot has %d assignments", got)
	}
}

func TestBatchReplaceIsAtomic(t *testing.T) {
	service := seededService(t)
	if _, err := service.Generate([]string{"s1", "s2"}); err != nil {
		t.Fatal(err)
	}
	before := service.Snapshot().Assignments
	err := service.BatchReplace([]Replacement{
		{ShiftID: "s1", Assignments: []Assignment{{Role: "lead", EmployeeID: "worker"}}},
		{ShiftID: "missing", Assignments: []Assignment{{Role: "lead", EmployeeID: "lead"}}},
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want not found", err)
	}
	after := service.Snapshot().Assignments
	if fmt.Sprint(before) != fmt.Sprint(after) {
		t.Fatalf("failed batch changed assignments: before=%v after=%v", before, after)
	}
}

func TestWeeklyMinutesSplitAtMonday(t *testing.T) {
	service := NewService(time.Minute)
	availability := []Window{{Start: mustTime("2031-03-02T00:00:00Z"), End: mustTime("2031-03-04T00:00:00Z")}}
	if err := service.AddEmployee(Employee{ID: "cross", Skills: []string{"ops"}, Availability: availability, MaxWeeklyMinutes: 120}); err != nil {
		t.Fatal(err)
	}
	for _, shift := range []Shift{
		{ID: "cross-week", Start: mustTime("2031-03-02T23:00:00Z"), End: mustTime("2031-03-03T01:00:00Z"), Needs: map[string]int{"ops": 1}},
		{ID: "monday", Start: mustTime("2031-03-03T02:00:00Z"), End: mustTime("2031-03-03T03:00:00Z"), Needs: map[string]int{"ops": 1}},
	} {
		if err := service.AddShift(shift); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := service.Generate([]string{"cross-week", "monday"}); err != nil {
		t.Fatalf("cross-week portions should count in separate weeks: %v", err)
	}
}

func TestShiftRejectsSubMinuteBoundaries(t *testing.T) {
	service := NewService(time.Hour)
	err := service.AddShift(Shift{
		ID:    "seconds",
		Start: mustTime("2031-03-03T08:00:30Z"),
		End:   mustTime("2031-03-03T09:00:30Z"),
		Needs: map[string]int{"ops": 1},
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("got %v, want invalid input", err)
	}
}

func TestSwapApprovalValidatesBothSchedules(t *testing.T) {
	service := NewService(time.Hour)
	availability := []Window{{Start: mustTime("2031-03-03T00:00:00Z"), End: mustTime("2031-03-06T00:00:00Z")}}
	for _, employee := range []Employee{
		{ID: "a", Skills: []string{"lead", "ops"}, Availability: availability, MaxWeeklyMinutes: 2400},
		{ID: "b", Skills: []string{"lead", "ops"}, Availability: availability, MaxWeeklyMinutes: 2400},
	} {
		if err := service.AddEmployee(employee); err != nil {
			t.Fatal(err)
		}
	}
	for _, shift := range []Shift{
		{ID: "early", Start: mustTime("2031-03-03T08:00:00Z"), End: mustTime("2031-03-03T12:00:00Z"), Needs: map[string]int{"lead": 1}},
		{ID: "late", Start: mustTime("2031-03-04T08:00:00Z"), End: mustTime("2031-03-04T12:00:00Z"), Needs: map[string]int{"ops": 1}},
	} {
		if err := service.AddShift(shift); err != nil {
			t.Fatal(err)
		}
	}
	if err := service.BatchReplace([]Replacement{
		{ShiftID: "early", Assignments: []Assignment{{Role: "lead", EmployeeID: "a"}}},
		{ShiftID: "late", Assignments: []Assignment{{Role: "ops", EmployeeID: "b"}}},
	}); err != nil {
		t.Fatal(err)
	}
	request, err := service.RequestSwap("a", "early", "b", "late")
	if err != nil {
		t.Fatal(err)
	}
	approved, err := service.DecideSwap(request.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if approved.Status != SwapApproved {
		t.Fatalf("got status %q", approved.Status)
	}
}

func TestSnapshotCanRunConcurrently(t *testing.T) {
	service := seededService(t)
	var wait sync.WaitGroup
	for i := 0; i < 20; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_ = service.Snapshot()
		}()
	}
	wait.Wait()
}

func seededService(t *testing.T) *Service {
	t.Helper()
	service := NewService(time.Hour)
	availability := []Window{{Start: mustTime("2031-03-03T00:00:00Z"), End: mustTime("2031-03-06T00:00:00Z")}}
	for _, employee := range []Employee{
		{ID: "lead", Skills: []string{"lead"}, Availability: availability, MaxWeeklyMinutes: 2400},
		{ID: "worker", Skills: []string{"lead"}, Availability: availability, MaxWeeklyMinutes: 2400},
	} {
		if err := service.AddEmployee(employee); err != nil {
			t.Fatal(err)
		}
	}
	for _, shift := range []Shift{
		{ID: "s1", Start: mustTime("2031-03-03T08:00:00Z"), End: mustTime("2031-03-03T12:00:00Z"), Needs: map[string]int{"lead": 1}},
		{ID: "s2", Start: mustTime("2031-03-04T08:00:00Z"), End: mustTime("2031-03-04T12:00:00Z"), Needs: map[string]int{"lead": 1}},
	} {
		if err := service.AddShift(shift); err != nil {
			t.Fatal(err)
		}
	}
	return service
}

func mustTime(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return parsed
}
