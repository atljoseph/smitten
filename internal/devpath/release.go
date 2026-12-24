//go:build !dev

// Package devpath answers where the repo root is, but only in a dev build
// (go build -tags dev); a release build has no such folder and answers "".
package devpath

// Root is empty in a release build.
func Root() string { return "" }
