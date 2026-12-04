//go:build windows

package clip

import (
	"bytes"
	"os/exec"
)

// Everything is base64 on stdout so multi-line text, unicode and CRLF survive.
const psScript = `
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
function B64([string]$s) { [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($s)) }
$cb = [System.Windows.Forms.Clipboard]
$files = $cb::GetFileDropList()
if ($files -and $files.Count -gt 0) {
  foreach ($f in $files) { Write-Output ('FILE:' + (B64 $f)) }
  exit
}
if ($cb::ContainsImage()) {
  $img = $cb::GetImage()
  $ms = New-Object System.IO.MemoryStream
  $img.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
  Write-Output ('IMG:' + [Convert]::ToBase64String($ms.ToArray()))
  exit
}
if ($cb::ContainsText()) { Write-Output ('TEXT:' + (B64 ($cb::GetText()))) }
`

// Read inspects the Windows clipboard through PowerShell -STA.
func Read() (Content, error) {
	var buf bytes.Buffer
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-NonInteractive", "-Command", psScript)
	cmd.Stdout = &buf
	if err := cmd.Run(); err != nil {
		return Content{}, err
	}
	return parseWindowsOutput(buf.String()), nil
}
