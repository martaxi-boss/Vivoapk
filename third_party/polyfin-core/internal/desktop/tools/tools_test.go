package tools

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ulikunitz/xz"
)

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range files {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(0o755)
		f, err := w.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type entry struct {
	name, content, link string
}

func tarXZOf(t *testing.T, entries []entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	x, err := xz.NewWriter(&buf)
	if err != nil {
		t.Fatal(err)
	}
	w := tar.NewWriter(x)
	for _, e := range entries {
		header := &tar.Header{Name: e.name, Mode: 0o755, Size: int64(len(e.content)), Typeflag: tar.TypeReg}
		if e.link != "" {
			header = &tar.Header{Name: e.name, Mode: 0o777, Typeflag: tar.TypeSymlink, Linkname: e.link}
		}
		if err := w.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if e.link == "" {
			if _, err := w.Write([]byte(e.content)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := x.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fake serves archives by path, counting the requests.
type fake struct {
	*httptest.Server
	mu       sync.Mutex
	files    map[string][]byte
	requests atomic.Int32
}

func newFake(t *testing.T, files map[string][]byte) *fake {
	f := &fake{files: files}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.requests.Add(1)
		f.mu.Lock()
		body, ok := f.files[r.URL.Path]
		f.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(f.Close)
	return f
}

func pin(url string, body []byte, format string) File {
	sum := sha256.Sum256(body)
	return File{URL: url, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(body)), Format: format}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Two archives of one program each, as macOS's, are downloaded with
// progress, checked, unpacked into bin, and not downloaded again.
func TestEnsureDownloadsChecksAndUnpacks(t *testing.T) {
	t.Parallel()
	ffmpeg := zipOf(t, map[string]string{"ffmpeg": "fake ffmpeg", "README": "left out"})
	ffprobe := zipOf(t, map[string]string{"ffprobe": "fake ffprobe"})
	server := newFake(t, map[string][]byte{"/ffmpeg.zip": ffmpeg, "/ffprobe.zip": ffprobe})
	first := pin(server.URL+"/ffmpeg.zip", ffmpeg, "zip")
	first.Into, first.Keep = "bin", []string{"ffmpeg"}
	second := pin(server.URL+"/ffprobe.zip", ffprobe, "zip")
	second.Into, second.Keep = "bin", []string{"ffprobe"}
	dir := t.TempDir()
	// An older version, removed once the new one is in place.
	if err := os.MkdirAll(filepath.Join(dir, "ffmpeg-8.1"), 0o700); err != nil {
		t.Fatal(err)
	}
	tools := Tools{Dir: dir, Client: server.Client(),
		Manifest: Manifest{Version: "9.1", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{first, second}}}

	var seen []int64
	var total int64
	paths, err := tools.Ensure(context.Background(), func(done, all int64) {
		seen = append(seen, done)
		total = all
	})
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if want := int64(len(ffmpeg) + len(ffprobe)); total != want || seen[len(seen)-1] != want {
		t.Errorf("progress ended at %d of %d, want %d", seen[len(seen)-1], total, want)
	}
	for i := 1; i < len(seen); i++ {
		if seen[i] < seen[i-1] {
			t.Fatalf("progress went back: %v", seen)
		}
	}
	if paths.FFmpeg != filepath.Join(dir, "ffmpeg-9.1", "bin", "ffmpeg") || read(t, paths.FFmpeg) != "fake ffmpeg" || read(t, paths.FFprobe) != "fake ffprobe" {
		t.Errorf("paths = %+v", paths)
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(paths.FFmpeg); err != nil || info.Mode().Perm()&0o100 == 0 {
			t.Errorf("ffmpeg is not executable: %v, %v", info, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "ffmpeg-9.1", "bin", "README")); !os.IsNotExist(err) {
		t.Errorf("a member left out was unpacked: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ffmpeg-8.1")); !os.IsNotExist(err) {
		t.Errorf("the older version was kept: %v", err)
	}
	requests := server.requests.Load()
	if again, err := tools.Ensure(context.Background(), nil); err != nil || again != paths {
		t.Fatalf("second Ensure: %+v, %v", again, err)
	}
	if server.requests.Load() != requests {
		t.Error("the second Ensure downloaded again")
	}
	// A new pin unpacks again.
	tools.Manifest.Files[0].SHA256 = strings.Repeat("0", 64)
	if _, ok := tools.Ready(); ok {
		t.Error("the tools of another checksum count as ready")
	}
}

// An archive whose checksum or size is not the pinned one is refused, and
// nothing is put in place.
func TestEnsureRefusesAWrongChecksum(t *testing.T) {
	t.Parallel()
	good := zipOf(t, map[string]string{"ffmpeg": "fake ffmpeg", "ffprobe": "fake ffprobe"})
	tampered := zipOf(t, map[string]string{"ffmpeg": "evil ffmpeg", "ffprobe": "evil ffprobe"})
	larger := append(append([]byte{}, good...), 0)
	server := newFake(t, map[string][]byte{"/tampered.zip": tampered, "/larger.zip": larger})
	for _, path := range []string{"/tampered.zip", "/larger.zip"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			file := pin(server.URL+path, good, "zip")
			file.Into = "bin"
			dir := t.TempDir()
			tools := Tools{Dir: dir, Client: server.Client(),
				Manifest: Manifest{Version: "9.1", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{file}}}
			_, err := tools.Ensure(context.Background(), nil)
			if !errors.Is(err, ErrChecksum) {
				t.Fatalf("Ensure = %v, want ErrChecksum", err)
			}
			entries, _ := os.ReadDir(dir)
			if len(entries) != 0 {
				t.Errorf("the refused download left %v", entries)
			}
			if _, ok := tools.Ready(); ok {
				t.Error("refused tools count as ready")
			}
		})
	}
}

// A server that answers 504, as GitHub did on 2026-11-08, is tried again
// until the file comes; one that keeps failing, or answers 404, is told
// as a failed download, not as a wrong checksum.
func TestEnsureRetriesPassingFailures(t *testing.T) {
	t.Parallel()
	good := zipOf(t, map[string]string{"ffmpeg": "fake ffmpeg", "ffprobe": "fake ffprobe"})
	for _, c := range []struct {
		name         string
		failures     int32
		code         int
		wantErr      string
		wantRequests int32
	}{
		{name: "504 twice", failures: 2, code: http.StatusGatewayTimeout, wantRequests: 3},
		{name: "504 always", failures: 100, code: http.StatusGatewayTimeout, wantErr: "the download failed (HTTP 504)", wantRequests: 4},
		{name: "404", failures: 100, code: http.StatusNotFound, wantErr: "the download failed (HTTP 404)", wantRequests: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if requests.Add(1) <= c.failures {
					w.WriteHeader(c.code)
					_, _ = w.Write([]byte("<html><body><h1>504 Gateway Time-out</h1></body></html>\n"))
					return
				}
				_, _ = w.Write(good)
			}))
			t.Cleanup(server.Close)
			file := pin(server.URL+"/ffmpeg.zip", good, "zip")
			file.Into = "bin"
			tools := Tools{Dir: t.TempDir(), Client: server.Client(),
				retryDelays: []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond},
				Manifest:    Manifest{Version: "9.1", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{file}}}
			_, err := tools.Ensure(context.Background(), nil)
			switch {
			case c.wantErr == "" && err != nil:
				t.Fatalf("Ensure: %v", err)
			case c.wantErr != "" && (err == nil || errors.Is(err, ErrChecksum) || !strings.Contains(err.Error(), c.wantErr)):
				t.Fatalf("Ensure = %v, want %q", err, c.wantErr)
			}
			if got := requests.Load(); got != c.wantRequests {
				t.Errorf("%d requests, want %d", got, c.wantRequests)
			}
		})
	}
}

// A shared Linux build: the top folder left out, the libraries and the
// links to them kept, the rest left out.
func TestEnsureUnpacksTarXZWithLinks(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need a privilege on Windows")
	}
	archive := tarXZOf(t, []entry{
		{name: "ffmpeg-n9/bin/ffmpeg", content: "ffmpeg"},
		{name: "ffmpeg-n9/bin/ffprobe", content: "ffprobe"},
		{name: "ffmpeg-n9/bin/ffplay", content: "left out"},
		{name: "ffmpeg-n9/lib/libavcodec.so.62.1", content: "library"},
		{name: "ffmpeg-n9/lib/libavcodec.so.62", link: "libavcodec.so.62.1"},
		{name: "ffmpeg-n9/doc/manual.html", content: "left out"},
	})
	server := newFake(t, map[string][]byte{"/ffmpeg.tar.xz": archive})
	file := pin(server.URL+"/ffmpeg.tar.xz", archive, "tar.xz")
	file.Strip, file.Keep = 1, []string{"bin/ffmpeg", "bin/ffprobe", "lib/"}
	dir := t.TempDir()
	tools := Tools{Dir: dir, Client: server.Client(),
		Manifest: Manifest{Version: "9.1", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{file}}}
	paths, err := tools.Ensure(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "ffmpeg-9.1")
	if read(t, paths.FFprobe) != "ffprobe" || read(t, filepath.Join(root, "lib", "libavcodec.so.62")) != "library" {
		t.Error("the programs or the linked library are not unpacked")
	}
	for _, out := range []string{"bin/ffplay", "doc/manual.html"} {
		if _, err := os.Stat(filepath.Join(root, out)); !os.IsNotExist(err) {
			t.Errorf("%s was unpacked", out)
		}
	}
}

// A member whose path leaves the folder is refused.
func TestEnsureRefusesAMemberLeavingTheFolder(t *testing.T) {
	t.Parallel()
	archive := tarXZOf(t, []entry{{name: "top/bin/ffmpeg", content: "x"}, {name: "top/lib/evil", link: "../../../outside"}})
	server := newFake(t, map[string][]byte{"/a.tar.xz": archive})
	file := pin(server.URL+"/a.tar.xz", archive, "tar.xz")
	file.Strip = 1
	tools := Tools{Dir: t.TempDir(), Client: server.Client(),
		Manifest: Manifest{Version: "9", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffmpeg", Files: []File{file}}}
	if _, err := tools.Ensure(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "leaves") {
		t.Fatalf("Ensure = %v", err)
	}
	if _, _, err := target(File{}, "../../etc/passwd"); err != nil {
		t.Fatalf("a cleaned path was refused: %v", err)
	}
}

// The programs a manifest names are in its folder.
func TestAManifestsProgramsStayInItsFolder(t *testing.T) {
	t.Parallel()
	file := File{URL: "https://example.invalid/a.zip", SHA256: strings.Repeat("0", 64), Format: "zip"}
	for _, program := range []string{"../bin/ffmpeg", "/usr/bin/ffmpeg", "bin/../../ffmpeg"} {
		m := Manifest{Version: "9", FFmpeg: program, FFprobe: "bin/ffprobe", Files: []File{file}}
		if err := m.validate(); err == nil {
			t.Errorf("ffmpeg %s was accepted", program)
		}
	}
	if err := (Manifest{Version: "9", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{file}}).validate(); err != nil {
		t.Errorf("validate = %v", err)
	}
}

// Links are kept to a name beside them: a link up and out of its folder,
// or a member written through a link, is refused, and nothing is written
// outside the folder the tools are unpacked in.
func TestEnsureKeepsLinkedMembersInTheirFolder(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need a privilege on Windows")
	}
	for name, entries := range map[string][]entry{
		"a folder linked to its parent": {
			{name: "top/bin", link: ".."},
			{name: "top/bin/ffmpeg", content: "outside"},
			{name: "top/bin/ffprobe", content: "outside"},
		},
		"a chain of links": {
			{name: "top/bin/ffmpeg", content: "ffmpeg"},
			{name: "top/bin/ffprobe", content: "ffprobe"},
			{name: "top/lib/a", link: ".."},
			{name: "top/lib/a/b", link: ".."},
			{name: "top/lib/a/b/c", link: ".."},
			{name: "top/lib/a/b/c/secret.key", content: "outside"},
		},
		"a link to the current folder": {
			{name: "top/bin/ffmpeg", content: "ffmpeg"},
			{name: "top/bin/ffprobe", content: "ffprobe"},
			{name: "top/lib/same", link: "."},
		},
		"a folder linked to a sibling": {
			{name: "top/lib/libavcodec.so.62", content: "library"},
			{name: "top/bin", link: "lib"},
			{name: "top/bin/ffmpeg", content: "ffmpeg"},
			{name: "top/bin/ffprobe", content: "ffprobe"},
		},
		"a file written over a link": {
			{name: "top/bin/ffmpeg", content: "ffmpeg"},
			{name: "top/bin/ffprobe", link: "ffmpeg"},
			{name: "top/bin/ffprobe", content: "replaces ffmpeg"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			archive := tarXZOf(t, entries)
			server := newFake(t, map[string][]byte{"/a.tar.xz": archive})
			file := pin(server.URL+"/a.tar.xz", archive, "tar.xz")
			file.Strip, file.Keep = 1, []string{"bin", "bin/", "lib/"}
			data := t.TempDir()
			dir := filepath.Join(data, "tools", "nvenc13")
			tools := Tools{Dir: dir, Client: server.Client(),
				Manifest: Manifest{Version: "9", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{file}}}
			if _, err := tools.Ensure(context.Background(), nil); err == nil {
				t.Error("Ensure unpacked the archive")
			}
			for _, out := range []string{filepath.Join(dir, "ffmpeg"), filepath.Join(data, "tools", "secret.key"), filepath.Join(data, "secret.key")} {
				if _, err := os.Lstat(out); !os.IsNotExist(err) {
					t.Errorf("%s was written outside the folder", out)
				}
			}
			if _, ok := tools.Ready(); ok {
				t.Error("the tools are ready")
			}
		})
	}
}

// Every system the app is built for has its pinned downloads.
func TestEverySystemIsPinned(t *testing.T) {
	t.Parallel()
	for _, system := range []string{"linux/amd64", "linux/arm64", "windows/amd64", "windows/arm64", "darwin/amd64", "darwin/arm64"} {
		goos, goarch, _ := strings.Cut(system, "/")
		m, ok := Pinned(goos, goarch)
		if !ok {
			t.Errorf("%s has no pinned tools", system)
			continue
		}
		if err := m.validate(); err != nil {
			t.Errorf("%s: %v", system, err)
		}
		for _, f := range m.Files {
			if !strings.HasPrefix(f.URL, "https://") || f.Size <= 0 {
				t.Errorf("%s: %+v", system, f)
			}
		}
	}
	manifest := filepath.Join(t.TempDir(), "tools.json")
	if err := os.WriteFile(manifest, []byte(`{"version":"9.1","ffmpeg":"bin/ffmpeg","ffprobe":"bin/ffprobe",
		"files":[{"url":"http://127.0.0.1:1/a.zip","sha256":"`+strings.Repeat("a", 64)+`","size":3,"format":"zip","into":"bin"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := Load(manifest)
	if err != nil || m.Files[0].Into != "bin" {
		t.Fatalf("Load = %+v, %v", m, err)
	}
}
