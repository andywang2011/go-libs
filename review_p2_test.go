package libs_test

import (
	"os"
	"strings"
	"testing"

	"github.com/andywang2011/go-libs/jsonmap"
)

// B1: unauthenticated CBC is no longer offered.
func TestB1_NoCBCPackage(t *testing.T) {
	if _, err := os.Stat("cryptox/aesx"); !os.IsNotExist(err) {
		t.Fatal("cryptox/aesx still exists")
	}
}

// B37: the JSON column type does not pull GORM into every user of this module.
func TestB37_NoGormDependency(t *testing.T) {
	mod, err := os.ReadFile("go.mod")
	if err != nil || strings.Contains(string(mod), "gorm.io") {
		t.Fatalf("go.mod still requires gorm (err=%v)", err)
	}
	if got := (jsonmap.JSONMap{}).GormDataType(); got != "json" {
		t.Fatalf("GormDataType=%q", got)
	}
}
