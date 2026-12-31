package log

import (
	"errors"
	"io"
	"sync"
	"testing"
)

func TestCloseDetachesBeforeReleasingWriters(t *testing.T) {
	previous := GetManager()
	sentinel := errors.New("close failed")
	closed := 0
	writer := EventWriter{Name: "file", Output: io.Discard, closeOutput: func() error {
		closed++
		if GetLevel() != NONE {
			t.Error("closing the active manager")
		}
		return sentinel
	}}
	w, err := previous.NewSharedWriter("file", writer.Mode, testOption(func() (EventWriter, error) { return writer, nil }))
	if err != nil {
		t.Fatal(err)
	}
	previous.GetLogger(DEFAULT).ReplaceAllWriters(w)
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 100 {
			GetLogger(DEFAULT).GetLevel()
		}
	})
	err = previous.Close()
	wg.Wait()
	if !errors.Is(err, sentinel) || previous.Close() != nil || closed != 1 || GetManager() != previous || GetLevel() != NONE {
		t.Fatalf("close error %v, releases %d", err, closed)
	}
}
