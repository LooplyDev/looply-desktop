//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

// stageInstall starts a detached PowerShell helper that waits for this
// process to exit, runs the NSIS installer silently (elevating through the
// usual Windows prompt when needed) and launches the freshly installed app.
func stageInstall(installerPath string) error {
	scriptPath := filepath.Join(filepath.Dir(installerPath), "apply-update.ps1")
	appExe := updateInstallTarget()
	script := `param([int]$LooplyPid, [string]$Installer, [string]$AppExe)
try { Wait-Process -Id $LooplyPid -Timeout 30 -ErrorAction SilentlyContinue } catch {}
Start-Sleep -Milliseconds 500
try {
    Start-Process -FilePath $Installer -ArgumentList '/S' -Verb RunAs -Wait -ErrorAction Stop
    Start-Sleep -Milliseconds 700
} catch {}
if (Test-Path -LiteralPath $AppExe) { Start-Process -FilePath $AppExe }
Start-Sleep -Seconds 2
if (Test-Path -LiteralPath $Installer) { Remove-Item -LiteralPath $Installer -Force -ErrorAction SilentlyContinue }
`
	// UTF-8 with BOM so Windows PowerShell 5.1 reads the script reliably.
	if err := os.WriteFile(scriptPath, append([]byte{0xEF, 0xBB, 0xBF}, []byte(script)...), 0o644); err != nil {
		return err
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden",
		"-File", scriptPath, "-LooplyPid", strconv.Itoa(os.Getpid()), "-Installer", installerPath, "-AppExe", appExe)
	cmd.Dir = filepath.Dir(installerPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x00000008 | 0x00000200}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
