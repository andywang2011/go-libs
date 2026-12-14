package timex_test

import (
	"testing"
	"time"

	"github.com/andywang2011/go-libs/timex"
)

// I18-003: the zone-less wire format is UTC on both directions, whatever the
// host timezone is.
func TestJSONTimeWireFormatIsUTC(t *testing.T) {
	var jt timex.JSONTime
	if err := jt.UnmarshalJSON([]byte(`"2020-01-01 00:00:00"`)); err != nil {
		t.Fatal(err)
	}
	if !time.Time(jt).Equal(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("parsed %v", time.Time(jt))
	}
	east := time.Date(2020, 1, 1, 8, 0, 0, 0, time.FixedZone("e", 8*3600))
	b, err := timex.JSONTime(east).MarshalJSON()
	if err != nil || string(b) != `"2020-01-01 00:00:00"` {
		t.Fatalf("marshal = %s %v", b, err)
	}
}

func TestJSONTimeScanTextColumns(t *testing.T) {
	for _, in := range []any{"2024-05-06 07:08:09", []byte("2024-05-06 07:08:09")} {
		var jt timex.JSONTime
		if err := jt.Scan(in); err != nil {
			t.Fatalf("%T: %v", in, err)
		}
		if jt.String() != "2024-05-06 07:08:09" {
			t.Fatalf("%T: %s", in, jt)
		}
	}
	var jt timex.JSONTime
	if err := jt.Scan("garbage"); err == nil {
		t.Fatal("garbage accepted")
	}
}
