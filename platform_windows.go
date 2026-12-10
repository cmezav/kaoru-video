package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

func hidden(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func chooseDir() (string, error) {
	b, e := hidden("powershell.exe", "-NoProfile", "-STA", "-Command", `Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description='Kaoru Video: carpeta de capturas'; if($d.ShowDialog() -eq 'OK'){[Console]::OutputEncoding=[Text.Encoding]::UTF8; [Console]::Write($d.SelectedPath)}`).Output()
	return strings.TrimSpace(string(b)), e
}
func openDir(p string) error { return exec.Command("explorer.exe", p).Start() }
func report(e error) {
	if os.Getenv("KAORU_DESKTOP") == "1" {
		fmt.Fprintln(os.Stderr, e)
		return
	}
	msg := strings.ReplaceAll(e.Error(), "'", "''")
	_ = hidden("powershell.exe", "-NoProfile", "-Command", fmt.Sprintf("Add-Type -AssemblyName PresentationFramework; [System.Windows.MessageBox]::Show('%s','Kaoru Video')", msg)).Run()
}

// A named mutex is released by Windows when the process exits, even after a crash.
func lockInstance() error {
	k := syscall.NewLazyDLL("kernel32.dll")
	p := k.NewProc("CreateMutexW")
	name, _ := syscall.UTF16PtrFromString(`Local\KaoruVideoStudio`)
	h, _, e := p.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return e
	}
	if e == syscall.Errno(183) {
		syscall.CloseHandle(syscall.Handle(h))
		return errors.New("Kaoru Video ya está abierto. Usa su ventana o espera a que cierre el proceso.")
	}
	return nil
}
