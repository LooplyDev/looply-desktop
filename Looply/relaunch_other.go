//go:build !windows

package main

import "errors"

func relaunch() error { return errors.New("relaunch is only supported on Windows") }
