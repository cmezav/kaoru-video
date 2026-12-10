//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os/exec"
)

func launch(url, root string) error { return exec.Command("xdg-open", url).Start() }
func chooseDir() (string, error)    { return "", errors.New("Escribe la ruta manualmente") }
func openDir(p string) error        { return exec.Command("xdg-open", p).Start() }
func report(e error)                { fmt.Println(e) }

func lockInstance() error { return nil }
