$ErrorActionPreference = 'Stop'
[Console]::InputEncoding = [Text.UTF8Encoding]::new($false)
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
if ($null -eq $spec) { $spec = [Console]::In.ReadToEnd() | ConvertFrom-Json }
$group = 'Exitnode.WindowsSandbox.ManagedApps'
$prefix = 'Exitnode-WindowsManaged-App-'
$userScope = ''
if ($spec.sid) {
    $sid = [Security.Principal.SecurityIdentifier]::new([string]$spec.sid)
    if ($sid.Value -notmatch '^S-1-5-21-(\d+-){3}\d+$' -and $sid.Value -notmatch '^S-1-12-1-(\d+-){3}\d+$') {
        throw 'Expected an account SID'
    }
    $userScope = "D:(A;;CC;;;$($sid.Value))"
    $group = "Exitnode.ManagedApps/$($sid.Value)"
    $prefix = "Exitnode-ManagedApp-$($sid.Value)-"
}
$names = @(1..8 | ForEach-Object { "$prefix$_" })
# GPT: Cover IPv4 outside loopback and both IPv6 halves without using the unsupported /0 prefix.
$outsideLoopback = @(
    '0.0.0.0/2','64.0.0.0/3','96.0.0.0/4','112.0.0.0/5',
    '120.0.0.0/6','124.0.0.0/7','126.0.0.0/8','128.0.0.0/1','::/1','8000::/1'
)
$masks = @{ '128.0.0.0'=1; '192.0.0.0'=2; '224.0.0.0'=3; '240.0.0.0'=4; '248.0.0.0'=5; '252.0.0.0'=6; '254.0.0.0'=7; '255.0.0.0'=8 }

function Canonical-Scope([string[]]$list) {
    foreach ($value in $list) {
        $address,$prefixLength=$value.Split('/')
        if (!$prefixLength) { return }
        if ($masks.ContainsKey($prefixLength)) { $prefixLength=$masks[$prefixLength] }
        "$(([Net.IPAddress]::Parse($address)).ToString())/$prefixLength"
    }
}

function Get-Owned([string]$store) {
    $readErrors = @()
    $entries = @(Get-NetFirewallRule -Name $names -PolicyStore $store -ErrorAction SilentlyContinue -ErrorVariable readErrors)
    foreach ($failure in $readErrors) {
        if ($failure.CategoryInfo.Category -ne 'ObjectNotFound') { throw $failure }
    }
    foreach ($entry in $entries) {
        if ($entry.Group -cne $group -or $entry.Description -cne "$group/v1 $($entry.Name)") {
            throw 'A firewall rule uses a reserved managed-app name'
        }
    }
    return $entries
}

function Is-Effective([string[]]$programs) {
    $profiles = @(Get-NetFirewallProfile -PolicyStore ActiveStore)
    if ($profiles.Count -ne 3 -or @($profiles | Where-Object { [string]$_.Enabled -ne 'True' }).Count) { return $false }
    $entries = @(Get-Owned 'ActiveStore')
    if ($entries.Count -ne $programs.Count) { return $false }
    for ($i=0; $i -lt $programs.Count; $i++) {
        $entry = $entries | Where-Object Name -CEQ $names[$i]
        if (!$entry -or [string]$entry.Direction -ne 'Outbound' -or [string]$entry.Action -ne 'Block' -or
            [string]$entry.Enabled -ne 'True' -or [string]$entry.Profile -ne 'Any') { return $false }
        if ($userScope) {
            $security = $entry | Get-NetFirewallSecurityFilter
            $acl = ([Security.AccessControl.RawSecurityDescriptor]::new([string]$security.LocalUser)).DiscretionaryAcl
            if ($acl.Count -ne 1 -or $acl[0].AceType -ne 'AccessAllowed' -or
                $acl[0].AccessMask -ne 1 -or $acl[0].SecurityIdentifier -ne $sid) { return $false }
        }
        $app = $entry | Get-NetFirewallApplicationFilter
        $port = $entry | Get-NetFirewallPortFilter
        $addresses = $entry | Get-NetFirewallAddressFilter
        if ($app.Program -ine $programs[$i] -or [string]$port.Protocol -ne 'Any' -or
            ($port.LocalPort -join ',') -ne 'Any' -or ($port.RemotePort -join ',') -ne 'Any' -or
            ($addresses.LocalAddress -join ',') -ne 'Any' -or
            ((Canonical-Scope $outsideLoopback | Sort-Object) -join ',') -cne ((Canonical-Scope $addresses.RemoteAddress | Sort-Object) -join ',')) { return $false }
    }
    return $true
}

$persistent = @(Get-Owned 'PersistentStore')
switch ($spec.action) {
    'inspect' {
        $programs = @($persistent | Sort-Object Name | ForEach-Object { [string](($_ | Get-NetFirewallApplicationFilter).Program) })
        @{ programs=$programs; effective=([bool]$programs.Count -and (Is-Effective $programs)) } | ConvertTo-Json -Compress
    }
    'verify' {
        @{ programs=@($spec.programs); effective=(Is-Effective @($spec.programs)) } | ConvertTo-Json -Compress
    }
    'install' {
        if ($persistent.Count) { throw 'Managed-app rules are already installed' }
        $programs = @($spec.programs)
        if ($programs.Count -lt 1 -or $programs.Count -gt $names.Count) { throw 'Select one to eight executables' }
        $created = @()
        try {
            for ($i=0; $i -lt $programs.Count; $i++) {
                $name = $names[$i]
                $scope = @{}
                if ($userScope) { $scope.LocalUser = $userScope }
                New-NetFirewallRule @scope -Name $name -DisplayName $name -Group $group -Description "$group/v1 $name" -Program $programs[$i] -Direction Outbound -Action Block -Enabled True -Profile Any -Protocol Any -RemoteAddress $outsideLoopback -PolicyStore PersistentStore | Out-Null
                $created += $name
            }
            if (!(Is-Effective $programs)) { throw 'Managed-app rules are not effective' }
        } catch {
            if ($created.Count) { Remove-NetFirewallRule -Name $created -PolicyStore PersistentStore -ErrorAction SilentlyContinue }
            throw
        }
    }
    'remove' {
        if ($persistent.Count) { Remove-NetFirewallRule -Name @($persistent.Name) -PolicyStore PersistentStore }
        if (@(Get-Owned 'PersistentStore').Count -or @(Get-Owned 'ActiveStore').Count) { throw 'Managed-app rules were not removed' }
    }
    default { throw 'Unknown managed-app operation' }
}
