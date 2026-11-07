package mapping

import (
	"testing"
	"time"
)

func TestStringPointer(t *testing.T) {
	if got := StringPointer(""); got != nil {
		t.Fatalf("StringPointer(\"\") = %v, want nil", got)
	}
	value := "team"
	got := StringPointer(value)
	if got == nil || *got != value {
		t.Fatalf("StringPointer(%q) = %v", value, got)
	}
}

func TestPointerString(t *testing.T) {
	if got := PointerString(nil); got != "" {
		t.Fatalf("PointerString(nil) = %q, want empty", got)
	}
	value := "team"
	if got := PointerString(&value); got != value {
		t.Fatalf("PointerString(%q) = %q", value, got)
	}
}

func TestTimeRFC3339(t *testing.T) {
	in := time.Date(2026, 11, 4, 15, 30, 0, 0, time.FixedZone("local", -5*60*60))
	if got, want := TimeRFC3339(in), "2026-11-04T20:30:00Z"; got != want {
		t.Fatalf("TimeRFC3339() = %q, want %q", got, want)
	}
}
