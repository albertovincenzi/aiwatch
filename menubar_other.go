//go:build !darwin

package main

import "errors"

func runMenubar() error { return errors.New("--menubar works on macOS only") }

func setAutostart(bool) error { return errors.New("autostart works on macOS only") }
