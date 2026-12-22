//go:build !windows

package listen

import (
	"net"
	"os"
	"os/exec"
	"syscall"
)

// startMpv starts mpv on one end of a socket pair. mpv quits when the other
// end closes, so it never outlives W5F, however W5F ends.
func startMpv() (*conn, error) {
	path, err := mpvPath()
	if err != nil {
		return nil, err
	}
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		return nil, err
	}
	syscall.CloseOnExec(fds[0])
	syscall.CloseOnExec(fds[1])
	ours, theirs := os.NewFile(uintptr(fds[0]), "w5f"), os.NewFile(uintptr(fds[1]), "mpv")
	defer ours.Close()
	defer theirs.Close()
	c, err := net.FileConn(ours)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(path, append(mpvArgs(audioDevice()), "--input-ipc-client=fd://3")...)
	cmd.ExtraFiles = []*os.File{theirs}
	if err := cmd.Start(); err != nil {
		c.Close()
		return nil, err
	}
	go cmd.Wait() // reap it when it ends
	return newConn(c), nil
}
