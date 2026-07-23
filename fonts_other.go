//go:build !windows

package main

import "errors"

func systemFontFamilies() ([]string, error) {
	return nil, errors.New("当前平台不支持枚举系统字体")
}
