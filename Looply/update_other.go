//go:build !windows

package main

import "errors"

func stageInstall(string) error {
	return errors.New("otomatik güncelleme yalnızca Windows'ta desteklenir")
}
