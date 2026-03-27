package main

import (
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

var (
	readersMu     sync.Mutex
	atomicReaders atomic.Value
)

type reader struct {
	kind ArchiveKind
	open ReaderFn
	ext  string
}

type ReaderFn func(string) ([]os.File, error)

type ArchiveKind string

const (
	ZIP ArchiveKind = "zip"
	Tar ArchiveKind = "tar"
)

func Open(name string) ([]os.File, error) {
	r := find(name)
	return r.open(name)
}

func RegisterReader(kind, ext string, r ReaderFn) {
	readersMu.Lock()
	defer readersMu.Unlock()

	rs, _ := atomicReaders.Load().([]reader)
	atomicReaders.Store(append(rs, reader{kind: ArchiveKind(kind), open: r, ext: ext}))
}

func find(name string) reader {
	rs := atomicReaders.Load().([]reader)
	ext := filepath.Ext(name)
	for _, r := range rs {
		if r.ext == ext {
			return r
		}
	}

	log.Fatalf("Correct archive reader was not found for file extension: %q\n", ext)
	return reader{}
}
