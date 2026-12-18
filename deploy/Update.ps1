param([string]$Root)
$ErrorActionPreference='Stop'
if (!$Root) {
    $cards=@(Get-Volume | Where-Object FileSystemLabel -eq bootfs)
    if ($cards.Count -ne 1 -or !$cards[0].DriveLetter) {throw 'Eine Slave-Karte mit bootfs einlegen.'}
    $Root=$cards[0].DriveLetter.ToString()+':\'
}
$dst=Join-Path $Root 'aqua-v421'
$cmd=Join-Path $Root 'cmdline.txt'
if (!(Select-String -Quiet -LiteralPath (Join-Path $Root 'aquarium-setup.log') -Pattern '^FERTIG slave')) {throw 'Keine fertig eingerichtete Slave-Karte'}
$old=[IO.File]::ReadAllText($cmd).Trim()
if ($old -match 'systemd\.(run|unit)=|[\r\n]' -or $old -notmatch 'root=' -or (Test-Path $dst)) {throw 'Boot-Konfiguration pruefen. Kein zweites Update starten.'}
$files='update.sh','master.tar.xz','SHA256SUMS'
New-Item -ItemType Directory -Path $dst | Out-Null
foreach ($f in $files) {
    $src=Join-Path $PSScriptRoot $f
    Copy-Item -LiteralPath $src -Destination $dst
    if ((Get-FileHash $src).Hash -ne (Get-FileHash (Join-Path $dst $f)).Hash) {throw 'Kopierfehler'}
}
Copy-Item -LiteralPath $cmd -Destination (Join-Path $dst 'cmdline.original')
$new=$old+' systemd.run=/boot/firmware/aqua-v421/update.sh systemd.run_success_action=reboot systemd.run_failure_action=poweroff systemd.unit=kernel-command-line.target'
if($new.Length -gt 1000){throw 'Bootzeile zu lang'}
[IO.File]::WriteAllText($cmd,$new+[char]10,[Text.Encoding]::ASCII)
Write-Host 'Fertig. Karte sicher auswerfen. Pi startet beim Update zweimal.'
