[CmdletBinding(SupportsShouldProcess)]
param()

$ErrorActionPreference = 'Stop'
$rollingTag = 'rolling'
$rollingRef = "refs/tags/$rollingTag"

function Invoke-ReleaseCommand {
    param([string]$Command, [string[]]$CommandArguments)
    & $Command @CommandArguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Command $($CommandArguments -join ' ') 失败（退出码 $LASTEXITCODE）。"
    }
}

Push-Location -LiteralPath $PSScriptRoot
try {
    $releases = Invoke-ReleaseCommand gh @('release', 'list', '--limit', '100', '--json', 'tagName,isDraft,isPrerelease') |
        ConvertFrom-Json
    $published = @($releases | Where-Object { !$_.isDraft -and !$_.isPrerelease })
    if ($published.Count -gt 1) {
        throw '仓库有多条正式 Release，请先确认要保留的发布页。'
    }
    if ($releases | Where-Object { $_.tagName -eq $rollingTag -and ($_.isDraft -or $_.isPrerelease) }) {
        throw 'rolling 已被草稿或预发布占用。'
    }
    $currentTag = $published[0].tagName
    if ($currentTag) {
        $current = Invoke-ReleaseCommand gh @('release', 'view', $currentTag, '--json', 'isImmutable,name') | ConvertFrom-Json
        if ($current.isImmutable) { throw '当前正式 Release 不可修改。' }
    }
    $version = (Get-Content -LiteralPath 'mygo.json' -Raw -Encoding UTF8 | ConvertFrom-Json).version
    if ($version -notmatch '^\d+\.\d+\.\d+$') { throw 'mygo.json 需要有效的发布版本号。' }
    if ($currentTag -and $current.name -match '^小玉工具箱 (\d+\.\d+\.\d+)(?: · \d{8})?$' -and
        [version]$version -lt [version]$Matches[1]) {
        throw "本地版本 $version 低于当前已发布版本。"
    }
    $releaseTarget = if ($currentTag) { "$currentTag → $rollingTag" } else { $rollingTag }
    if (!$PSCmdlet.ShouldProcess($releaseTarget, "发布小玉工具箱 $version")) { return }

    if (Invoke-ReleaseCommand git @('status', '--porcelain')) {
        throw '请先提交发版改动，确保 Release 的源码与构建一致。'
    }
    & ./build.ps1 -Release
    if ($LASTEXITCODE -ne 0) { throw '发布构建失败。' }
    $manifest = Get-Content -LiteralPath 'build/latest.json' -Raw -Encoding UTF8 | ConvertFrom-Json
    $title = "小玉工具箱 $($manifest.version) · $($manifest.build)"
    $exePath = 'build/KogyokuBox.exe'
    $manifestPath = 'build/latest.json'
    $notesPath = 'build/release-notes.md'

    # 保持 release 源码归档指向这次构建的提交，并用 lease 防止覆盖并发发布移动的标签。
    $remoteTag = Invoke-ReleaseCommand git @('ls-remote', '--refs', 'origin', $rollingRef)
    $expected = ($remoteTag -split '\s+', 2)[0]
    Invoke-ReleaseCommand git @('push', "--force-with-lease=${rollingRef}:$expected", 'origin', "HEAD:$rollingRef")

    if ($currentTag) {
        # 清单最后上传。客户端读取到新版本时，可执行文件已经上传完成。
        Invoke-ReleaseCommand gh @('release', 'upload', $currentTag, $exePath, '--clobber')
        Invoke-ReleaseCommand gh @('release', 'upload', $currentTag, $manifestPath, '--clobber')
        Invoke-ReleaseCommand gh @('release', 'edit', $currentTag, '--tag', $rollingTag, '--verify-tag',
            '--title', $title, '--notes-file', $notesPath, '--latest')
    } else {
        Invoke-ReleaseCommand gh @('release', 'create', $rollingTag, $exePath, $manifestPath,
            '--verify-tag', '--title', $title, '--notes-file', $notesPath, '--latest')
    }
    Invoke-ReleaseCommand gh @('release', 'view', $rollingTag, '--json', 'url', '--jq', '.url')
}
finally {
    Pop-Location
}
