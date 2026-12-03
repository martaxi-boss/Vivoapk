package tools

import (
	"context"
	"os"
	"path/filepath"
)

// OlderDriverVariable names a manifest file, JSON as Manifest, that
// replaces the pinned downloads of the FFmpeg for NVIDIA drivers older
// than 610: for development and tests against a local fake.
const OlderDriverVariable = "POLYFIN_NVENC13_TOOLS"

// pinnedOlderDriver are the downloads of the FFmpeg for NVIDIA drivers
// older than 610 of each system, GOOS/GOARCH, where NVIDIA's driver runs
// NVENC: the Docker image's FFmpeg, built for NVENC's API 13.0 by the
// workflow ffmpeg-nvenc13 (scripts/ffmpeg-nvenc13.sh) and published, with
// its sources, as this repository's release ffmpeg-nvenc13.0-<the
// Dockerfile's build tag>. Its license, LICENSE.txt, is kept beside it.
var pinnedOlderDriver = map[string]Manifest{
	"linux/amd64": {Version: "9.1-nvenc13.0", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{{
		URL: nvenc13 + "linux64-gpl-shared-9.1-nvenc13.0.tar.xz", Size: 66300148, Format: "tar.xz", Strip: 1,
		SHA256: "a2407c1446517bc21eea206948008f3b6138defff05897dd385b549a79b05a95",
		Keep:   []string{"bin/ffmpeg", "bin/ffprobe", "lib/", "LICENSE.txt"},
	}}},
	"linux/arm64": {Version: "9.1-nvenc13.0", FFmpeg: "bin/ffmpeg", FFprobe: "bin/ffprobe", Files: []File{{
		URL: nvenc13 + "linuxarm64-gpl-shared-9.1-nvenc13.0.tar.xz", Size: 53766620, Format: "tar.xz", Strip: 1,
		SHA256: "1fb4c6ae96eab8fa3e58b82e47842623f7a384b020620bc773d5f88ec92b565f",
		Keep:   []string{"bin/ffmpeg", "bin/ffprobe", "lib/", "LICENSE.txt"},
	}}},
	"windows/amd64": {Version: "9.1-nvenc13.0", FFmpeg: "bin/ffmpeg.exe", FFprobe: "bin/ffprobe.exe", Files: []File{{
		URL: nvenc13 + "win64-gpl-shared-9.1-nvenc13.0.zip", Size: 92156958, Format: "zip", Strip: 1,
		SHA256: "37a953892c769d66867378611025a1d4869d6da958045fb2cbf5253d1beded6f",
		Keep:   []string{"bin/", "LICENSE.txt"},
	}}},
}

// nvenc13 is where the release of the builds for older NVIDIA drivers of
// the Dockerfile's FFmpeg keeps them.
const nvenc13 = "https://github.com/moodiness/polyfin/releases/download/ffmpeg-nvenc13.0-autobuild-2026-11-30-12-45/ffmpeg-n9.1-7-gb19b76de55-"

// OlderDriverManifest is what to download of the FFmpeg for NVIDIA
// drivers older than 610 on goos/goarch: the manifest file the variable
// OlderDriverVariable names, when set, else the pinned one. It reports
// false when there is none, as on systems without NVIDIA's driver.
func OlderDriverManifest(goos, goarch string) (Manifest, bool, error) {
	if file := os.Getenv(OlderDriverVariable); file != "" {
		m, err := Load(file)
		return m, err == nil, err
	}
	m, ok := pinnedOlderDriver[goos+"/"+goarch]
	return m, ok, nil
}

// OlderDriver is the FFmpeg for NVIDIA drivers older than 610, unpacked
// into its own folder of the tools folder dir: nvenc13, which the
// downloads of the other FFmpeg leave alone, as it leaves them.
func OlderDriver(dir string, m Manifest) Tools {
	return Tools{Dir: filepath.Join(dir, "nvenc13"), Manifest: m}
}

// FFmpegReady returns the executable of ffmpeg when it is downloaded
// already.
func (t Tools) FFmpegReady() (string, bool) {
	paths, ok := t.Ready()
	return paths.FFmpeg, ok
}

// FetchFFmpeg downloads, checks and unpacks the tools, and returns the
// executable of ffmpeg.
func (t Tools) FetchFFmpeg(ctx context.Context) (string, error) {
	paths, err := t.Ensure(ctx, nil)
	return paths.FFmpeg, err
}
