# Run only as the disposable Windows Sandbox user. The mapped input is read-only.
$ErrorActionPreference = 'Stop'
if ($env:USERNAME -ne 'WDAGUtilityAccount') { throw 'This test must run inside Windows Sandbox.' }

$domain = 'speed.cloudflare.com'
$loopback = [ipaddress]'127.77.77.77'
$testDir = 'C:\exitnode-input'
$reportDir = 'C:\exitnode-report'
$bridge = Join-Path $testDir 'windows-route.exe'
$invitation = Join-Path $testDir 'invite.json'
$relay = (Get-Content -Raw -LiteralPath $invitation | ConvertFrom-Json).server
$relayPort = [int]($relay -replace '^.*:', '')
if ($relayPort -lt 1 -or $relayPort -gt 65535) { throw 'Invalid relay port.' }

$hostsFile = Join-Path $env:SystemRoot 'System32\drivers\etc\hosts'
$original = $null
$mappingApplied = $false
$bridgeProcess = $null
$ruleName = 'Exitnode-Sandbox-' + [guid]::NewGuid().ToString('N')
$report = [ordered]@{ state = 'starting'; client = 'Go net/http'; domain = $domain }
$utf8 = [Text.UTF8Encoding]::new($false)

function Save-Report {
    [IO.File]::WriteAllText((Join-Path $reportDir 'result.json'), ($report | ConvertTo-Json -Depth 4), $utf8)
}

# GPT: Capture the guest bridge's streams without redirecting into mapped files at startup.
function Start-Bridge {
    $process = [Diagnostics.Process]::new()
    $process.StartInfo.FileName = $bridge
    $process.StartInfo.Arguments = "-domain $domain -invite-file $invitation -run"
    $process.StartInfo.UseShellExecute = $false
    $process.StartInfo.CreateNoWindow = $true
    $process.StartInfo.RedirectStandardOutput = $true
    $process.StartInfo.RedirectStandardError = $true
    if (!$process.Start()) { throw 'The bridge process could not be created.' }
    $process
}

# GPT: Test the native resolver and certificate validation with a separate HTTPS client.
function Request-Https([string]$uri, [string]$bodyPath) {
    $wire = & (Join-Path $testDir 'https-probe.exe') -url $uri -out $bodyPath
    $code = $LASTEXITCODE
    $fields = ([string]$wire).Split('|')
    [pscustomobject]@{ exit = $code; http = $fields[0]; peer = $fields[1]; tls_seconds = $fields[2]; request_error = $fields[3] }
}

$exitCode = 1
try {
    Save-Report
    $original = [IO.File]::ReadAllBytes($hostsFile)
    $text = [Text.Encoding]::UTF8.GetString($original)
    $name = [regex]::Escape($domain)
    if ($text -match "(?im)^[^#\r\n]*\s$name(?:\s|#|$)") { throw 'The chosen domain already has a hosts entry.' }

    $bridgeProcess = Start-Bridge
    $bridgeOut = $bridgeProcess.StandardOutput.ReadToEndAsync()
    $bridgeErr = $bridgeProcess.StandardError.ReadToEndAsync()
    $deadline = [DateTime]::UtcNow.AddSeconds(12)
    while (!(Get-NetTCPConnection -State Listen -LocalAddress $loopback.ToString() -LocalPort 443 -OwningProcess $bridgeProcess.Id -ErrorAction SilentlyContinue)) {
        if ($bridgeProcess.HasExited -or [DateTime]::UtcNow -gt $deadline) { throw 'The bridge did not start.' }
        Start-Sleep -Milliseconds 250
    }

    $lineBreak = [string][char]13 + [char]10
    $suffix = [Text.Encoding]::ASCII.GetBytes($lineBreak + "$loopback $domain # exitnode-sandbox" + $lineBreak)
    [IO.File]::WriteAllBytes($hostsFile, $original + $suffix)
    $mappingApplied = $true
    Clear-DnsClientCache
    $addresses = @([Net.Dns]::GetHostAddresses($domain))
    $report.system_dns = @($addresses | ForEach-Object ToString)
    if ($addresses.Count -eq 0 -or @($addresses | Where-Object { $_.MapToIPv4() -ne $loopback }).Count -ne 0) {
        throw 'The system resolver returned an address outside the sandbox mapping.'
    }

    $tracePath = Join-Path $env:TEMP 'exitnode-trace.txt'
    $target = "https://$domain/cdn-cgi/trace"
    $control = 'https://example.com/'
    $before = Request-Https $target $tracePath
    $report.selected = $before
    if ($before.exit -ne 0 -or $before.http -ne '200' -or ([ipaddress]$before.peer).MapToIPv4() -ne $loopback) {
        throw 'The selected site did not answer over the loopback bridge.'
    }

    $trace = [regex]::Match([IO.File]::ReadAllText($tracePath), '(?m)^ip=([^\r\n]+)')
    $publicIP = $null
    if (!$trace.Success -or ![ipaddress]::TryParse($trace.Groups[1].Value, [ref]$publicIP)) { throw 'Invalid trace address.' }
    $hash = [Security.Cryptography.SHA256]::Create()
    try {
        $bytes = $hash.ComputeHash([Text.Encoding]::ASCII.GetBytes($publicIP.ToString()))
        $actual = [BitConverter]::ToString($bytes).Replace('-', '')
        $expected = [IO.File]::ReadAllText((Join-Path $testDir 'expected-sha256.txt')).Trim()
        $report.owner_ip_matches = $actual -eq $expected
        if (!$report.owner_ip_matches) { throw 'The destination reported an unexpected exit address.' }
    } finally {
        $hash.Dispose()
        Remove-Item -LiteralPath $tracePath -ErrorAction SilentlyContinue
    }

    $report.control = Request-Https $control 'NUL'
    if ($report.control.exit -ne 0 -or $report.control.http -ne '200') { throw 'Control site failed.' }

    # Block only the bridge's upstream connections inside the guest.
    $firewallOptions = @{
        Name = $ruleName; DisplayName = $ruleName; Direction = 'Outbound'; Action = 'Block'
        Program = $bridge; Protocol = 'TCP'; RemotePort = $relayPort
    }
    New-NetFirewallRule @firewallOptions | Out-Null
    $report.upstream_blocked = Request-Https $target 'NUL'
    $report.control_during_block = Request-Https $control 'NUL'
    if ($report.upstream_blocked.exit -eq 0 -or $report.upstream_blocked.http -ne '000' -or
        $report.control_during_block.exit -ne 0 -or $report.control_during_block.http -ne '200') {
        throw 'Unexpected behavior during the upstream outage.'
    }
    Remove-NetFirewallRule -Name $ruleName

    $report.recovered = Request-Https $target 'NUL'
    if ($report.recovered.exit -ne 0 -or $report.recovered.http -ne '200') { throw 'The route did not recover.' }
    $bridgeProcess.Kill()
    $bridgeProcess.WaitForExit()
    $report.bridge_stopped = Request-Https $target 'NUL'
    if ($report.bridge_stopped.exit -eq 0 -or $report.bridge_stopped.http -ne '000') { throw 'Unexpected result after stopping the bridge.' }

    $report.state = 'passed'
    $exitCode = 0
} catch {
    $report.state = 'failed'
    $report.error = $_.Exception.Message
} finally {
    Remove-NetFirewallRule -Name $ruleName -ErrorAction SilentlyContinue
    if ($bridgeProcess) {
        if (!$bridgeProcess.HasExited) { $bridgeProcess.Kill() }
        $bridgeProcess.WaitForExit()
        [IO.File]::WriteAllText((Join-Path $reportDir 'bridge.out'), $bridgeOut.GetAwaiter().GetResult(), $utf8)
        [IO.File]::WriteAllText((Join-Path $reportDir 'bridge.err'), $bridgeErr.GetAwaiter().GetResult(), $utf8)
        $bridgeProcess.Dispose()
    }
    if ($mappingApplied) {
        [IO.File]::WriteAllBytes($hostsFile, $original)
        Clear-DnsClientCache
        $report.hosts_restored = [Convert]::ToBase64String([IO.File]::ReadAllBytes($hostsFile)) -eq [Convert]::ToBase64String($original)
    }
    Save-Report
}
exit $exitCode
