$ErrorActionPreference = 'Stop'
$inputSpec = [Console]::In.ReadToEnd() | ConvertFrom-Json
$group = 'Exitnode.WindowsSandbox.RouteGuard'
$ownerPrefix = 'Exitnode.WindowsSandbox.RouteGuard/v1 '
$rules = [ordered]@{
    'Exitnode-WindowsPreview-Direct-TCP' = 'TCP'
    'Exitnode-WindowsPreview-Direct-UDP' = 'UDP'
}
$names = @($rules.Keys | ForEach-Object { [string]$_ })

function Get-Owned([string]$store) {
    @(Get-NetFirewallRule -Name $names -PolicyStore $store -ErrorAction SilentlyContinue)
}

function Get-Scope($entries) {
    $domains = @($entries | ForEach-Object {
        if ($_.Group -ne $group -or !$_.Description.StartsWith($ownerPrefix, [StringComparison]::Ordinal)) {
            throw 'A firewall rule uses a reserved Exitnode name'
        }
        $_.Description.Substring($ownerPrefix.Length)
    } | Sort-Object -Unique)
    if ($domains.Count -gt 1) { throw 'Exitnode firewall rule ownership differs' }
    if ($domains.Count) { return $domains[0] }
    return ''
}

function Is-Effective([string]$domain, [string[]]$addresses) {
    $profiles = @(Get-NetFirewallProfile -PolicyStore ActiveStore)
    if ($profiles.Count -ne 3 -or @($profiles | Where-Object { [string]$_.Enabled -ne 'True' }).Count) {
        return $false
    }
    $active = @(Get-Owned 'ActiveStore')
    if ($active.Count -ne 2 -or (Get-Scope $active) -cne $domain) { return $false }
    $expected = @($addresses | ForEach-Object { ([Net.IPAddress]::Parse($_)).ToString() } | Sort-Object -Unique)
    foreach ($rule in $active) {
        if ([string]$rule.Direction -ne 'Outbound' -or [string]$rule.Action -ne 'Block' -or
            [string]$rule.Enabled -ne 'True' -or [string]$rule.Profile -ne 'Any') { return $false }
        $port = $rule | Get-NetFirewallPortFilter
        $protocol = [string]$port.Protocol
        $name = $rules[$rule.Name]
        $number = if ($name -eq 'TCP') { '6' } else { '17' }
        if (($protocol -ne $name -and $protocol -ne $number) -or ($port.RemotePort -join ',') -ne '443') {
            return $false
        }
        $ipFilter = $rule | Get-NetFirewallAddressFilter
        $actual = @($ipFilter.RemoteAddress | ForEach-Object { ([Net.IPAddress]::Parse($_)).ToString() } | Sort-Object -Unique)
        if (!$expected.Count -or ($expected -join ',') -cne ($actual -join ',')) { return $false }
    }
    return $true
}

$current = @(Get-Owned 'PersistentStore')
$scope = Get-Scope $current
$domain = [string]$inputSpec.domain
switch ($inputSpec.action) {
    'inspect' {
        $addresses = @($current | Get-NetFirewallAddressFilter | ForEach-Object { $_.RemoteAddress })
        @{domain=$scope;effective=($scope -and (Is-Effective $scope $addresses))} | ConvertTo-Json -Compress
    }
    'verify' {
        @{domain=$scope;effective=($scope -ceq $domain -and (Is-Effective $domain $inputSpec.addresses))} | ConvertTo-Json -Compress
    }
    'install' {
        if ($current.Count) { throw 'Exitnode firewall rules already exist' }
        if (!$domain -or !$inputSpec.addresses.Count) { throw 'Missing domain or public addresses' }
        $created = @()
        try {
            foreach ($name in $names) {
                New-NetFirewallRule -Name $name -DisplayName $name -Group $group -Description ($ownerPrefix+$domain) -Enabled True -Profile Any -PolicyStore PersistentStore -Direction Outbound -Action Block -Protocol $rules[$name] -RemotePort 443 -RemoteAddress $inputSpec.addresses | Out-Null
                $created += $name
            }
            if (!(Is-Effective $domain $inputSpec.addresses)) { throw 'Exitnode firewall rules are not effective' }
        } catch {
            if ($created.Count) { Remove-NetFirewallRule -Name $created -PolicyStore PersistentStore -ErrorAction SilentlyContinue }
            throw
        }
        @{domain=$domain;effective=$true} | ConvertTo-Json -Compress
    }
    'remove' {
        if ($current.Count) {
            if ($scope -cne $domain) { throw 'Firewall rules belong to another domain' }
            Remove-NetFirewallRule -Name @($current.Name) -PolicyStore PersistentStore
        }
        if (@(Get-Owned 'PersistentStore').Count -or @(Get-Owned 'ActiveStore').Count) { throw 'Exitnode firewall rules were not removed' }
        @{domain='';effective=$false} | ConvertTo-Json -Compress
    }
    default { throw 'Unknown firewall action' }
}
