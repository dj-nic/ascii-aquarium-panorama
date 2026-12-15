param([Parameter(Mandatory=$true)][ValidateSet("Master","Slave")]$Role, [string]$Root)
$ErrorActionPreference = 'Stop'
if (!$Root) {
    $drive = (Read-Host "Laufwerksbuchstabe von bootfs fuer $Role (z.B. E)").Trim().TrimEnd(':')
    if ($drive -notmatch '^[A-Za-z]$') { throw 'Laufwerksbuchstabe ungueltig' }
    $Root = $drive + ':\'
}
foreach ($item in 'config.txt','cmdline.txt','user-data','meta-data','network-config','kernel8.img') {
    if (!(Test-Path -LiteralPath (Join-Path $Root $item) -PathType Leaf)) { throw "Trixie-64-Bit-Karte nicht erkannt. $item fehlt." }
}
$utf = New-Object System.Text.UTF8Encoding($false,$true)
$path = Join-Path $Root 'user-data'
$data = [IO.File]::ReadAllText($path,$utf)
$network = [IO.File]::ReadAllText((Join-Path $Root 'network-config'),$utf)
if (($network + [Environment]::NewLine + $data) -match '(?im)^\s*["'']?(wifis|access-points)["'']?\s*:') {
    throw 'Bitte im Imager WLAN weglassen und beim ersten Start LAN verwenden.'
}
if ($data -notmatch '^#cloud-config\b' -or $data -match '(?m)^(\.\.\.|---|power_state:)' -or $data.Contains('aquawall-init')) {
    throw 'Nur frische Imager-Karten mit normalem #cloud-config verwenden.'
}
$dir = Join-Path $Root 'aquawall-init'
if (Test-Path -LiteralPath $dir) { throw 'Aquarium ist bereits vorhanden.' }
$zip = Join-Path $PSScriptRoot "Aquarium-$Role.zip"
$hash = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash.ToLowerInvariant()
$cmd = '[bash, /boot/firmware/aquawall-init/start.sh, ' + $Role.ToLowerInvariant() + ', ' + $hash + ']'
$data = $data.Replace([char]13 + [string][char]10,[string][char]10)
$nl = [string][char]10
if ($data -match '(?m)^runcmd\s*:') {
    $m = [regex]::Match($data,'(?m)^runcmd:[ \t]*(?:#.*)?\n(?:[ \t]*(?:#.*)?\n)*([ ]*)-(?= )')
    if (!$m.Success) { throw 'Vorhandenes runcmd hat ein unbekanntes Format.' }
    $data = $data.Insert($m.Index+$m.Length-1,'- '+$cmd+$nl+$m.Groups[1].Value)
} else {
    $data += $nl + 'runcmd:' + $nl + '  - ' + $cmd + $nl
}
[void][IO.Directory]::CreateDirectory($dir)
Copy-Item -LiteralPath $zip -Destination (Join-Path $dir 'package.zip')
if ((Get-FileHash -LiteralPath (Join-Path $dir 'package.zip')).Hash -ne $hash) { throw 'Kopierfehler' }
foreach ($name in 'start.sh','setup.sh','aquawall-setup.service') {
    $raw = [IO.File]::ReadAllText((Join-Path $PSScriptRoot $name),$utf)
    [IO.File]::WriteAllText((Join-Path $dir $name),$raw.Replace(([string][char]13),''),$utf)
}
Copy-Item -LiteralPath $path -Destination (Join-Path $dir 'user-data.original')
[IO.File]::WriteAllText($path,$data,$utf)
Write-Host "Fertig. $Role-Karte sicher auswerfen. Pi mit LAN und Internet starten."
