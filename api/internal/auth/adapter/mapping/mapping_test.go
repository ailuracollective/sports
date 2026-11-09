package mapping

import (
	"testing"
	"time"
)

func TestTimeRFC3339(t *testing.T) {
	in := time.Date(2026, 11, 4, 15, 30, 0, 0, time.FixedZone("local", -5*60*60))
	if got, want := TimeRFC3339(in), "2026-11-04T20:30:00Z"; got != want {
		t.Fatalf("TimeRFC3339() = %q, want %q", got, want)
	}
}
