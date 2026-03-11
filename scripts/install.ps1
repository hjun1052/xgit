param(
  [string]$Repo = $(if ($env:XGIT_REPO) { $env:XGIT_REPO } else { "hjun1052/xgit" }),
  [string]$Version = $(if ($env:XGIT_VERSION) { $env:XGIT_VERSION } else { "latest" }),
  [string]$BinDir = $(if ($env:XGIT_BIN_DIR) { $env:XGIT_BIN_DIR } else { Join-Path $HOME ".xgit\bin" }),
  [string]$Provider = $(if ($env:XGIT_PROVIDER) { $env:XGIT_PROVIDER } else { "openai" }),
  [string]$ApiKeyEnv = $(if ($env:XGIT_API_KEY_ENV) { $env:XGIT_API_KEY_ENV } else { "" }),
  [string]$GuidedSetup = $(if ($env:XGIT_GUIDED_SETUP) { $env:XGIT_GUIDED_SETUP } else { "auto" }),
  [switch]$ForceGuidedSetup,
  [switch]$NoGuidedSetup,
  [switch]$SkipInit
)

$ErrorActionPreference = "Stop"
$script:ShowStarReminder = $false
$script:InitMode = "skipped"

function Get-RepoUrl {
  param([string]$Repo)
  return "https://github.com/$Repo"
}

function Prompt-Star {
  param([string]$Repo)

  $repoUrl = Get-RepoUrl -Repo $Repo
  if ($env:XGIT_SKIP_STAR_PROMPT -eq "1") {
    Write-Host "Star prompt skipped (XGIT_SKIP_STAR_PROMPT=1)."
    return
  }

  $gh = Get-Command gh -ErrorAction SilentlyContinue
  if (-not $gh) {
    $script:ShowStarReminder = $true
    return
  }
  & gh auth status *> $null
  if ($LASTEXITCODE -ne 0) {
    $script:ShowStarReminder = $true
    return
  }

  $answer = "N"
  try {
    $answer = Read-Host "If xgit helped, would you like to star $repoUrl ? [y/N]"
  }
  catch {
    $answer = "N"
  }

  if ($answer -match '^(?i:y|yes)$') {
    & gh api -X PUT "user/starred/$Repo" --silent *> $null
    if ($LASTEXITCODE -eq 0) {
      Write-Host "Thanks! Star added via GitHub CLI."
      return
    }
    $script:ShowStarReminder = $true
  }
}

function Show-SetupGuide {
  param(
    [string]$Provider,
    [string]$ApiKeyEnv,
    [bool]$SkipInit,
    [string]$InitMode
  )

  Write-Host ""
  Write-Host "Next: quick setup guide"
  Write-Host "1) Verify install"
  Write-Host "   xgit version"
  Write-Host ""
  Write-Host "2) Provider setup"
  switch ($InitMode) {
    "wizard" {
      Write-Host "   Already initialized via guided setup."
    }
    "non-interactive" {
      Write-Host "   Initialized with defaults (provider: $Provider)."
    }
    default {
      Write-Host "   Run the guided setup:"
      Write-Host "   xgit init --wizard"
      Write-Host "   # or use defaults non-interactively:"
      if ($ApiKeyEnv) {
        Write-Host "   xgit init --provider $Provider --api-key-env $ApiKeyEnv --non-interactive"
      }
      else {
        Write-Host "   xgit init --provider $Provider --non-interactive"
      }
    }
  }

  if ($SkipInit) {
    if ($ApiKeyEnv) {
      Write-Host "   xgit init --provider $Provider --api-key-env $ApiKeyEnv --non-interactive"
    }
    else {
      Write-Host "   xgit init --provider $Provider --non-interactive"
    }
  }
  Write-Host "   # examples"
  Write-Host "   xgit init --wizard"
  Write-Host "   xgit config set provider codex-cli"
  Write-Host "   xgit config set provider openai"
  Write-Host "   xgit config set api-key-env openai OPENAI_API_KEY"
  Write-Host ""
  Write-Host "3) Validate environment"
  Write-Host "   xgit doctor"
  Write-Host ""
  Write-Host "4) Try core workflows"
  Write-Host "   xgit review --base main"
  Write-Host "   xgit merge"
  Write-Host "   xgit hist-debug --good <good-rev> --bad HEAD --test \"go test ./...\""
}

function Show-StarReminder {
  param([string]$Repo)

  if ($script:ShowStarReminder) {
    Write-Host ""
    Write-Host "⭐ Want to support xgit? Please star here: $(Get-RepoUrl -Repo $Repo)"
  }
}

function Should-RunGuidedSetup {
  param([string]$Mode)

  switch -Regex ($Mode.ToLowerInvariant()) {
    "^(1|true|yes|y|always)$" { return $true }
    "^(0|false|no|n|never)$" { return $false }
    "^(auto)?$" {
      try {
        $answer = Read-Host "Run guided setup now? [Y/n]"
      }
      catch {
        return $false
      }
      return -not ($answer -match '^(?i:n|no)$')
    }
    default {
      throw "Invalid XGIT_GUIDED_SETUP value: $Mode (expected auto, always, or never)"
    }
  }
}

function Invoke-NonInteractiveInit {
  param(
    [string]$Executable,
    [string]$Provider,
    [string]$ApiKeyEnv
  )

  $args = @("init", "--provider", $Provider, "--non-interactive")
  if ($ApiKeyEnv) {
    $args += @("--api-key-env", $ApiKeyEnv)
  }
  & $Executable @args
  $script:InitMode = "non-interactive"
  Write-Host "Initial setup completed."
}

function Invoke-GuidedInit {
  param(
    [string]$Executable,
    [string]$Provider,
    [string]$ApiKeyEnv
  )

  $args = @("init", "--wizard", "--provider", $Provider)
  if ($ApiKeyEnv) {
    $args += @("--api-key-env", $ApiKeyEnv)
  }
  & $Executable @args
  $script:InitMode = "wizard"
  Write-Host "Guided setup completed."
}

if ($ForceGuidedSetup.IsPresent) {
  $GuidedSetup = "always"
}
if ($NoGuidedSetup.IsPresent) {
  $GuidedSetup = "never"
}

if ($Version -eq "latest") {
  $latest = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
  $Version = $latest.tag_name
  if (-not $Version) {
    throw "Failed to resolve latest release for $Repo"
  }
}

$archRaw = $env:PROCESSOR_ARCHITECTURE
switch -Regex ($archRaw) {
  "AMD64|x86_64" { $arch = "amd64"; break }
  "ARM64" { $arch = "arm64"; break }
  default { throw "Unsupported architecture: $archRaw" }
}

$versionNoV = $Version.TrimStart("v")
$asset = "xgit_${versionNoV}_windows_${arch}.zip"
$url = "https://github.com/$Repo/releases/download/$Version/$asset"

$tempDir = Join-Path $env:TEMP ("xgit-install-" + [Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tempDir | Out-Null

try {
  $archive = Join-Path $tempDir $asset
  Write-Host "Downloading $url"
  Invoke-WebRequest -Uri $url -OutFile $archive

  Expand-Archive -Path $archive -DestinationPath $tempDir -Force
  $src = Join-Path $tempDir "xgit.exe"
  if (-not (Test-Path $src)) {
    throw "Downloaded archive did not contain xgit.exe"
  }

  New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
  $dest = Join-Path $BinDir "xgit.exe"
  Copy-Item $src $dest -Force
  Write-Host "Installed xgit to $dest"

  $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
  if (-not ($userPath -split ";" | Where-Object { $_ -eq $BinDir })) {
    $newPath = if ([string]::IsNullOrWhiteSpace($userPath)) { $BinDir } else { "$BinDir;$userPath" }
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "Added $BinDir to User PATH. Reopen terminal to apply."
  }

  if (-not $SkipInit) {
    if (Should-RunGuidedSetup -Mode $GuidedSetup) {
      Invoke-GuidedInit -Executable $dest -Provider $Provider -ApiKeyEnv $ApiKeyEnv
    }
    else {
      Invoke-NonInteractiveInit -Executable $dest -Provider $Provider -ApiKeyEnv $ApiKeyEnv
    }
  }

  Prompt-Star -Repo $Repo
  Show-SetupGuide -Provider $Provider -ApiKeyEnv $ApiKeyEnv -SkipInit ([bool]$SkipInit) -InitMode $script:InitMode
  Show-StarReminder -Repo $Repo
}
finally {
  Remove-Item -Recurse -Force $tempDir -ErrorAction SilentlyContinue
}
