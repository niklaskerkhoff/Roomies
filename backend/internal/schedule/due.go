package schedule

// Due returns the day a recurring task is due: one interval after it was last done, or
// after it was created if it has never been done.
func Due(created Day, lastDone *Day, intervalDays int) Day {
	if lastDone != nil {
		return *lastDone + Day(intervalDays)
	}
	return created + Day(intervalDays)
}

// Overdue reports whether a task with the given due day is overdue. It is not on the due
// day itself.
func Overdue(due, today Day) bool { return today > due }
