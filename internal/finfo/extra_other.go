//go:build !darwin

package finfo

import "errors"

var errNoDarwin = errors.New("macOS only")

func readExtra(in *Info) {}

func SetHideExt(path string, on bool) error { return errNoDarwin }
func SetHidden(path string, on bool) error  { return errNoDarwin }
func SetLocked(path string, on bool) error  { return errNoDarwin }
