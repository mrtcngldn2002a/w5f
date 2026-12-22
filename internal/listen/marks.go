package listen

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"time"

	"w5f/internal/store"
)

// Mark is where a program was left.
type Mark struct {
	Key   string    `json:"key"`
	Title string    `json:"title"`
	By    string    `json:"by,omitempty"`
	N     int       `json:"n"` // the track, from 0
	Of    int       `json:"of"`
	Track string    `json:"track,omitempty"`
	Secs  int       `json:"secs"`
	At    time.Time `json:"at"`
}

const (
	marksKey  = "listen:marks"
	volumeKey = "listen:volume"
	marksMost = 40
)

// Marks are the programs begun and not finished, the last one first.
func Marks(db *store.DB) []Mark {
	var ms []Mark
	if db != nil {
		_ = json.Unmarshal([]byte(db.Get(marksKey)), &ms)
	}
	return ms
}

// MarkOf is where a program was left.
func MarkOf(db *store.DB, key string) (Mark, bool) {
	for _, m := range Marks(db) {
		if m.Key == key {
			return m, true
		}
	}
	return Mark{}, false
}

// From is where to go on from: a few seconds before the place.
func (m Mark) From() float64 { return max(float64(m.Secs)-backUp, 0) }

func write(db *store.DB, ms []Mark) {
	b, err := json.Marshal(ms[:min(len(ms), marksMost)])
	if err == nil {
		_ = db.Set(marksKey, string(b))
	}
}

func without(ms []Mark, key string) []Mark {
	return slices.DeleteFunc(ms, func(m Mark) bool { return m.Key == key })
}

func keep(db *store.DB, s State) {
	m := Mark{Key: s.Program.Key, Title: s.Program.Title, By: s.Program.By, N: s.N, Of: len(s.Program.Tracks), Track: s.Track().Title,
		Secs: int(s.Pos), At: time.Now()}
	write(db, append([]Mark{m}, without(Marks(db), m.Key)...))
}

func forget(db *store.DB, key string) {
	if db != nil {
		write(db, without(Marks(db), key))
	}
}

// Volume is the volume kept, in hundredths.
func Volume(db *store.DB) int {
	if v, err := strconv.Atoi(db.Get(volumeKey)); err == nil {
		return v
	}
	return 100
}

// Clock writes seconds as 4:05 or 1:02:03.
func Clock(secs int) string {
	secs = max(secs, 0)
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

// Length writes seconds as a length: 25 min, 7 h 40 min.
func Length(secs int) string {
	m := (secs + 30) / 60
	switch {
	case secs <= 0:
		return ""
	case m >= 60 && m%60 == 0:
		return fmt.Sprintf("%d h", m/60)
	case m >= 60:
		return fmt.Sprintf("%d h %d min", m/60, m%60)
	case m == 0:
		return fmt.Sprintf("%d s", secs)
	}
	return fmt.Sprintf("%d min", m)
}
