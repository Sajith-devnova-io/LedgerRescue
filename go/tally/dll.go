//go:build windows

// Package tally is a pure-Go client for ledgerrescue_ffi.dll, the compiled,
// read-only Tally (.1800 / .900) database reader. It calls the DLL's plain C
// functions directly through Go's syscall package - there is no cgo, no C
// compiler needed to build or use this package, and no access to the Rust
// source that decodes the Tally format. Ship ledgerrescue_ffi.dll next to
// your program's .exe (Windows looks there first) or put it on PATH.
package tally

import (
	"fmt"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

var (
	dllOnce sync.Once
	dllErr  error
	dll     *syscall.LazyDLL

	procLastError      *syscall.LazyProc
	procFreeString     *syscall.LazyProc
	procDiscover       *syscall.LazyProc
	procOpen           *syscall.LazyProc
	procClose          *syscall.LazyProc
	procCompanyJSON    *syscall.LazyProc
	procMastersJSON    *syscall.LazyProc
	procVouchersJSON   *syscall.LazyProc
	procDatasetJSON    *syscall.LazyProc
	procCountsJSON     *syscall.LazyProc
	procExportVouchers *syscall.LazyProc
	procVersion        *syscall.LazyProc
)

// dllName can be overridden before the first call (e.g. in tests, to point at
// a build output directory) by setting the LEDGERRESCUE_DLL environment
// variable to a full path instead of just the bare DLL name.
func dllName() string {
	if p := os.Getenv("LEDGERRESCUE_DLL"); p != "" {
		return p
	}
	return "ledgerrescue_ffi.dll"
}

func loadDLL() error {
	dllOnce.Do(func() {
		dll = syscall.NewLazyDLL(dllName())
		if e := dll.Load(); e != nil {
			dllErr = fmt.Errorf("tally: could not load %s: %w (put it next to your .exe or on PATH)", dllName(), e)
			return
		}
		procLastError = dll.NewProc("lr_last_error")
		procFreeString = dll.NewProc("lr_free_string")
		procDiscover = dll.NewProc("lr_discover_companies_json")
		procOpen = dll.NewProc("lr_open")
		procClose = dll.NewProc("lr_close")
		procCompanyJSON = dll.NewProc("lr_company_json")
		procMastersJSON = dll.NewProc("lr_masters_json")
		procVouchersJSON = dll.NewProc("lr_vouchers_json")
		procDatasetJSON = dll.NewProc("lr_dataset_json")
		procCountsJSON = dll.NewProc("lr_voucher_export_counts_json")
		procExportVouchers = dll.NewProc("lr_export_vouchers_excel")
		procVersion = dll.NewProc("lr_version")
	})
	return dllErr
}

// cString returns a NUL-terminated UTF-8 byte slice and a pointer to it, for
// passing a Go string as a C `const char*`. The slice must be kept alive
// (referenced) for as long as the pointer may be used - callers keep it on
// the stack alongside the Call that uses it.
func cString(s string) (unsafe.Pointer, []byte) {
	b := append([]byte(s), 0)
	return unsafe.Pointer(&b[0]), b
}

// readCString reads a NUL-terminated UTF-8 string out of the DLL's own
// address space, given a pointer a DLL call returned as a uintptr. This is
// the one place in the package that turns such a uintptr back into a
// pointer; every other function goes through this or takeCString.
func readCString(addr uintptr) string {
	if addr == 0 {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Pointer(addr + uintptr(n))) != 0 { //nolint:govet // addr comes from a live DLL call, not a stored uintptr
		n++
	}
	buf := unsafe.Slice((*byte)(unsafe.Pointer(addr)), n) //nolint:govet
	return string(buf)
}

// takeCString reads a NUL-terminated UTF-8 string from the address a DLL call
// returned, then frees that buffer via lr_free_string. Returns "" for a null
// pointer (the DLL's way of reporting an error; use LastError() to read why).
// Only use this for a pointer the DLL documents as caller-owned (the
// lr_*_json / lr_*_excel results) - never on lr_last_error's or lr_version's
// return value, which the DLL keeps and frees itself.
func takeCString(addr uintptr) string {
	if addr == 0 {
		return ""
	}
	defer procFreeString.Call(addr)
	return readCString(addr)
}

// LastError returns the DLL's description of why the most recent call on
// this goroutine's OS thread failed. Only meaningful right after a call that
// returned an error; Go does not guarantee a goroutine keeps the same OS
// thread between calls, so read it immediately, not later.
func LastError() string {
	if loadDLL() != nil {
		return ""
	}
	r, _, _ := procLastError.Call()
	return readCString(r)
}

// Version returns ledgerrescue_ffi.dll's own version string, e.g. "0.1.0".
func Version() (string, error) {
	if err := loadDLL(); err != nil {
		return "", err
	}
	r, _, _ := procVersion.Call()
	return readCString(r), nil
}
