$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Net.Http
$repo = 'dj-nic/ascii-aquarium-panorama'
$release = gh api "repos/$repo/releases/tags/v4.3.2" | ConvertFrom-Json
$asset = ($release.assets | Where-Object name -eq "master.tar.xz").url
if (!$asset -or !$asset.StartsWith("https://api.github.com/repos/$repo/releases/assets/")) {throw 'Release fehlt'}
$handler = [Net.Http.HttpClientHandler]::new()
$handler.AllowAutoRedirect = $false
$client = [Net.Http.HttpClient]::new($handler)
try {
    $client.DefaultRequestHeaders.UserAgent.ParseAdd('Panorama/4')
    $client.DefaultRequestHeaders.Accept.ParseAdd('application/octet-stream')
    $client.DefaultRequestHeaders.Authorization = [Net.Http.Headers.AuthenticationHeaderValue]::new('Bearer',(gh auth token --hostname github.com))
    $url = $client.GetAsync($asset).GetAwaiter().GetResult().Headers.Location
    if ($url.Scheme -ne 'https' -or $url.Host -ne 'release-assets.githubusercontent.com' -or $url.AbsoluteUri.Contains("'")) {throw 'Kein gueltiger GitHub-Downloadlink'}
    Set-Clipboard -Value ('COMMAND').Replace('DOWNLOAD_URL',$url.AbsoluteUri)
    Write-Host 'Befehl in Zwischenablage. Jetzt in Pi Connect einfuegen. Link privat halten.'
} finally {$client.Dispose()}
