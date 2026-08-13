/*
Package pager is the lowest layer of the database that touches disk.

It presents the database file as an array of fixed-size pages. Upper layers
never read or write the file directly; they ask the pager for "page N", get
those bytes, change them, and hand them back to be written.

The Pager holds nothing but the open file. Everything else - how many pages
exist, the contents of a page - is derived from the file on demand. There is no
in-memory cache here yet; that arrives later as a separate buffer-pool layer.
*/
package pager

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	/*
		PageSize is the size of every page. 4 KB matches the typical OS memory
		and disk block size, so writing one page tends to map to a single
		physical block write (no expensive read-modify-write of a partial block).
	*/
	PageSize = 4096

	/*
		MaxPages caps how many distinct pages a single database may address.
		It's a safety bound so a bogus page number can't seek to an absurd offset.
	*/
	MaxPages = 1 << 20 // ~1M pages => 4 GB max file
)

/*
ErrPageOutOfBounds is returned when a caller asks for a page number that the
pager refuses to serve (beyond MaxPages).
*/
var ErrPageOutOfBounds = errors.New("pager: page number out of bounds")

/*
Page is a single fixed-size block of the database, held in memory.

Callers read and write through Data(). A Page is a detached copy: changing its
bytes does nothing on disk until it is handed to WritePage.
*/
type Page struct {
	data [PageSize]byte
}

/*
Data returns the page's bytes as a mutable slice backed by the page itself.
Writing into this slice changes the in-memory page in place.
*/
func (pg *Page) Data() []byte { return pg.data[:] }

/*
Pager manages a single database file, exposing it as fixed-size pages. Its only
state is the open file; page count and page contents are read from disk.
*/
type Pager struct {
	file *os.File
}

/*
NewPager is the pager's constructor. It opens (or creates) the database file at
path and returns a Pager for it, validating that an existing file is an exact
multiple of PageSize and refusing to open it otherwise (we treat a partial final
page as corruption).
*/
func NewPager(path string) (*Pager, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}

	if size := info.Size(); size%PageSize != 0 {
		f.Close()
		return nil, fmt.Errorf("pager: file size %d is not a multiple of page size %d (corrupt db?)", size, PageSize)
	}

	return &Pager{file: f}, nil
}

/*
NumPages reports how many pages the database currently spans, computed from the
file's size on disk.
*/
func (p *Pager) NumPages() (uint32, error) {
	info, err := p.file.Stat()
	if err != nil {
		return 0, err
	}
	return uint32(info.Size() / PageSize), nil
}

/*
GetPage reads page num from disk and returns it. Reading a page at or beyond the
end of the file is not an error: you get a fresh zero-filled page. Reading never
grows the file - only WritePage does that.
*/
func (p *Pager) GetPage(num uint32) (*Page, error) {
	if num >= MaxPages {
		return nil, ErrPageOutOfBounds
	}

	pg := &Page{}
	_, err := p.file.ReadAt(pg.data[:], int64(num)*PageSize)
	/*
		A short read or EOF means this page isn't fully on disk yet - it's a
		brand-new page, so the zero-filled buffer is exactly what we want.
		Any other error is a real failure.
	*/
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, fmt.Errorf("pager: read page %d: %w", num, err)
	}
	return pg, nil
}

/*
WritePage writes pg to page num on disk. Writing past the current end of the
file grows it (any skipped pages become a hole that reads back as zeros). This
does not fsync; call Flush to force the write to durable storage.
*/
func (p *Pager) WritePage(num uint32, pg *Page) error {
	if num >= MaxPages {
		return ErrPageOutOfBounds
	}
	if _, err := p.file.WriteAt(pg.data[:], int64(num)*PageSize); err != nil {
		return fmt.Errorf("pager: write page %d: %w", num, err)
	}
	return nil
}

/*
Flush forces previously written pages to durable storage via fsync, so the data
survives a crash or power loss after this call returns.
*/
func (p *Pager) Flush() error {
	return p.file.Sync()
}

/*
Close flushes pending writes and releases the underlying file.
*/
func (p *Pager) Close() error {
	if err := p.file.Sync(); err != nil {
		p.file.Close()
		return err
	}
	return p.file.Close()
}
