package clamav

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

// Answers one scan, and passes on what it received. With no answer, it stays silent.
func fakeClamAV(t *testing.T, answer string) (*Scanner, <-chan []byte) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	received := make(chan []byte, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		if _, err := io.ReadFull(conn, make([]byte, len("zINSTREAM\x00"))); err != nil {
			return
		}
		var content bytes.Buffer
		for {
			var size uint32
			if err := binary.Read(conn, binary.BigEndian, &size); err != nil {
				return
			}
			if size == 0 {
				break
			}
			if _, err := io.CopyN(&content, conn, int64(size)); err != nil {
				return
			}
		}
		received <- content.Bytes()
		if answer == "" {
			_, _ = conn.Read(make([]byte, 1))
			return
		}
		_, _ = io.WriteString(conn, answer)
	}()
	scanner, err := New(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return scanner, received
}

func TestOnlyAClearAnswerCounts(t *testing.T) {
	for _, test := range []struct {
		answer           string
		infected, failed bool
	}{
		{"stream: OK\x00", false, false},
		{"stream: Synthetic.Virus FOUND\x00", true, false},
		{"stream: Heuristics.Limits.Exceeded.MaxFileSize FOUND\x00", true, false},
		{"INSTREAM size limit exceeded. ERROR\x00", false, true},
		{"stream: OK", false, true}, // Cut off.
		{"OK\x00", false, true},
		{"\x00", false, true},
	} {
		scanner, _ := fakeClamAV(t, test.answer)
		infected, err := scanner.IsInfected(t.Context(), strings.NewReader("SYNTHETIC"))
		if infected != test.infected || (err != nil) != test.failed {
			t.Errorf("%q: %t, %v", test.answer, infected, err)
		}
	}
}

func TestTheWholeFileIsScanned(t *testing.T) {
	for _, size := range []int{0, 1, chunkSize, chunkSize + 1, 3*chunkSize - 1} {
		content := bytes.Repeat([]byte("s"), size)
		scanner, received := fakeClamAV(t, "stream: OK\x00")
		if infected, err := scanner.IsInfected(t.Context(), iotest.HalfReader(bytes.NewReader(content))); infected || err != nil {
			t.Fatalf("%d bytes: %t, %v", size, infected, err)
		}
		if got := <-received; !bytes.Equal(got, content) {
			t.Errorf("%d bytes arrived, not %d", len(got), size)
		}
	}
}

func TestAFailedScanIsNeverClean(t *testing.T) {
	broken := errors.New("storage stopped")
	scanner, _ := fakeClamAV(t, "stream: OK\x00")
	if _, err := scanner.IsInfected(t.Context(), io.MultiReader(strings.NewReader("half"), iotest.ErrReader(broken))); !errors.Is(err, broken) {
		t.Errorf("a file that could not be read: %v", err)
	}
	silent, _ := fakeClamAV(t, "")
	silent.timeLimit = 100 * time.Millisecond
	if _, err := silent.IsInfected(t.Context(), strings.NewReader("SYNTHETIC")); err == nil {
		t.Error("a scan without an answer passed")
	}
	if _, err := (&Scanner{"127.0.0.1:1", time.Second}).IsInfected(t.Context(), strings.NewReader("SYNTHETIC")); err == nil {
		t.Error("a scan without a scanner passed")
	}
	for _, address := range []string{"", "clamav", ":3310", "clamav:"} {
		if _, err := New(address); err == nil {
			t.Errorf("%q was accepted", address)
		}
	}
}
