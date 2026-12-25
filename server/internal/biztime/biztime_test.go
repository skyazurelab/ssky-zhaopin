package biztime

import (
	"testing"
	"time"
)

func TestDayStartUTCUsesCSTCalendarDay(t *testing.T) {
	cases := []struct {
		name string
		now  time.Time
		want string
	}{
		{
			name: "just after CST midnight",
			now:  time.Date(2026, 12, 22, 16, 30, 0, 0, time.UTC),
			want: "2026-12-22 16:00:00",
		},
		{
			name: "just before CST midnight",
			now:  time.Date(2026, 12, 22, 15, 59, 59, 0, time.UTC),
			want: "2026-12-21 16:00:00",
		},
		{
			name: "midday UTC is same CST day",
			now:  time.Date(2026, 12, 22, 4, 0, 0, 0, time.UTC),
			want: "2026-12-21 16:00:00",
		},
	}
	for _, tc := range cases {
		got := DayStartUTC(tc.now).Format(DBLayout)
		if got != tc.want {
			t.Fatalf("%s: DayStartUTC(%s) = %s, want %s", tc.name, tc.now, got, tc.want)
		}
	}
}
