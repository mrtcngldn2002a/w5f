package listen

import (
	"bufio"
	"fmt"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// The pipe is read and written at the same time, as mpv's is.
func TestPipe(t *testing.T) {
	name := fmt.Sprintf(`\\.\pipe\w5f-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	n, _ := windows.UTF16PtrFromString(name)
	h, err := windows.CreateNamedPipe(n, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_OVERLAPPED, windows.PIPE_TYPE_BYTE, 1, 4096, 4096, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := os.NewFile(uintptr(h), name)
	defer srv.Close()
	f, err := openPipe(name)
	if err != nil {
		t.Fatal(err)
	}
	k := newConn(f)
	defer f.Close()
	go func() {
		sc := bufio.NewScanner(srv)
		for sc.Scan() {
			fmt.Fprintln(srv, `{"event":"file-loaded"}`)
			fmt.Fprintln(srv, `{"request_id":1,"error":"success","data":4.5}`)
		}
	}()
	time.Sleep(50 * time.Millisecond) // the reader waits already
	if v, ok := k.float("time-pos"); !ok || v != 4.5 {
		t.Errorf("%v %v", v, ok)
	}
	if e := <-k.events; e.Name != "file-loaded" {
		t.Errorf("%+v", e)
	}
}
