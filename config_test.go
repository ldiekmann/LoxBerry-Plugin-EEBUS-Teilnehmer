package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFailsafeConfigValidation(t *testing.T) {
	for _, tc := range []struct {
		hours int
		valid bool
	}{
		{0, false},
		{1, false},
		{2, true},
		{12, true},
		{24, true},
		{25, false},
	} {
		c := defaults()
		c.FailsafeHours = tc.hours
		if got := c.validate() == nil; got != tc.valid {
			t.Errorf("FailsafeHours=%d: valid=%t, want %t", tc.hours, got, tc.valid)
		}
	}
}

func TestLegacyConfigMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"HeartbeatSeconds":3600,"MaxLimitSeconds":7200,"FallbackLPC":4200,"FallbackLPP":-1,"Topic":"test/eebus"}`), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.FailsafeHours != 2 || c.FallbackLPC != 4200 || c.FallbackLPP != -1 || c.Topic != "test/eebus" || c.fallbackConfigured() {
		t.Fatalf("legacy values changed or missing fallback accepted: %+v", c)
	}
}
