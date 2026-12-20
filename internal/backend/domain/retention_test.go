package domain

import (
	"testing"
	"time"
)

func TestCalendarExpiryClampsMonthEndInUTC(t *testing.T) {
	tests := []struct {
		first, want time.Time
	}{
		{time.Date(2026, 1, 31, 9, 17, 0, 123, time.FixedZone("source", 3600)), time.Date(2026, 4, 30, 8, 17, 0, 123, time.UTC)},
		{time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC), time.Date(2027, 2, 28, 23, 0, 0, 0, time.UTC)},
		{time.Date(2027, 11, 30, 23, 0, 0, 0, time.UTC), time.Date(2028, 2, 29, 23, 0, 0, 0, time.UTC)},
	}
	for _, test := range tests {
		got, err := CalendarExpiry(test.first, 3)
		if err != nil || !got.Equal(test.want) || got.Location() != time.UTC {
			t.Fatalf("CalendarExpiry(%s): got %s (%v), want %s", test.first, got, err, test.want)
		}
	}
}

func TestCalendarExpiryRejectsInvalidInput(t *testing.T) {
	if _, err := CalendarExpiry(time.Time{}, 3); err == nil {
		t.Fatal("zero acquisition time accepted")
	}
	if _, err := CalendarExpiry(time.Now(), 0); err == nil {
		t.Fatal("zero retention accepted")
	}
}

func TestRetentionBatch(t *testing.T) {
	// A survivor protects a chain. A cycle cannot fit a one-version
	// batch. An independent version can still make progress.
	ids, n, blocked := retentionBatch([]int64{1, 2, 3, 4, 5}, map[int64][]int64{1: {2}, 2: {6}, 3: {4}, 4: {3}}, 1)
	if n != 3 || blocked != 2 || len(ids) != 1 || ids[0] != 5 {
		t.Fatalf("%v %d %d", ids, n, blocked)
	}
	ids, _, _ = retentionBatch([]int64{1, 2}, map[int64][]int64{1: {2}}, 1)
	if len(ids) != 1 || ids[0] != 2 {
		t.Fatalf("parent selected before dependent: %v", ids)
	}
}
