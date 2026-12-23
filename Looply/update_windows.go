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
$log = Join-Path (Split-Path -Parent $Installer) 'update.log'
function Log([string]$m) { try { Add-Content -LiteralPath $log -Value ((Get-Date).ToString('s') + ' ' + $m) -Encoding UTF8 } catch {} }
try {
    $deadline = (Get-Date).AddSeconds(30)
    while ((Get-Date) -lt $deadline -and (Get-Process -Id $LooplyPid -ErrorAction SilentlyContinue)) { Start-Sleep -Milliseconds 200 }
    if (Get-Process -Id $LooplyPid -ErrorAction SilentlyContinue) { Stop-Process -Id $LooplyPid -Force -ErrorAction SilentlyContinue }
    Start-Sleep -Milliseconds 600
    Log "Installing $Installer"
    $p = Start-Process -FilePath $Installer -ArgumentList '/S' -Verb RunAs -PassThru -Wait -ErrorAction Stop
    Log "Installer finished (exit $($p.ExitCode))"
    Start-Sleep -Milliseconds 700
} catch {
    Log "Installer failed: $($_.Exception.Message)"
}
if (Test-Path -LiteralPath $AppExe) {
    Log "Launching $AppExe"
    try { Start-Process -FilePath $AppExe } catch { Log "Launch failed: $($_.Exception.Message)" }
}
Start-Sleep -Seconds 2
if (Test-Path -LiteralPath $Installer) { Remove-Item -LiteralPath $Installer -Force -ErrorAction SilentlyContinue }
if (Test-Path -LiteralPath $PSCommandPath) { Remove-Item -LiteralPath $PSCommandPath -Force -ErrorAction SilentlyContinue }
`
	// UTF-8 with BOM so Windows PowerShell 5.1 reads the script reliably.
	if err := os.WriteFile(scriptPath, append([]byte{0xEF, 0xBB, 0xBF}, []byte(script)...), 0o644); err != nil {
		return err
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden",
		"-File", scriptPath, "-LooplyPid", strconv.Itoa(os.Getpid()), "-Installer", installerPath, "-AppExe", appExe)
	cmd.Dir = filepath.Dir(installerPath)
	// CREATE_NO_WINDOW keeps PowerShell invisible without DETACHED_PROCESS,
	// which prevents Windows PowerShell 5.1 from running a -File script.
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000 | 0x00000200}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
