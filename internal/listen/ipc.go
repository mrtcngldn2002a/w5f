package listen

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// event is a line mpv sends on its own.
type event struct {
	Name  string          `json:"event"`
	Prop  string          `json:"name"`
	Data  json.RawMessage `json:"data"`
	Why   string          `json:"reason"`
	Entry int             `json:"playlist_entry_id"`
	Error string          `json:"file_error"`
}

type reply struct {
	ID    int             `json:"request_id"`
	Err   string          `json:"error"`
	Data  json.RawMessage `json:"data"`
	Event string          `json:"event"`
}

// conn speaks mpv's JSON IPC (as W5F Kino's does).
type conn struct {
	c      io.ReadWriteCloser
	mu     sync.Mutex
	next   int
	wait   map[int]chan reply
	events chan event // closes when mpv does
	done   chan struct{}
}

const answerWait = 5 * time.Second

var errGone = errors.New("the player closed")

func newConn(c io.ReadWriteCloser) *conn {
	k := &conn{c: c, wait: map[int]chan reply{}, events: make(chan event, 64), done: make(chan struct{})}
	go k.read()
	return k
}

func (k *conn) read() {
	defer close(k.events)
	defer close(k.done)
	sc := bufio.NewScanner(k.c)
	sc.Buffer(make([]byte, 0, 16<<10), 1<<20)
	for sc.Scan() {
		var r reply
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		if r.Event != "" {
			var e event
			if json.Unmarshal(sc.Bytes(), &e) == nil {
				select {
				case k.events <- e:
				default: // a slow reader must not hold up mpv's answers
				}
			}
			continue
		}
		k.mu.Lock()
		ch := k.wait[r.ID]
		delete(k.wait, r.ID)
		k.mu.Unlock()
		if ch != nil {
			ch <- r
		}
	}
}

// do sends one command and returns its answer.
func (k *conn) do(args ...any) (json.RawMessage, error) {
	ch := make(chan reply, 1)
	k.mu.Lock()
	k.next++
	id := k.next
	k.wait[id] = ch
	b, err := json.Marshal(map[string]any{"command": args, "request_id": id})
	if err == nil {
		_, err = k.c.Write(append(b, '\n'))
	}
	k.mu.Unlock()
	if err != nil {
		return nil, err
	}
	t := time.NewTimer(answerWait)
	defer t.Stop()
	select {
	case r := <-ch:
		if r.Err != "" && r.Err != "success" {
			return nil, fmt.Errorf("mpv: %s", r.Err)
		}
		return r.Data, nil
	case <-k.done:
		return nil, errGone
	case <-t.C:
		return nil, errors.New("the player does not answer")
	}
}

func (k *conn) float(prop string) (float64, bool) {
	d, err := k.do("get_property", prop)
	var f float64
	return f, err == nil && json.Unmarshal(d, &f) == nil
}
