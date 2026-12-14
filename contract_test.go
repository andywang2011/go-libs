package libs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/andywang2011/go-libs/hash"
	"github.com/andywang2011/go-libs/jsonmap"
	"github.com/andywang2011/go-libs/timex"
	"github.com/andywang2011/go-libs/types"
)

func TestJSONMap_NullColumnAndNullJSON(t *testing.T) {
	m := jsonmap.JSONMap{"a": 1}
	if err := m.Scan(nil); err != nil || m != nil {
		t.Fatalf("NULL column: m=%v err=%v", m, err)
	}
	m = jsonmap.JSONMap{"a": 1}
	if err := json.Unmarshal([]byte("null"), &m); err != nil || m != nil {
		t.Fatalf("null json: m=%v err=%v", m, err)
	}
	m = jsonmap.JSONMap{"keep": true}
	if err := m.Scan([]byte("{bad")); err == nil || m["keep"] != true {
		t.Fatalf("bad json must error and leave the map alone: %v %v", m, err)
	}
	if err := m.Scan(42); err == nil {
		t.Fatal("unsupported type must error")
	}
}

func TestJSONTime_NullHandling(t *testing.T) {
	var jt timex.JSONTime
	if err := jt.Scan(nil); err != nil {
		t.Fatalf("NULL column: %v", err)
	}
	orig := timex.JSONTime(time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC))
	jt = orig
	if err := json.Unmarshal([]byte("null"), &jt); err != nil || jt != orig {
		t.Fatalf("null json must be a no-op: %v %v", jt, err)
	}
	if err := json.Unmarshal([]byte(`"garbage"`), &jt); err == nil || jt != orig {
		t.Fatal("bad input must error and keep the old value")
	}
}

func TestSet_ZeroValueUsable(t *testing.T) {
	var s types.Set[string]
	s.Add("x")
	if !s.Has("x") || s.Size() != 1 {
		t.Fatal("zero Set must accept Add")
	}
}

func TestHMACSHA256Equal(t *testing.T) {
	k, m := []byte("k"), []byte("m")
	tag := hash.HMACSHA256(k, m)
	if !hash.HMACSHA256Equal(k, m, tag) || hash.HMACSHA256Equal(k, m, tag[:5]) || hash.HMACSHA256Equal([]byte("x"), m, tag) {
		t.Fatal("HMACSHA256Equal wrong")
	}
}
