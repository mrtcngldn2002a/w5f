package listen

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"time"

	"w5f/internal/sysdeps"
)

// mpvArgs start mpv without a window, waiting for what to play. The memory
// it reads ahead into is kept small (the laptop has 2 GB), and nothing it
// plays is written to the disk. A jump goes straight to its place in the
// file: read exactly, an mp3 is fetched from its beginning (measured on the
// laptop, 2026-12-22: twenty minutes in, 15 to 24 s; so, 9 s, and 5 s with
// the address resolved, see resolve).
func mpvArgs(device string) []string {
	a := []string{"--no-config", "--idle=yes", "--no-video", "--audio-display=no", "--force-window=no", "--no-terminal",
		"--input-default-bindings=no", "--ytdl=no", "--cache-on-disk=no", "--hr-seek=no", "--demuxer-lavf-o=fflags=+fastseek", "--demuxer-max-bytes=16MiB", "--demuxer-max-back-bytes=8MiB",
		"--user-agent=" + userAgent, "--audio-client-name=W5F"}
	if device != "" {
		a = append(a, "--audio-device="+device)
	}
	return a
}

// resolve follows a recording's address to the machine that holds it. mpv
// would ask archive.org the way again at every jump, a second or two each.
func resolve(raw string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, raw, nil)
	if err != nil {
		return raw
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return raw
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Request == nil {
		return raw
	}
	return resp.Request.URL.String()
}

const userAgent = "w5f (personal reader)"

// mpvPath finds mpv.
func mpvPath() (string, error) {
	p, err := exec.LookPath("mpv")
	if err != nil {
		return "", errors.New(sysdeps.With("mpv plays the recordings, and is not installed", sysdeps.Mpv))
	}
	return p, nil
}

// Sound says what plays the recordings and where to, or what is missing.
func Sound() (string, error) {
	p, err := mpvPath()
	if err != nil {
		return "", err
	}
	if d := audioDevice(); d != "" {
		return p + ", to " + d, nil
	}
	return p, nil
}

var asoundCards = "/proc/asound/cards"

var reCard = regexp.MustCompile(`^\s*\d+\s+\[(\w+)\s*\]`)

// audioDevice is where mpv sends the sound: "" (its own choice), or, on a
// Linux without a sound server, the first card by name. The W5F laptop's
// default ALSA device waits for a server that never runs ("Host is down").
func audioDevice() string {
	if d := os.Getenv("W5F_AUDIO_DEVICE"); d != "" {
		return d
	}
	if runtime.GOOS != "linux" {
		return ""
	}
	if run := os.Getenv("XDG_RUNTIME_DIR"); run != "" {
		for _, s := range []string{"pipewire-0", "pulse/native"} {
			if _, err := os.Stat(filepath.Join(run, s)); err == nil {
				return ""
			}
		}
	}
	return firstCard(asoundCards)
}

func firstCard(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	for sc := bufio.NewScanner(f); sc.Scan(); {
		if m := reCard.FindStringSubmatch(sc.Text()); m != nil {
			return "alsa/sysdefault:CARD=" + m[1]
		}
	}
	return ""
}
