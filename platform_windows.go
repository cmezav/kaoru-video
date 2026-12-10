package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func hidden(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func launch(url, root string) error {
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if base == "" {
			continue
		}
		p := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, e := os.Stat(p); e == nil {
			return exec.Command(p, "--app="+url, "--user-data-dir="+filepath.Join(root, "edge-profile"), "--no-first-run", "--disable-features=msEdgeSidebarV2").Start()
		}
	}
	return hidden("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}
func chooseDir() (string, error) {
	b, e := hidden("powershell.exe", "-NoProfile", "-STA", "-Command", `Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description='Kaoru Video: carpeta de capturas'; if($d.ShowDialog() -eq 'OK'){[Console]::OutputEncoding=[Text.Encoding]::UTF8; [Console]::Write($d.SelectedPath)}`).Output()
	return strings.TrimSpace(string(b)), e
}
func openDir(p string) error { return exec.Command("explorer.exe", p).Start() }
func report(e error) {
	msg := strings.ReplaceAll(e.Error(), "'", "''")
	_ = hidden("powershell.exe", "-NoProfile", "-Command", fmt.Sprintf("Add-Type -AssemblyName PresentationFramework; [System.Windows.MessageBox]::Show('%s','Kaoru Video')", msg)).Run()
}
