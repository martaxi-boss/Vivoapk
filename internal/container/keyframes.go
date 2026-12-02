// Adapted from Polyfin v0.100.1 internal/container/keyframes.go.
// Copyright (c) 2026 moodiness and contributors; MIT, third_party/polyfin/LICENSE.
// Package container reads what remote media files' containers index, with
// a few large reads and never the media itself: the keyframes of Matroska
// and MP4 files, and the tracks, subtitle blocks and attachments of
// Matroska files.
package container

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

// Reader reads a file at an offset; *source.Source is one. Every call may
// be a network round trip, so the file is read in large spans.
type Reader interface {
	ReadAt(ctx context.Context, p []byte, off int64) (int, error)
}

// ErrNoIndex reports a file without a usable index.
var ErrNoIndex = errors.New("no usable container index")

// ErrUnreadable reports a file that cannot be read as its container says,
// whatever host serves it: an index or structure that contradicts itself,
// content that does not decode, or sizes past the bounds kept against
// hostile files. Errors of the host or the network never are.
var ErrUnreadable = errors.New("unreadable container")

// errInvalid reports an index that contradicts itself or its file.
var errInvalid = fmt.Errorf("invalid container index: %w", ErrUnreadable)

const (
	// window is how much is read at once when a few bytes are needed:
	// element and box headers come in groups, and a source fetches whole
	// blocks anyway.
	window = 256 << 10
	// maxIndex bounds what is allocated for one index structure, Cues or
	// a sample table, so that a hostile file cannot exhaust memory.
	maxIndex = 64 << 20
	// maxKeyframes bounds the keyframes read from one index, which a few
	// bytes of a file may claim: every one of a huge number of samples.
	// Three hours of video whose every frame is a keyframe, at 60 frames
	// a second, have 648,000; this many last 4 h 51 min so, and 12 days
	// with a keyframe a second. What is built to read an index, kept of
	// it and saved follows this bound, not a count a file declares.
	maxKeyframes = 1 << 20
	// maxTopLevel bounds the top-level elements or boxes walked to find
	// the index: a few come before it, and each may cost a read.
	maxTopLevel = 64
)

// Keyframes returns the presentation times of the first video track's
// keyframes a decoder can start from, ascending and without duplicates, as
// FFmpeg reports them. size is the file size.
func Keyframes(ctx context.Context, r Reader, size int64) ([]time.Duration, error) {
	return keyframes(ctx, r, size, window)
}

// keyframes is Keyframes with the size of the reads made for small spans,
// which tests lower to count the reads a large file would take.
func keyframes(ctx context.Context, r Reader, size, window int64) ([]time.Duration, error) {
	f := &file{ctx: ctx, r: r, size: size, window: window}
	head, err := f.span(0, min(size, 8))
	if err != nil {
		return nil, err
	}
	var times []time.Duration
	switch {
	case bytes.HasPrefix(head, ebmlMagic):
		times, err = readMatroska(f)
	case len(head) == 8 && topLevelBoxes[string(head[4:8])]:
		times, err = readMP4(f)
	default:
		return nil, ErrNoIndex
	}
	if err != nil {
		return nil, err
	}
	slices.Sort(times)
	return slices.Compact(times), nil
}

// file reads a Reader through the last two spans read, so that the many
// small reads of headers make few calls, even when they alternate between
// the start of the file and its end.
type file struct {
	ctx    context.Context
	r      Reader
	size   int64
	window int64
	// spans holds the last two spans read, the latest used first. Their
	// bytes are never written to once read, so the slices handed out stay
	// valid when they are replaced.
	spans [2]held
}

// held is a span read from the file.
type held struct {
	start int64
	data  []byte
}

// spanStep is the first step of a span read: what a source fetches as one
// block.
const spanStep = 1 << 20

// span returns the n bytes at off, from a span held when one has them,
// else from a read of at least a window. Near the end of the file the
// read is the file's last window: indexes written after the media often
// come in pieces there, a SeekHead after the Cues it points to. A read
// longer than spanStep is made in steps, into a buffer that doubles as
// they arrive: what is held for a file follows what its host sent, a step
// or twice that, not the length the file declares.
func (f *file) span(off, n int64) ([]byte, error) {
	if off < 0 || n < 0 || off > f.size || n > f.size-off {
		return nil, fmt.Errorf("reading %d bytes at %d of %d: %w", n, off, f.size, io.ErrUnexpectedEOF)
	}
	for i, h := range f.spans {
		if off >= h.start && off+n <= h.start+int64(len(h.data)) {
			f.spans[0], f.spans[i] = h, f.spans[0]
			return h.data[off-h.start:][:n], nil
		}
	}
	start, length := off, max(n, f.window)
	if length > f.size-off {
		start = max(0, f.size-length)
		length = f.size - start
	}
	p := make([]byte, min(length, spanStep))
	for read := int64(0); ; {
		got, err := f.r.ReadAt(f.ctx, p[read:], start+read)
		if read += int64(got); read < int64(len(p)) {
			if err == nil || errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return nil, fmt.Errorf("reading %d bytes at %d: %w", length, start, err)
		}
		if read == length {
			break
		}
		grown := make([]byte, min(length, 2*read))
		copy(grown, p)
		p = grown
	}
	f.spans[1], f.spans[0] = f.spans[0], held{start: start, data: p}
	return p[off-start:][:n], nil
}

// duration converts ticks of a timescale to a duration, failing rather
// than overflowing.
func duration(ticks int64, timescale uint32) (time.Duration, error) {
	if timescale == 0 {
		return 0, fmt.Errorf("zero timescale: %w", errInvalid)
	}
	seconds, rest := ticks/int64(timescale), ticks%int64(timescale)
	if seconds > maxSeconds || seconds < -maxSeconds {
		return 0, fmt.Errorf("time %d/%d out of range: %w", ticks, timescale, errInvalid)
	}
	return time.Duration(seconds)*time.Second + time.Duration(rest*int64(time.Second)/int64(timescale)), nil
}

// maxSeconds is the furthest a duration reaches, with room for the
// fraction added to it.
const maxSeconds = int64(1<<63-1)/int64(time.Second) - 1
