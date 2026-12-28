//go:build windows

package main

import (
	"os"
	"syscall"
	"time"
	"unsafe"
)

var (
	ws2      = syscall.NewLazyDLL("ws2_32.dll")
	k32      = syscall.NewLazyDLL("kernel32.dll")
	pRecv    = ws2.NewProc("recv")
	pSend    = ws2.NewProc("send")
	pSelect  = ws2.NewProc("select")
	pGetOpt  = ws2.NewProc("getsockopt")
	pWSAErr  = ws2.NewProc("WSAGetLastError")
	pGetMode = k32.NewProc("GetConsoleMode")
	pSetMode = k32.NewProc("SetConsoleMode")
	pSetCP   = k32.NewProc("SetConsoleOutputCP")
	pLock    = k32.NewProc("LockFileEx")
	pUnlock  = k32.NewProc("UnlockFileEx")
	pMove    = k32.NewProc("MoveFileExW")
)

type sock struct{ h uintptr }

type fdSet struct {
	n uint32
	a [64]uintptr
}
type timeval struct{ sec, usec int32 }

// ready waits until the socket can be read or written.
func (s *sock) ready(write bool, d time.Duration) bool {
	fs := fdSet{n: 1}
	fs.a[0] = s.h
	tv := timeval{int32(d / time.Second), int32(d % time.Second / time.Microsecond)}
	var r, w uintptr
	if write {
		w = uintptr(unsafe.Pointer(&fs))
	} else {
		r = uintptr(unsafe.Pointer(&fs))
	}
	n, _, _ := pSelect.Call(0, r, w, 0, uintptr(unsafe.Pointer(&tv)))
	return int32(n) != 0
}

const wouldBlock = 10035

func (s *sock) Read(p []byte) (int, error) {
	for {
		if !s.ready(false, time.Second) {
			continue
		}
		n, _, e := pRecv.Call(s.h, uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)), 0)
		if int32(n) > 0 {
			return int(int32(n)), nil
		}
		if no, ok := e.(syscall.Errno); ok && int32(n) < 0 && no == wouldBlock {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		return 0, errGone
	}
}

func (s *sock) Write(p []byte) (int, error) {
	done := 0
	last := time.Now()
	for done < len(p) {
		chunk := p[done:]
		if len(chunk) > 16384 {
			chunk = chunk[:16384]
		}
		n, _, e := pSend.Call(s.h, uintptr(unsafe.Pointer(&chunk[0])), uintptr(len(chunk)), 0)
		if int32(n) > 0 {
			done += int(int32(n))
			last = time.Now()
			continue
		}
		if no, ok := e.(syscall.Errno); ok && no == wouldBlock && time.Since(last) < time.Minute {
			s.ready(true, time.Second)
			continue
		}
		return done, errGone
	}
	return done, nil
}
func (s *sock) Close() {}

func openSocket(h int) (Conn, error) {
	var d syscall.WSAData
	if err := syscall.WSAStartup(0x202, &d); err != nil {
		return nil, err
	}
	var v, l int32 = 0, 4
	r, _, e := pGetOpt.Call(uintptr(h), 0xffff, 0x1008, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&l)))
	if int32(r) != 0 {
		return nil, e
	}
	return &sock{uintptr(h)}, nil
}

func openStdio() Conn {
	c := &stdConn{in: os.Stdin, out: os.Stdout}
	var in, out uint32
	hi, ho := os.Stdin.Fd(), os.Stdout.Fd()
	a, _, _ := pGetMode.Call(hi, uintptr(unsafe.Pointer(&in)))
	b, _, _ := pGetMode.Call(ho, uintptr(unsafe.Pointer(&out)))
	if a != 0 {
		pSetMode.Call(hi, 0x0200|0x0080) // escape sequences for keys; no line editing or quick edit
	}
	if b != 0 {
		pSetCP.Call(65001)
		pSetMode.Call(ho, uintptr(out|0x0004|0x0001)) // escape sequences on output
	}
	c.restore = func() {
		if a != 0 {
			pSetMode.Call(hi, uintptr(in))
		}
		if b != 0 {
			pSetMode.Call(ho, uintptr(out))
		}
	}
	return c
}

func lockFile(f *os.File) error {
	var o syscall.Overlapped
	r, _, e := pLock.Call(f.Fd(), 2, 0, 1, 0, uintptr(unsafe.Pointer(&o)))
	if r == 0 {
		return e
	}
	return nil
}
func unlockFile(f *os.File) {
	var o syscall.Overlapped
	pUnlock.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&o)))
}
func replaceFile(from, to string) error {
	a, _ := syscall.UTF16PtrFromString(from)
	b, _ := syscall.UTF16PtrFromString(to)
	r, _, e := pMove.Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), 1|8)
	if r == 0 {
		return e
	}
	return nil
}
