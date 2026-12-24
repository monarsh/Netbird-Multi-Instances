# Installs the program on a disposable Windows host and checks the instance life
# cycle. Usage: multi/test/installer.ps1 -Packages <directory with the installer>
param([Parameter(Mandatory)][string]$Packages)
$ErrorActionPreference = 'Stop'
$installer = (Get-ChildItem "$Packages\netbird_installer_*_windows_amd64.exe").FullName
$dir = "$env:ProgramFiles\Netbird"
$netbird = "$dir\netbird.exe"

function Assert($condition, $text) { if (-not $condition) { throw "FAIL $text" }; Write-Host "PASS $text" }
function Run { & $netbird @args; if ($LASTEXITCODE -ne 0) { throw "netbird $args failed with $LASTEXITCODE" } }
function WaitService($name) {
    for ($i = 0; $i -lt 40; $i++) {
        if ((Get-Service $name -ErrorAction SilentlyContinue).Status -eq 'Running') { return $true }
        Start-Sleep -Milliseconds 500
    }
    return $false
}
function Install { Start-Process $installer -ArgumentList '/S' -Wait }

Install
Assert (WaitService 'Netbird') 'default service runs after installation'
Run instance --version

Run instance add work
Run instance add home --management-url https://netbird.example.com:443
Assert (WaitService 'Netbird-work') 'work service runs'
Assert (WaitService 'Netbird-home') 'home service runs'
Assert (WaitService 'Netbird') 'default service still runs'
$list = Run instance list
$list | Write-Host
Assert (($list | Select-String running).Count -eq 3) 'list shows three running instances'
$pipes = [System.IO.Directory]::GetFiles('\\.\pipe\')
Assert (($pipes -match 'netbird-work').Count -gt 0) 'work daemon has its own pipe'
Run --instance work status
Run --instance home status
Assert (Test-Path "$env:ProgramData\Netbird-work") 'work instance has its own data directory'

Assert (Select-String -Quiet 'netbird.example.com' "$env:ProgramData\Netbird-home\default.json") 'home instance keeps its management server'

# The UI runs once per instance.
$ui = Start-Process "$dir\netbird-ui.exe" -PassThru
$uiWork = Start-Process "$dir\netbird-ui.exe" -ArgumentList '--instance', 'work' -PassThru
Start-Sleep 10
Assert (-not $ui.HasExited) 'default UI runs'
Assert (-not $uiWork.HasExited) 'work UI runs next to it'

Install
Assert (WaitService 'Netbird') 'default service runs after upgrade'
Assert (WaitService 'Netbird-work') 'work service runs after upgrade'
Assert (WaitService 'Netbird-home') 'home service runs after upgrade'

Run instance remove home --purge
Assert (-not (Get-Service 'Netbird-home' -ErrorAction SilentlyContinue)) 'home service is gone'
Assert (-not (Test-Path "$env:ProgramData\Netbird-home")) 'home data is gone'
Assert (WaitService 'Netbird-work') 'work service is not affected'

Start-Process "$dir\netbird_uninstall.exe" -ArgumentList '/S', "_?=$dir" -Wait
Assert (-not (Get-Service 'Netbird*' -ErrorAction SilentlyContinue)) 'uninstallation removes all services'
