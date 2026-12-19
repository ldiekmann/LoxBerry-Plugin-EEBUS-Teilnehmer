package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHeartbeatConfigValidation(t *testing.T) {
	for _, tc := range []struct {
		seconds int
		valid   bool
	}{
		{0, false},
		{9, false},
		{10, true},
		{60, true},
		{120, true},
		{121, false},
		{3600, false},
	} {
		c := defaults()
		c.HeartbeatSeconds = tc.seconds
		if got := c.validate() == nil; got != tc.valid {
			t.Errorf("HeartbeatSeconds=%d: valid=%t, want %t",
				tc.seconds, got, tc.valid)
		}
	}
}

func TestLegacyHeartbeatConfigMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	if err := os.WriteFile(path, []byte(`{"HeartbeatSeconds":3600}`), 0600); err != nil {
		t.Fatal(err)
	}

	c, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}

	if c.HeartbeatSeconds != maxHeartbeatSeconds {
		t.Fatalf("HeartbeatSeconds=%d, want %d",
			c.HeartbeatSeconds, maxHeartbeatSeconds)
	}
}
