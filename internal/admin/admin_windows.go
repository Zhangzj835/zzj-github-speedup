package admin

import (
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// IsAdmin reports whether the current process has elevated privileges.
func IsAdmin() bool {
	var token windows.Token
	err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token)
	if err != nil {
		return false
	}
	defer token.Close()

	type tokenElevation struct {
		TokenIsElevated uint32
	}
	var elevation tokenElevation
	var outLen uint32
	err = windows.GetTokenInformation(
		token,
		windows.TokenElevation,
		(*byte)(unsafe.Pointer(&elevation)),
		uint32(unsafe.Sizeof(elevation)),
		&outLen,
	)
	if err != nil {
		return false
	}
	return elevation.TokenIsElevated != 0
}

// EnsureElevated re-launches the current executable with UAC elevation when needed.
// Returns true if the current process is already elevated (caller should continue).
// Returns false if a elevated child was started (caller should exit).
func EnsureElevated() (bool, error) {
	if IsAdmin() {
		return true, nil
	}

	exe, err := os.Executable()
	if err != nil {
		return false, err
	}

	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	args, _ := syscall.UTF16PtrFromString(strings.Join(os.Args[1:], " "))
	cwd, _ := syscall.UTF16PtrFromString("")
	var showCmd int32 = 1 // SW_SHOWNORMAL

	err = windows.ShellExecute(0, verb, file, args, cwd, showCmd)
	if err != nil {
		return false, err
	}
	return false, nil
}
