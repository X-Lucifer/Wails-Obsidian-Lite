//go:build !production

package main

import "io/fs"

// Wails serves the Vite dev server instead of bundled assets in development.
var frontendAssets fs.FS
