//go:build windows

package main

import (
	"errors"
	"sort"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const defaultCharset = 1

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	gdi32               = windows.NewLazySystemDLL("gdi32.dll")
	getDC               = user32.NewProc("GetDC")
	releaseDC           = user32.NewProc("ReleaseDC")
	enumFontFamiliesExW = gdi32.NewProc("EnumFontFamiliesExW")
)

type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

func systemFontFamilies() ([]string, error) {
	hdc, _, _ := getDC.Call(0)
	if hdc == 0 {
		return nil, errors.New("无法读取 Windows 字体设备上下文")
	}
	defer releaseDC.Call(0, hdc)

	families := make(map[string]string)
	callback := windows.NewCallback(func(logFontPointer, _ uintptr, _ uint32, _ uintptr) uintptr {
		font := (*logFontW)(unsafe.Pointer(logFontPointer))
		name := strings.TrimSpace(windows.UTF16ToString(font.FaceName[:]))
		if name == "" || strings.HasPrefix(name, "@") {
			return 1
		}
		lookup := strings.ToLower(name)
		if _, exists := families[lookup]; !exists {
			families[lookup] = name
		}
		return 1
	})

	filter := logFontW{CharSet: defaultCharset}
	result, _, _ := enumFontFamiliesExW.Call(
		hdc,
		uintptr(unsafe.Pointer(&filter)),
		callback,
		0,
		0,
	)
	if result == 0 && len(families) == 0 {
		return nil, errors.New("Windows 没有返回可用字体")
	}

	resultFamilies := make([]string, 0, len(families))
	for _, family := range families {
		resultFamilies = append(resultFamilies, family)
	}
	sort.Slice(resultFamilies, func(i, j int) bool {
		return strings.ToLower(resultFamilies[i]) < strings.ToLower(resultFamilies[j])
	})
	return resultFamilies, nil
}
