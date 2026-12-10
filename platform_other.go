//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

func chooseDir() (string, error) { return "", errors.New("Escribe la ruta manualmente") }
func openDir(p string) error     { return exec.Command("xdg-open", p).Start() }
func report(e error)             { fmt.Fprintln(os.Stderr, e) }

func lockInstance() error { return nil }
