# Run from PowerShell. MAVEN_USER_HOME can point at an empty or populated cache.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
Push-Location -LiteralPath (Join-Path $PSScriptRoot '..')
try {
    $version = & .\mvnw.cmd --version 2>&1
    if ($LASTEXITCODE -ne 0 -or -not ($version -match 'Apache Maven 3\.9\.16\b')) {
        throw "The wrapper did not start the selected Maven distribution. $version"
    }

    # Windows PowerShell 5 presents redirected native stderr as error records.
    $ErrorActionPreference = 'Continue'
    $diagnostic = & .\mvnw.cmd --invalid-option 2>&1
    if ($LASTEXITCODE -eq 0 -or -not ($diagnostic -match 'Unrecognized option: --invalid-option')) {
        throw "Expected the Maven argument error and a failing exit code. $diagnostic"
    }
} finally {
    Pop-Location
}
