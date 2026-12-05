// Package tools downloads FFmpeg and ffprobe 9.1 into the data folder of
// Polyfin Desktop at its first start: the builds of the Docker image for
// Windows and Linux, and a build made for macOS, each archive checked
// against the checksum pinned here before anything in it is used. The
// server, in Docker as in Polyfin Desktop, downloads the same way the
// FFmpeg for NVIDIA drivers older than 610 when NVENC needs it (see
// OlderDriver).
package tools

import (
	"archive/tar"
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/process"
	"github.com/ulikunitz/xz"
)

// ManifestVariable names a manifest file, JSON as Manifest, that replaces
// the pinned downloads: for development and tests against a local fake.
const ManifestVariable = "POLYFIN_DESKTOP_TOOLS"

// ErrChecksum is a download whose checksum or size is not the pinned one.
var ErrChecksum = errors.New("the download does not match its pinned checksum")

// Manifest is what to download for one system: archives, and where
// ffmpeg and ffprobe are once they are unpacked.
type Manifest struct {
	// Version names the folder the tools are unpacked in, tools/ffmpeg-<Version>.
	Version string `json:"version"`
	Files   []File `json:"files"`
	// FFmpeg and FFprobe are the executables' paths in that folder, with
	// slashes.
	FFmpeg  string `json:"ffmpeg"`
	FFprobe string `json:"ffprobe"`
}

// File is an archive to download and unpack.
type File struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	// Format is "zip" or "tar.xz".
	Format string `json:"format"`
	// Strip is the number of leading folders left out of the members'
	// paths, Into the folder they go in, and Keep the members unpacked:
	// a path, or a folder with a trailing slash; empty keeps them all.
	Strip int      `json:"strip"`
	Into  string   `json:"into"`
	Keep  []string `json:"keep"`
}

// Paths are the executables, once downloaded and unpacked.
type Paths struct {
	FFmpeg, FFprobe string
}

// Progress is told the bytes downloaded so far, of total.
type Progress func(done, total int64)

// btbn is the release of the builds the Docker image takes (Dockerfile):
// the shared builds, whose ffmpeg and ffprobe load the same libraries.
const btbn = "https://github.com/FFmpeg-Builds/FFmpeg-Builds/releases/download/autobuild-2026-11-30-12-45/ffmpeg-n9.1-7-gb19b76de55-"

// macOS has no build there: these are static builds made for macOS, with
// VideoToolbox, one archive per program.
const macos = "https://ffmpeg.martin-riedl.de/download/macos/"

// pinned are the downloads of each system, GOOS/GOARCH.
var pinned = map[string]Manifest{
	"linux/amd64": {Version: "9.1", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{{
		URL: btbn + "linux64-gpl-shared-9.1.tar.xz", Size: 54834744, Format: "tar.xz", Strip: 1,
		SHA256: "85073619134aceab23f39b27e60fc7fed27a59e15b40ad12555b172bf4b595a5",
		Keep:   []string{"bin/ffmpeg", "bin/ffprobe", "lib/"},
	}}},
	"linux/arm64": {Version: "9.1", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{{
		URL: btbn + "linuxarm64-gpl-shared-9.1.tar.xz", Size: 46654896, Format: "tar.xz", Strip: 1,
		SHA256: "f7eafbd3f87f37ebf07e4185c1e69132476eb9f9640d36873f999307ad0be32a",
		Keep:   []string{"bin/ffmpeg", "bin/ffprobe", "lib/"},
	}}},
	"windows/amd64": {Version: "9.1", FFmpeg: "bin/ffmpeg.exe", FFprobe: "bin/ffprobe.exe", Files: []File{{
		URL: btbn + "win64-gpl-shared-9.1.zip", Size: 92165160, Format: "zip", Strip: 1,
		SHA256: "65b78c3dd8e2885e1ac98f8ff39ae04fde4d88e9373fe30f24b87a4644ff3df4",
		Keep:   []string{"bin/"},
	}}},
	"windows/arm64": {Version: "9.1", FFmpeg: "bin/ffmpeg.exe", FFprobe: "bin/ffprobe.exe", Files: []File{{
		URL: btbn + "winarm64-gpl-shared-9.1.zip", Size: 66153767, Format: "zip", Strip: 1,
		SHA256: "5345e39b2db418beea68b6a89786510136075ab01c2ac4907d2fca0a5279197a",
		Keep:   []string{"bin/"},
	}}},
	"darwin/arm64": {Version: "9.1", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{
		{URL: macos + "arm64/1795207104_9.1/ffmpeg.zip", Size: 28623086, Format: "zip", Into: "bin", Keep: []string{"ffmpeg"},
			SHA256: "1f66e9a690a7f1c9e60b012379f8869c11818d1797f45b21dbb2f2564ba61ae1"},
		{URL: macos + "arm64/1795207104_9.1/ffprobe.zip", Size: 28541295, Format: "zip", Into: "bin", Keep: []string{"ffprobe"},
			SHA256: "6ef2df5f575042923a28537ab37adf936f28bf3e7b85de23a1447ed447ec1dbd"},
	}},
	"darwin/amd64": {Version: "9.1", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{
		{URL: macos + "amd64/1795212433_9.1/ffmpeg.zip", Size: 34064287, Format: "zip", Into: "bin", Keep: []string{"ffmpeg"},
			SHA256: "35b3d82cccc2c1d644d49d15f5e57eb913a08ef68f798042c90eecec62c51f1e"},
		{URL: macos + "amd64/1795212433_9.1/ffprobe.zip", Size: 33959464, Format: "zip", Into: "bin", Keep: []string{"ffprobe"},
			SHA256: "41ca7b7cba7992e33f1da3f1bf54db8ec103a4d387b1bfac3162062e8b1074ad"},
	}},
}

// Pinned is the manifest of goos/goarch.
func Pinned(goos, goarch string) (Manifest, bool) {
	m, ok := pinned[goos+"/"+goarch]
	return m, ok
}

// Load reads a manifest file.
func Load(file string) (Manifest, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, fmt.Errorf("read the tools manifest %s: %w", file, err)
	}
	return m, m.validate()
}

func (m Manifest) validate() error {
	if m.Version == "" || strings.ContainsAny(m.Version, `/\`) || m.FFmpeg == "" || m.FFprobe == "" || len(m.Files) == 0 {
		return errors.New("the tools manifest needs a version, ffmpeg, ffprobe and files")
	}
	if !filepath.IsLocal(filepath.FromSlash(m.FFmpeg)) || !filepath.IsLocal(filepath.FromSlash(m.FFprobe)) {
		return errors.New("the tools manifest's ffmpeg and ffprobe are not in its folder")
	}
	for _, f := range m.Files {
		if len(f.SHA256) != sha256.Size*2 || (f.Format != "zip" && f.Format != "tar.xz") {
			return fmt.Errorf("the tools manifest's file %s needs a SHA-256 and a format, zip or tar.xz", f.URL)
		}
	}
	return nil
}

// Tools are the downloads into a tools folder.
type Tools struct {
	// Dir is the tools folder of the data folder.
	Dir      string
	Manifest Manifest
	Client   *http.Client
	// retryDelays replaces defaultRetryDelays, for tests.
	retryDelays []time.Duration
}

// folder is where the manifest's tools are unpacked.
func (t Tools) folder() string { return filepath.Join(t.Dir, "ffmpeg-"+t.Manifest.Version) }

func (t Tools) paths() Paths {
	return Paths{FFmpeg: filepath.Join(t.folder(), filepath.FromSlash(t.Manifest.FFmpeg)),
		FFprobe: filepath.Join(t.folder(), filepath.FromSlash(t.Manifest.FFprobe))}
}

// marker records, in the unpacked folder, the checksums of the archives
// it was unpacked from: a folder whose marker differs is unpacked again.
const marker = ".polyfin-tools"

func (t Tools) markerContent() []byte {
	var lines []string
	for _, f := range t.Manifest.Files {
		lines = append(lines, strings.ToLower(f.SHA256))
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// Ready returns the executables when they were downloaded already.
func (t Tools) Ready() (Paths, bool) {
	content, err := os.ReadFile(filepath.Join(t.folder(), marker))
	if err != nil || string(content) != string(t.markerContent()) {
		return Paths{}, false
	}
	paths := t.paths()
	for _, p := range []string{paths.FFmpeg, paths.FFprobe} {
		if _, err := os.Stat(p); err != nil {
			return Paths{}, false
		}
	}
	return paths, true
}

// Ensure returns the executables, downloading and unpacking them first
// when they are not there yet. Each archive is checked against its pinned
// checksum and size before it is unpacked: one that differs is removed and
// refused with ErrChecksum. The archives are unpacked into a new folder
// they cannot write out of, and nothing is in place until every archive
// is unpacked; older versions are removed then.
func (t Tools) Ensure(ctx context.Context, progress Progress) (Paths, error) {
	if paths, ok := t.Ready(); ok {
		return paths, nil
	}
	if err := t.Manifest.validate(); err != nil {
		return Paths{}, err
	}
	downloads := filepath.Join(t.Dir, ".downloads")
	if err := os.MkdirAll(downloads, 0o700); err != nil {
		return Paths{}, err
	}
	defer os.RemoveAll(downloads)
	building := t.folder() + ".new"
	if err := os.RemoveAll(building); err != nil {
		return Paths{}, err
	}
	defer os.RemoveAll(building)
	if err := t.build(ctx, building, downloads, progress); err != nil {
		return Paths{}, err
	}
	if err := os.RemoveAll(t.folder()); err != nil {
		return Paths{}, err
	}
	if err := os.Rename(building, t.folder()); err != nil {
		return Paths{}, err
	}
	t.removeOthers()
	return t.paths(), nil
}

// build downloads the archives into downloads and unpacks them into the
// new folder building, which nothing they hold leaves.
func (t Tools) build(ctx context.Context, building, downloads string, progress Progress) error {
	if err := os.Mkdir(building, 0o755); err != nil {
		return err
	}
	root, err := os.OpenRoot(building)
	if err != nil {
		return err
	}
	defer root.Close()
	var total, done int64
	for _, f := range t.Manifest.Files {
		total += f.Size
	}
	report := func(n int64) {
		if progress != nil {
			progress(done+n, total)
		}
	}
	programs := []string{filepath.FromSlash(path.Clean(t.Manifest.FFmpeg)), filepath.FromSlash(path.Clean(t.Manifest.FFprobe))}
	for i, f := range t.Manifest.Files {
		archive := filepath.Join(downloads, fmt.Sprintf("%d.%s", i, f.Format))
		if err := t.downloadRetrying(ctx, f, archive, report); err != nil {
			return err
		}
		done += f.Size
		if err := unpack(archive, f, root, programs); err != nil {
			return fmt.Errorf("unpack %s: %w", f.URL, err)
		}
	}
	for i, p := range []string{t.Manifest.FFmpeg, t.Manifest.FFprobe} {
		info, err := root.Lstat(programs[i])
		if err == nil && !info.Mode().IsRegular() {
			err = errors.New("not a file")
		}
		if err == nil {
			err = root.Chmod(programs[i], 0o755)
		}
		if err != nil {
			return fmt.Errorf("the downloads lack %s: %w", p, err)
		}
	}
	return root.WriteFile(marker, t.markerContent(), 0o600)
}

// removeOthers removes the folders of other versions.
func (t Tools) removeOthers() {
	entries, err := os.ReadDir(t.Dir)
	if err != nil {
		return
	}
	keep := filepath.Base(t.folder())
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "ffmpeg-") && entry.Name() != keep {
			_ = os.RemoveAll(filepath.Join(t.Dir, entry.Name()))
		}
	}
}

// defaultRetryDelays are the waits before each new attempt at a download
// that failed in passing: a network error, a timeout, or a 5xx or 429
// answer, as GitHub gives during an outage.
var defaultRetryDelays = []time.Duration{5 * time.Second, 15 * time.Second, 30 * time.Second, 60 * time.Second}

// statusError is an answer other than 200.
type statusError struct {
	url  string
	code int
}

func (e statusError) Error() string {
	return fmt.Sprintf("download %s: the download failed (HTTP %d)", e.url, e.code)
}

func (e statusError) transient() bool {
	return e.code >= 500 || e.code == http.StatusTooManyRequests
}

// downloadRetrying is download, tried again after a passing failure. A
// file that arrives whole but differs is refused at once.
func (t Tools) downloadRetrying(ctx context.Context, f File, file string, report func(int64)) error {
	delays := t.retryDelays
	if delays == nil {
		delays = defaultRetryDelays
	}
	for attempt := 0; ; attempt++ {
		err := t.download(ctx, f, file, report)
		var status statusError
		switch {
		case err == nil:
			return nil
		case errors.Is(err, ErrChecksum), ctx.Err() != nil, attempt == len(delays),
			errors.As(err, &status) && !status.transient():
			return err
		}
		report(0)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delays[attempt]):
		}
	}
}

// download writes f to file, checking its size and checksum as it goes.
func (t Tools) download(ctx context.Context, f File, file string, report func(int64)) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return err
	}
	client := t.Client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("download %s: %w", f.URL, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return statusError{url: f.URL, code: response.StatusCode}
	}
	out, err := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	// One byte more than pinned is enough to tell a larger file.
	body := io.LimitReader(response.Body, f.Size+1)
	written, err := io.Copy(io.MultiWriter(out, hash), &counter{r: body, report: report})
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(file)
		return fmt.Errorf("download %s: %w", f.URL, err)
	}
	if written != f.Size || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), f.SHA256) {
		os.Remove(file)
		return fmt.Errorf("%w: %s", ErrChecksum, f.URL)
	}
	return nil
}

// counter reports the bytes read through it.
type counter struct {
	r      io.Reader
	n      int64
	report func(int64)
}

func (c *counter) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	c.report(c.n)
	return n, err
}

// target is where member goes, relative to the folder the archive is
// unpacked in, false when f leaves it out. A path that would leave the
// folder is refused.
func target(f File, member string) (string, bool, error) {
	member = strings.TrimPrefix(path.Clean("/"+strings.ReplaceAll(member, `\`, "/")), "/")
	parts := strings.Split(member, "/")
	if len(parts) <= f.Strip {
		return "", false, nil
	}
	rest := strings.Join(parts[f.Strip:], "/")
	if len(f.Keep) > 0 && !slices.ContainsFunc(f.Keep, func(keep string) bool {
		return rest == keep || (strings.HasSuffix(keep, "/") && strings.HasPrefix(rest, keep))
	}) {
		return "", false, nil
	}
	out := filepath.FromSlash(path.Join(f.Into, rest))
	if out == "." || !filepath.IsLocal(out) {
		return "", false, fmt.Errorf("the member %s leaves the folder", member)
	}
	return out, true, nil
}

// unpack unpacks f's archive into root, where programs are the files run.
func unpack(archive string, f File, root *os.Root, programs []string) error {
	if f.Format == "zip" {
		return unzip(archive, f, root, programs)
	}
	return untar(archive, f, root, programs)
}

func unzip(archive string, f File, root *os.Root, programs []string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, member := range reader.File {
		if member.FileInfo().IsDir() {
			continue
		}
		out, ok, err := target(f, member.Name)
		if err != nil || !ok {
			if err != nil {
				return err
			}
			continue
		}
		in, err := member.Open()
		if err != nil {
			return err
		}
		err = write(root, out, in, member.Mode().Perm(), slices.Contains(programs, out))
		in.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// untar unpacks files and links; hard links and the other kinds of
// member are left out.
func untar(archive string, f File, root *os.Root, programs []string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	decompressed, err := xz.NewReader(file)
	if err != nil {
		return err
	}
	reader := tar.NewReader(decompressed)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		out, ok, err := target(f, header.Name)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		switch header.Typeflag {
		case tar.TypeReg:
			if err := write(root, out, reader, header.FileInfo().Mode().Perm(), slices.Contains(programs, out)); err != nil {
				return err
			}
		case tar.TypeSymlink:
			// The libraries' names link to their versioned files, beside
			// them: a link to anything else is refused.
			if !beside(header.Linkname) {
				return fmt.Errorf("the link %s leaves its folder", header.Name)
			}
			if err := prepare(root, out); err != nil {
				return err
			}
			if err := root.Symlink(header.Linkname, out); err != nil {
				return err
			}
		}
	}
}

// beside reports whether a link to name stays in the link's own folder:
// a file's name, with no folder.
func beside(name string) bool {
	return name != "." && filepath.IsLocal(name) && !strings.ContainsAny(name, `/\`)
}

// prepare makes the folders out goes in, refusing a member under a link
// or in place of one: links are only ever to a file beside them.
func prepare(root *os.Root, out string) error {
	parent := filepath.Dir(out)
	for dir := parent; dir != "."; dir = filepath.Dir(dir) {
		info, err := root.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("the member %s is under a link", out)
		}
	}
	if err := root.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	if info, err := root.Lstat(out); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("the member %s replaces a link", out)
	}
	return nil
}

// write writes what in reads to out in root, with mode. A program, run as
// soon as it is there, is written as process.WriteExecutable writes it:
// the server may download one while it converts video, starting programs
// all the time.
func write(root *os.Root, out string, in io.Reader, mode os.FileMode, program bool) error {
	if err := prepare(root, out); err != nil {
		return err
	}
	if mode == 0 {
		mode = 0o644
	}
	if program {
		return process.WriteExecutableIn(root, out, in, mode|0o600)
	}
	file, err := root.OpenFile(out, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode|0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, in)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	return err
}
