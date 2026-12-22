package listen

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"golang.org/x/sys/windows"
)

// startMpv starts mpv on a named pipe.
func startMpv() (*conn, error) {
	path, err := mpvPath()
	if err != nil {
		return nil, err
	}
	pipe := fmt.Sprintf(`\\.\pipe\w5f-listen-%d-%d`, os.Getpid(), time.Now().UnixNano())
	cmd := exec.Command(path, append(mpvArgs(audioDevice()), "--input-ipc-server="+pipe)...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	ended := make(chan struct{})
	go func() { cmd.Wait(); close(ended) }()
	for range 100 {
		if f, err := openPipe(pipe); err == nil {
			return newConn(f), nil
		}
		select {
		case <-ended:
			return nil, errors.New("mpv closed at once")
		case <-time.After(50 * time.Millisecond):
		}
	}
	cmd.Process.Kill()
	return nil, errors.New("mpv does not answer")
}

// openPipe opens a named pipe for reading and writing at the same time.
func openPipe(name string) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), name), nil
}
