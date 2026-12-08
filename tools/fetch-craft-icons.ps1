# 抓取 crafting.json 里每条产物的缩略图，落到 assets/data/craft/<outputId>.webp
# 并把每条 item.image 改写为本地相对路径，便于离线使用。
param(
  [string]$DataPath = "assets/data/crafting.json",
  [string]$OutDir   = "assets/data/craft"
)
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

if (-not (Test-Path $OutDir)) { New-Item -ItemType Directory -Path $OutDir | Out-Null }

$data = Get-Content $DataPath -Raw -Encoding UTF8 | ConvertFrom-Json
$ok = 0
$skip = 0
$fail = @()

foreach ($item in $data.items) {
  $target = Join-Path $OutDir ("{0}.webp" -f $item.outputId)
  if ((Test-Path $target) -and ((Get-Item $target).Length -gt 0)) {
    $skip++
  } else {
    $url = "https://promilia.wiki" + $item.image
    try {
      Invoke-WebRequest -Uri $url -OutFile $target -TimeoutSec 30 -UserAgent "Mozilla/5.0 HomesteadCalc/2.0" | Out-Null
      $ok++
    } catch {
      $fail += $item.outputId
      continue
    }
  }
  $item.image = "/data/craft/{0}.webp" -f $item.outputId
}

$data | ConvertTo-Json -Depth 8 | Set-Content $DataPath -Encoding UTF8
"新下载：$ok 条；已存在：$skip 条；失败：$($fail.Count) 条"
if ($fail.Count) { "失败 ID：" + ($fail -join ",") }
