//go:build windows

package main

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	versionDLL              = windows.NewLazySystemDLL("version.dll")
	getFileVersionInfoSizeW = versionDLL.NewProc("GetFileVersionInfoSizeW")
	getFileVersionInfoW     = versionDLL.NewProc("GetFileVersionInfoW")
	verQueryValueW          = versionDLL.NewProc("VerQueryValueW")
)

type vsFixedFileInfo struct {
	Signature        uint32
	StructVersion    uint32
	FileVersionMS    uint32
	FileVersionLS    uint32
	ProductVersionMS uint32
	ProductVersionLS uint32
	FileFlagsMask    uint32
	FileFlags        uint32
	FileOS           uint32
	FileType         uint32
	FileSubtype      uint32
	FileDateMS       uint32
	FileDateLS       uint32
}

func currentExecutableVersion() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	return windowsFileVersion(executable)
}

func windowsFileVersion(path string) string {
	pathPointer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}

	var handle uint32
	size, _, _ := getFileVersionInfoSizeW.Call(
		uintptr(unsafe.Pointer(pathPointer)),
		uintptr(unsafe.Pointer(&handle)),
	)
	if size == 0 {
		return ""
	}

	data := make([]byte, size)
	result, _, _ := getFileVersionInfoW.Call(
		uintptr(unsafe.Pointer(pathPointer)),
		0,
		size,
		uintptr(unsafe.Pointer(&data[0])),
	)
	if result == 0 {
		return ""
	}

	root, _ := windows.UTF16PtrFromString(`\`)
	var value unsafe.Pointer
	var valueLength uint32
	result, _, _ = verQueryValueW.Call(
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(unsafe.Pointer(root)),
		uintptr(unsafe.Pointer(&value)),
		uintptr(unsafe.Pointer(&valueLength)),
	)
	if result == 0 || value == nil || valueLength < uint32(unsafe.Sizeof(vsFixedFileInfo{})) {
		return ""
	}

	info := (*vsFixedFileInfo)(value)
	if info.Signature != 0xFEEF04BD {
		return ""
	}
	version := fmt.Sprintf("%d.%d.%d",
		info.FileVersionMS>>16,
		info.FileVersionMS&0xffff,
		info.FileVersionLS>>16,
	)
	if revision := info.FileVersionLS & 0xffff; revision != 0 {
		version += fmt.Sprintf(".%d", revision)
	}
	return version
}
