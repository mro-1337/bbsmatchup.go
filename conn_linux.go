//go:build linux

package main

import (
	"os"
	"syscall"
	"time"
	"unsafe"
)

type sock struct{ fd int }

func waitFD(fd int, write bool, d time.Duration) bool {
	type pollfd struct {
		fd      int32
		events  int16
		revents int16
	}
	p := pollfd{fd: int32(fd), events: 1}
	if write {
		p.events = 4
	}
	ts := syscall.NsecToTimespec(int64(d))
	n, _, _ := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(&p)), 1, uintptr(unsafe.Pointer(&ts)), 0, 0, 0)
	return int(n) > 0
}

func (s *sock) Read(p []byte) (int, error) {
	for {
		if !waitFD(s.fd, false, time.Second) {
			continue
		}
		n, err := syscall.Read(s.fd, p)
		if err == syscall.EINTR || err == syscall.EAGAIN {
			continue
		}
		if err != nil || n <= 0 {
			return 0, errGone
		}
		return n, nil
	}
}

func (s *sock) Write(p []byte) (int, error) {
	done := 0
	last := time.Now()
	for done < len(p) {
		n, err := syscall.Write(s.fd, p[done:])
		if n > 0 {
			done += n
			last = time.Now()
			continue
		}
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN && time.Since(last) < time.Minute {
			waitFD(s.fd, true, time.Second)
			continue
		}
		return done, errGone
	}
	return done, nil
}
func (s *sock) Close() {}

func openSocket(h int) (Conn, error) {
	if _, err := syscall.GetsockoptInt(h, syscall.SOL_SOCKET, syscall.SO_TYPE); err != nil {
		return nil, err
	}
	return &sock{h}, nil
}

func openStdio() Conn {
	c := &stdConn{in: os.Stdin, out: os.Stdout}
	var old syscall.Termios
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, 0, syscall.TCGETS, uintptr(unsafe.Pointer(&old))); e == 0 {
		raw := old
		raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
		raw.Oflag &^= syscall.OPOST
		raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
		raw.Cflag = raw.Cflag&^(syscall.CSIZE|syscall.PARENB) | syscall.CS8
		raw.Cc[syscall.VMIN], raw.Cc[syscall.VTIME] = 1, 0
		syscall.Syscall(syscall.SYS_IOCTL, 0, syscall.TCSETS, uintptr(unsafe.Pointer(&raw)))
		c.restore = func() { syscall.Syscall(syscall.SYS_IOCTL, 0, syscall.TCSETS, uintptr(unsafe.Pointer(&old))) }
	}
	return c
}

func lockFile(f *os.File) error         { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX) }
func unlockFile(f *os.File)             { syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }
func replaceFile(from, to string) error { return os.Rename(from, to) }
