package player

import (
	"slices"
	"testing"
)

func TestMPVArgsUsePlatformAudioOutput(t *testing.T) {
	tests := []struct {
		name        string
		goos        string
		audioOutput string
	}{
		{name: "linux", goos: "linux", audioOutput: "--ao=pipewire"},
		{name: "windows", goos: "windows", audioOutput: "--ao=auto"},
		{name: "macOS", goos: "darwin", audioOutput: "--ao=auto"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := mpvArgs(tt.goos, "/tmp/tunepipe-mpv", "/usr/bin/yt-dlp")
			if !slices.Contains(args, tt.audioOutput) {
				t.Fatalf("mpvArgs() missing audio output %q", tt.audioOutput)
			}
			if !slices.Contains(args, "--input-ipc-server=/tmp/tunepipe-mpv") {
				t.Fatal("mpvArgs() missing IPC server argument")
			}
			if !slices.Contains(args, "--script-opts=ytdl_hook-ytdl_path=/usr/bin/yt-dlp") {
				t.Fatal("mpvArgs() missing yt-dlp path argument")
			}
		})
	}
}

func TestMPVPipePathUsesPlatformFormat(t *testing.T) {
	tests := []struct {
		name     string
		goos     string
		expected string
	}{
		{name: "windows", goos: "windows", expected: `\\.\pipe\tunepipe-mpv`},
		{name: "unix", goos: "linux", expected: "/tmp/tunepipe-mpv"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mpvPipePath(tt.goos, "tunepipe-mpv"); got != tt.expected {
				t.Fatalf("mpvPipePath() = %q, want %q", got, tt.expected)
			}
		})
	}
}
