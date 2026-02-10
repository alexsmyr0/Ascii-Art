package util

import (
	"os"
	"strings"
	"syscall"
	"unsafe"
)

func GetIndexOfExistingSubstring(s, substr string) int {
	if substr == "" {
		return -1
	}
	index := strings.Index(s, substr)
	return index
}

// winsize mirrors the structure expected by the TIOCGWINSZ ioctl call.
type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

func GetTerminalWidth() (int, error) {
	ws := &winsize{}
	// The syscall.SYS_IOCTL call uses the file descriptor for stdout,
	// the TIOCGWINSZ request, and a pointer to our winsize structure.
	_, _, err := syscall.Syscall(
		syscall.SYS_IOCTL,
		os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(ws)),
	)
	if err != 0 {
		return 0, err
	}
	return int(ws.Col), nil
}
