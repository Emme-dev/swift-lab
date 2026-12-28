// Package clamav looks for viruses with a ClamAV server.
package clamav

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

const (
	timeLimit = 60 * time.Second
	chunkSize = 64 << 10
	// The longest answer that makes sense. It holds the name of a virus.
	longestAnswer = 4 << 10
)

// Scanner sends files to ClamAV.
type Scanner struct {
	address   string
	timeLimit time.Duration
}

// New does not contact ClamAV, because the core works without it.
func New(address string) (*Scanner, error) {
	if host, port, err := net.SplitHostPort(address); err != nil || host == "" || port == "" {
		return nil, errors.New("CLAMAV_ADDR needs a host and a port")
	}
	return &Scanner{address, timeLimit}, nil
}

// IsInfected scans once. An error means that the file was not scanned.
func (s *Scanner) IsInfected(ctx context.Context, content io.Reader) (infected bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeLimit)
	defer cancel()
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", s.address)
	if err != nil {
		return false, fmt.Errorf("connect to the virus scanner: %w", err)
	}
	defer func() { _ = conn.Close() }()
	// Also ends the scan when the caller gives up.
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()

	sendErr := send(conn, content)
	if failed, ok := errors.AsType[readError](sendErr); ok {
		return false, fmt.Errorf("read the file to scan: %w", failed.error)
	}
	// ClamAV can answer before it has everything, and then closes the connection.
	answer, err := bufio.NewReader(io.LimitReader(conn, longestAnswer)).ReadString(0)
	if err != nil {
		return false, fmt.Errorf("scan a file: %w", errors.Join(context.Cause(ctx), sendErr, err))
	}
	answer = strings.TrimSuffix(answer, "\x00")
	switch {
	case strings.HasPrefix(answer, "stream: ") && strings.HasSuffix(answer, " FOUND"):
		return true, nil
	case answer == "stream: OK" && sendErr == nil:
		return false, nil
	default:
		return false, fmt.Errorf("the virus scanner answered %q", answer)
	}
}

type readError struct{ error }

// Each chunk starts with its length, and a length of zero ends the file.
func send(conn io.Writer, content io.Reader) error {
	if _, err := io.WriteString(conn, "zINSTREAM\x00"); err != nil {
		return err
	}
	chunk := make([]byte, 4+chunkSize)
	for {
		size, readErr := io.ReadFull(content, chunk[4:])
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
			return readError{readErr}
		}
		if size > 0 {
			binary.BigEndian.PutUint32(chunk, uint32(size))
			if _, err := conn.Write(chunk[:4+size]); err != nil {
				return err
			}
		}
		if readErr != nil {
			_, err := conn.Write(make([]byte, 4))
			return err
		}
	}
}
