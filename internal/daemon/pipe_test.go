package daemon

import (
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

// A pipe's writes return before the other end reads, both ways at once,
// as a socket's do; past pipeLimit unread, a write waits for a read or
// its deadline. Closing an end leaves the other what is left to read,
// then EOF, and fails its writes.
func TestPipe(t *testing.T) {
	a, b := pipe()
	defer a.Close()
	defer b.Close()
	if _, err := a.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Write([]byte("world")); err != nil {
		t.Fatal(err)
	}
	read := func(c net.Conn, want string) {
		t.Helper()
		buf := make([]byte, 64)
		n, err := c.Read(buf)
		if err != nil || string(buf[:n]) != want {
			t.Fatalf("read %q, %v; want %q", buf[:n], err, want)
		}
	}
	read(b, "hello")
	read(a, "world")

	if _, err := a.Write(make([]byte, pipeLimit)); err != nil {
		t.Fatal(err)
	}
	a.SetWriteDeadline(time.Now().Add(20 * time.Millisecond))
	if _, err := a.Write([]byte("x")); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("a write to a full pipe: %v, want its deadline", err)
	}
	a.SetWriteDeadline(time.Time{})
	wrote := make(chan error, 1)
	go func() {
		_, err := a.Write([]byte("x"))
		wrote <- err
	}()
	if _, err := io.ReadFull(b, make([]byte, pipeLimit)); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-wrote:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a write waited on after a read made room")
	}
	read(b, "x")

	b.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
	if _, err := b.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("a read of nothing: %v, want its deadline", err)
	}
	b.SetReadDeadline(time.Time{})

	a.Write([]byte("bye"))
	a.Close()
	read(b, "bye")
	if _, err := b.Read(make([]byte, 1)); err != io.EOF {
		t.Errorf("a read after the other end closed: %v, want EOF", err)
	}
	if _, err := b.Write([]byte("?")); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("a write after the other end closed: %v", err)
	}
	if _, err := a.Read(make([]byte, 1)); !errors.Is(err, net.ErrClosed) {
		t.Errorf("a read of an end closed: %v", err)
	}
}
