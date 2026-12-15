# Installs the base command on Windows from a GitHub release.
#
#   irm https://github.com/treehousetim/agent-base/releases/latest/download/install.ps1 | iex
#
# Run it again to update. Settings, as environment variables:
#   BASE_VERSION      the release to install, such as v0.0.3 (default: the latest)
#   BASE_INSTALL_DIR  where to put base.exe (default: %LOCALAPPDATA%\Programs\base)

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $releases = 'https://github.com/treehousetim/agent-base/releases'

    # PROCESSOR_ARCHITEW6432 is set when a 32-bit PowerShell runs on 64-bit Windows.
    $machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    switch ($machine) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
        default { throw "install: no binary is published for $machine. See $releases" }
    }

    $version = $env:BASE_VERSION
    if (-not $version) {
        # The latest release's page redirects to .../releases/tag/<version>.
        $request = [Net.WebRequest]::Create("$releases/latest")
        $request.Method = 'HEAD'
        $response = $request.GetResponse()
        $version = ($response.ResponseUri.AbsoluteUri -split '/tag/')[-1]
        $response.Close()
    }
    if ($version -notmatch '^v\d+\.\d+\.\d+$') {
        throw "install: couldn't work out the version to install (got `"$version`")"
    }

    $archive = "agent-base_$($version.Substring(1))_windows_$arch.zip"
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("base-install-" + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        $zip = Join-Path $tmp $archive
        $sums = Join-Path $tmp 'checksums.txt'
        try {
            Invoke-WebRequest -UseBasicParsing -Uri "$releases/download/$version/$archive" -OutFile $zip
            Invoke-WebRequest -UseBasicParsing -Uri "$releases/download/$version/checksums.txt" -OutFile $sums
        } catch {
            throw "install: couldn't download $archive for ${version}: $($_.Exception.Message)"
        }

        $want = $null
        foreach ($line in Get-Content $sums) {
            $parts = $line -split '\s+'
            if ($parts.Count -ge 2 -and $parts[1] -eq $archive) { $want = $parts[0] }
        }
        if (-not $want) { throw "install: $archive isn't listed in the checksums for $version" }
        $got = (Get-FileHash -Algorithm SHA256 -Path $zip).Hash
        if ($got -ne $want) { throw "install: the download's checksum doesn't match, so nothing was installed" }

        Expand-Archive -Path $zip -DestinationPath (Join-Path $tmp 'out')

        $dir = $env:BASE_INSTALL_DIR
        if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA 'Programs\base' }
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
        Copy-Item -Force -Path (Join-Path $tmp 'out\base.exe') -Destination (Join-Path $dir 'base.exe')
    } finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }

    Write-Host "Installed base $version to $(Join-Path $dir 'base.exe')"

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not $userPath) { $userPath = '' }
    if (($userPath -split ';') -notcontains $dir) {
        [Environment]::SetEnvironmentVariable('Path', ($userPath.TrimEnd(';') + ';' + $dir).TrimStart(';'), 'User')
        Write-Host "Added $dir to your PATH. Open a new terminal to use base."
    }
    if (($env:Path -split ';') -notcontains $dir) { $env:Path = "$env:Path;$dir" }
}
