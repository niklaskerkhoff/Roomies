package schedule

import "testing"

func TestDue(t *testing.T) {
	done := Day(20)
	tests := []struct {
		name     string
		lastDone *Day
		want     Day
	}{
		{"never done: counts from creation", nil, 17},
		{"counts from the actual completion, not from the plan", &done, 27},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Due(10, tt.lastDone, 7); got != tt.want {
				t.Errorf("Due = %d, want %d", got, tt.want)
			}
		})
	}
	if Overdue(17, 17) || !Overdue(17, 18) {
		t.Error("a task is overdue from the day after the due day")
	}
}
