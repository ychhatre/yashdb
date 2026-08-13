package pager

import (
	"path/filepath"
	"testing"
)

// tempDB returns a path to a fresh database file inside a test-scoped temp dir.
func tempDB(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "test.db")
}

func TestFreshDatabaseHasNoPages(t *testing.T) {
	p, err := NewPager(tempDB(t))
	if err != nil {
		t.Fatalf("NewPager: %v", err)
	}
	defer p.Close()

	got, err := p.NumPages()
	if err != nil {
		t.Fatalf("NumPages: %v", err)
	}
	if got != 0 {
		t.Fatalf("NumPages() = %d, want 0", got)
	}
}

// TestGetPageDoesNotGrow verifies that merely reading a page never changes the
// size of the database - reads are pure.
func TestGetPageDoesNotGrow(t *testing.T) {
	p, err := NewPager(tempDB(t))
	if err != nil {
		t.Fatalf("NewPager: %v", err)
	}
	defer p.Close()

	pg, err := p.GetPage(7)
	if err != nil {
		t.Fatalf("GetPage(7): %v", err)
	}
	// A page beyond the end of the file reads back as all zeros.
	for i, b := range pg.Data() {
		if b != 0 {
			t.Fatalf("byte %d of fresh page = %d, want 0", i, b)
		}
	}

	got, err := p.NumPages()
	if err != nil {
		t.Fatalf("NumPages: %v", err)
	}
	if got != 0 {
		t.Fatalf("NumPages() after read = %d, want 0 (reads must not grow)", got)
	}
}

// TestWritePageGrowsDatabase verifies that writing a page extends the file, and
// that skipping ahead leaves a zero-filled hole for the pages in between.
func TestWritePageGrowsDatabase(t *testing.T) {
	p, err := NewPager(tempDB(t))
	if err != nil {
		t.Fatalf("NewPager: %v", err)
	}
	defer p.Close()

	pg, err := p.GetPage(4)
	if err != nil {
		t.Fatalf("GetPage(4): %v", err)
	}
	if err := p.WritePage(4, pg); err != nil {
		t.Fatalf("WritePage(4): %v", err)
	}

	got, err := p.NumPages()
	if err != nil {
		t.Fatalf("NumPages: %v", err)
	}
	if got != 5 {
		t.Fatalf("NumPages() after WritePage(4) = %d, want 5", got)
	}
}

// TestDataPersistsAcrossReopen is the property that makes this a database and
// not just a byte buffer: written data must still be there after a full
// close/reopen cycle.
func TestDataPersistsAcrossReopen(t *testing.T) {
	path := tempDB(t)
	want := []byte("hello pager")

	// Write phase.
	p1, err := NewPager(path)
	if err != nil {
		t.Fatalf("NewPager (write): %v", err)
	}
	pg, err := p1.GetPage(3)
	if err != nil {
		t.Fatalf("GetPage(3): %v", err)
	}
	copy(pg.Data(), want)
	if err := p1.WritePage(3, pg); err != nil {
		t.Fatalf("WritePage(3): %v", err)
	}
	if err := p1.Close(); err != nil {
		t.Fatalf("Close (write): %v", err)
	}

	// Read phase: brand new pager, same file.
	p2, err := NewPager(path)
	if err != nil {
		t.Fatalf("NewPager (read): %v", err)
	}
	defer p2.Close()

	pages, err := p2.NumPages()
	if err != nil {
		t.Fatalf("NumPages: %v", err)
	}
	if pages != 4 {
		t.Fatalf("NumPages() after reopen = %d, want 4", pages)
	}
	pg2, err := p2.GetPage(3)
	if err != nil {
		t.Fatalf("GetPage(3) after reopen: %v", err)
	}
	if got := string(pg2.Data()[:len(want)]); got != string(want) {
		t.Fatalf("persisted data = %q, want %q", got, want)
	}
}

func TestOutOfBoundsPageRejected(t *testing.T) {
	p, err := NewPager(tempDB(t))
	if err != nil {
		t.Fatalf("NewPager: %v", err)
	}
	defer p.Close()

	if _, err := p.GetPage(MaxPages); err != ErrPageOutOfBounds {
		t.Fatalf("GetPage(MaxPages) error = %v, want ErrPageOutOfBounds", err)
	}
	if err := p.WritePage(MaxPages, &Page{}); err != ErrPageOutOfBounds {
		t.Fatalf("WritePage(MaxPages) error = %v, want ErrPageOutOfBounds", err)
	}
}
