package main

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestJournalRotatesAndExportsBothFiles(t *testing.T) {
	j := &journal{path: filepath.Join(t.TempDir(), journalName)}
	legacy := bytes.Repeat([]byte("x"), journalMaxBytes+1)
	if err := os.WriteFile(j.path, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	j.append(journalRecord{event: "neuer_eintrag"})
	handler := newAdmin(&bridge{journal: j}, "", make(chan struct{}), nil)

	for _, test := range []struct {
		mode, name string
	}{
		{"regel-csv", journalName},
		{"regel-csv-archiv", journalArchiveName},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/?protokoll="+test.mode, nil))
		if response.Code != http.StatusOK || response.Header().Get("Content-Disposition") != `attachment; filename="`+test.name+`"` {
			t.Fatalf("CSV %s: %d %v", test.mode, response.Code, response.Header())
		}
		if test.name == journalArchiveName {
			if !bytes.Equal(response.Body.Bytes(), legacy) {
				t.Fatal("rotation changed the previous journal")
			}
			continue
		}
		rows, err := csv.NewReader(response.Body).ReadAll()
		if err != nil || len(rows) != 2 || rows[0][0] != journalHeader[0] || rows[1][2] != "neuer_eintrag" {
			t.Fatalf("unexpected CSV rows: %v, %v", rows, err)
		}
	}
}

func TestJournalSamplesDoNotReuseOldReadings(t *testing.T) {
	path := filepath.Join(t.TempDir(), journalName)
	first := &journal{path: path}
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	sample := emsValue{Watts: -350, Received: now.Add(-time.Second)}
	first.sample(now, "netzleistung_minutenwert", "", sample, now.Add(-time.Minute))
	second := &journal{path: path}
	second.sample(now.Add(time.Minute), "netzleistung_minutenwert", "", sample, now)
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("unexpected CSV rows: %v, %v", rows, err)
	}
	if rows[1][3] != "-350" || rows[1][5] == "" || rows[2][3] != "" || rows[2][4] != "messwert_fehlt" {
		t.Fatalf("stale network power was reused: %v", rows)
	}
}

func TestMeasurementWindowSkipsIdleAndRunsThroughFollowUp(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	var w measurementWindow
	for _, test := range []struct {
		minute         int
		active, sample bool
	}{
		{0, false, false},
		{1, true, false},
		{2, true, true},
		{3, false, true},
		{12, false, true},
		{13, false, false},
		{60, false, false},
	} {
		if _, due := w.advance(now.Add(time.Duration(test.minute)*time.Minute), test.active, time.Time{}); due != test.sample {
			t.Fatalf("minute %d: sample=%t, want %t", test.minute, due, test.sample)
		}
	}
}
