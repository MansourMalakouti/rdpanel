package db

import (
	"context"
	"database/sql/driver"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"modernc.org/sqlite"
)

func init() {
	// In the synctest bubble this advances virtual time past the query deadline
	// while SQLite holds a read snapshot, before QueryContext returns any Rows.
	sqlite.MustRegisterScalarFunction("test_slow_column", 0, func(*sqlite.FunctionContext, []driver.Value) (driver.Value, error) {
		time.Sleep(2 * time.Second)
		return int64(1), nil
	})
}

// Regression for #54. A canceled read must not leave a statement pinning
// the WAL, even if database/sql never received a Rows it could close.
func TestCanceledReadReleasesWAL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panel.db")
	w, err := Open(t.Context(), path, Options{MaxOpenConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if _, err := w.Exec("CREATE TABLE sample(x); INSERT INTO sample VALUES (1),(2)"); err != nil {
		t.Fatal(err)
	}

	synctest.Test(t, func(t *testing.T) {
		r, err := Open(t.Context(), path, Options{MaxOpenConns: 1})
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		rows, err := r.QueryContext(ctx, "SELECT x, test_slow_column() FROM sample")
		if rows != nil {
			rows.Close()
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("read: got %v, want deadline exceeded", err)
		}
		if _, err := w.Exec("UPDATE sample SET x=x+1"); err != nil {
			t.Fatal(err)
		}
		var busy, frames, copied int
		if err := w.QueryRow("PRAGMA wal_checkpoint(PASSIVE)").Scan(&busy, &frames, &copied); err != nil {
			t.Fatal(err)
		}
		if busy != 0 || frames <= 0 || copied != frames {
			t.Fatalf("WAL pinned after canceled read: busy=%d frames=%d checkpointed=%d", busy, frames, copied)
		}
	})
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path + "-wal"); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() != 0 {
			t.Errorf("WAL still holds %d bytes after last close", info.Size())
		}
	}
}

// A burst can grow the WAL past the automatic checkpoint threshold. After
// a successful checkpoint, the next writer should reclaim excess space.
func TestWALReclaimsSpaceAfterBurst(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panel.db")
	d, err := Open(t.Context(), path, Options{MaxOpenConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	size := func() int64 {
		t.Helper()
		info, err := os.Stat(path + "-wal")
		if err != nil {
			t.Fatal(err)
		}
		return info.Size()
	}
	if _, err := d.Exec("CREATE TABLE sample(x); INSERT INTO sample VALUES (zeroblob(?))", 10<<20); err != nil {
		t.Fatal(err)
	}
	before := size()
	if _, err := d.Exec("INSERT INTO sample VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	if after := size(); after >= before || after > 8<<20 {
		t.Fatalf("oversized WAL retained after reuse: before=%d after=%d", before, after)
	}
}
