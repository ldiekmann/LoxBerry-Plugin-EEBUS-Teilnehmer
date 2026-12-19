package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

const (
	journalName        = "eebus-regelprotokoll.csv"
	journalArchiveName = "eebus-regelprotokoll-archiv.csv"
	journalMaxBytes    = 8 * 1024 * 1024
)

var journalHeader = []string{"zeit_utc", "richtung", "ereignis", "leistung_w", "zustand", "messwert_empfangen_utc", "gueltig_bis_utc", "gegenstelle_ski"}

type journal struct {
	path  string
	mu    sync.Mutex
	fault bool
}

type journalRecord struct {
	at                             time.Time
	direction, event, watts, state string
	sampleAt, until                time.Time
	peer                           string
}

func csvTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func csvWatts(watts float64) string {
	return strconv.FormatFloat(watts, 'f', -1, 64)
}

func (j *journal) append(r journalRecord) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.write(r); err != nil {
		if !j.fault {
			fmt.Fprintf(os.Stderr, "Regelprotokoll: %v\n", err)
		}
		j.fault = true
	}
}

func (j *journal) write(r journalRecord) error {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	_ = writer.Write([]string{csvTime(r.at), r.direction, r.event, r.watts, r.state, csvTime(r.sampleAt), csvTime(r.until), r.peer})
	writer.Flush()

	file, err := os.OpenFile(j.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	size := info.Size()
	if size > 0 && size+int64(buf.Len()) > journalMaxBytes {
		if err := file.Close(); err != nil {
			return err
		}
		if err := os.Rename(j.path, j.archivePath()); err != nil {
			return err
		}
		next, err := os.OpenFile(j.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
		if err != nil {
			return err
		}
		file, size = next, 0
	}
	row := buf.Bytes()
	if size == 0 {
		var first bytes.Buffer
		header := csv.NewWriter(&first)
		_ = header.Write(journalHeader)
		header.Flush()
		_, _ = first.Write(row)
		row = first.Bytes()
	}
	if _, err := file.Write(row); err != nil {
		_ = file.Truncate(size)
		return err
	}
	return file.Sync()
}

func (j *journal) archivePath() string {
	return filepath.Join(filepath.Dir(j.path), journalArchiveName)
}

func (j *journal) open(archived bool) (*os.File, int64, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	path := j.path
	if archived {
		path = j.archivePath()
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, 0, err
	}
	return file, info.Size(), nil
}

func (j *journal) failed() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.fault
}

func (j *journal) sample(at time.Time, kind, direction string, value emsValue, after time.Time) {
	r := journalRecord{at: at, direction: direction, event: kind, state: "messwert_fehlt"}
	if !value.Received.IsZero() && !value.Received.Before(at.Add(-time.Minute)) &&
		!value.Received.After(at) && value.Received.After(after) {
		r.watts, r.sampleAt, r.state = csvWatts(value.Watts), value.Received, "empfangen"
	}
	j.append(r)
}

type measurementWindow struct {
	next, until, last time.Time
}

func (w *measurementWindow) advance(now time.Time, active bool, lastInstruction time.Time) (time.Time, bool) {
	const followUp = 10 * time.Minute
	if active {
		w.until = now.Add(followUp)
	} else if !lastInstruction.IsZero() {
		instructionEnd := lastInstruction.Add(followUp)
		if instructionEnd.After(w.until) {
			w.until = instructionEnd
		}
	}
	if w.until.IsZero() || now.After(w.until) {
		w.next = time.Time{}
		return time.Time{}, false
	}
	if w.next.IsZero() {
		w.next, w.last = now.Add(time.Minute), now
		return time.Time{}, false
	}
	if now.Before(w.next) {
		return time.Time{}, false
	}
	previous := w.last
	w.last, w.next = now, now.Add(time.Minute)
	return previous, true
}

func (b *bridge) runJournal(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var previous [2]string
	var window measurementWindow
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			state := b.state(now)
			active := false
			for i, limit := range [...]limitView{state.LPC, state.LPP} {
				direction := [...]string{"LPC", "LPP"}[i]
				key := effectiveWatts(limit) + "/" + limit.Reason + "/" + string(limit.OperatingState)
				if key != previous[i] {
					r := journalRecord{at: now, direction: direction, event: "wirksame_vorgabe",
						state: limit.Reason, peer: state.PeerSKI}
					if limit.Valid && limit.Active {
						r.watts = effectiveWatts(limit)
						if limit.Fallback {
							r.state = "ersatzwert_" + limit.Reason
						}
					} else if limit.Valid {
						r.state = "freigegeben"
					}
					b.journal.append(r)
					previous[i] = key
				}
				active = active || (limit.Valid && limit.Active && !limit.Fallback)
			}
			b.mu.Lock()
			net, power := b.ems[emsNetIndex], b.ems[emsPowerIndex]
			lastInstruction := b.lastJournalInstruction
			b.mu.Unlock()
			if lastSample, due := window.advance(now, active, lastInstruction); due {
				b.journal.sample(now, "netzleistung_minutenwert", "", net, lastSample)
				b.journal.sample(now, "ems_leistung_minutenwert", "", power, lastSample)
			}
		}
	}
}
