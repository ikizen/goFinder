//go:build !darwin

package macfile

import (
	"errors"
	"os"
)

func Restore(src, dst string) error     { return errors.New("Atomic restore is only supported on macOS") }
func Trash(path string) (string, error) { return "", errors.New("Trash is only supported on macOS") }
func Identity(info os.FileInfo) string  { return "" }
