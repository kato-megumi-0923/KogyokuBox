# 小玉工具箱发版流程

正式版本发布到同一个 GitHub Release，固定标签是 `rolling`。下载入口和更新器继续使用 [GitHub 的 Latest 地址](https://github.com/kato-megumi-0923/KogyokuBox/releases/latest)。

## 准备版本

1. 同步递增 `mygo.json` 和 `internal/app/app.go` 中的版本号。
2. 在 [CHANGELOG.md](CHANGELOG.md) 顶部新增一节，标题格式为 `## 0.4.22 · 20261208`。用短横线写用户可见的变化，保留旧版本条目。
3. 提交改动并推送发版分支。发布脚本会用当前提交构建。

## 发布

安装 GitHub CLI 并用有仓库写入权限的账号执行 `gh auth login`。可以先预览：

```powershell
./publish.ps1 -WhatIf
./publish.ps1
```

脚本将构建 `KogyokuBox.exe`，更新 Release 的程序附件和 `latest.json`，并用完整的 `CHANGELOG.md` 更新 Release 正文。客户端在更新弹窗里显示本次版本的说明。脚本会把 `rolling` 标签指向本次构建的提交，便于从发布页下载对应源码。

第一次运行时，脚本会把现有正式 Release 迁到 `rolling`，沿用同一条发布记录。旧 KiboBox 预发布保留为历史。以后发版直接更新 `rolling`，无需新建版本标签或删除旧 Release。

只需本地构建时，执行 `./build.ps1`。构建产物是 `build/KogyokuBox.exe`、`build/latest.json` 和 `build/release-notes.md`。后两项分别保存本次版本说明和完整更新日志。

## 验证

1. 打开 [Latest 发布页](https://github.com/kato-megumi-0923/KogyokuBox/releases/latest)，确认当前标题、两个附件和历次更新日志。
2. 对比 [线上更新清单](https://github.com/kato-megumi-0923/KogyokuBox/releases/latest/download/latest.json) 和本地构建的版本号、文件大小与 SHA-256。刚发布时如果仍读到旧清单，等待 CDN 缓存刷新后复查。
3. 从另一目录运行旧版，检查更新。应用并重启后确认标题显示新版本。更新失败可查 `%LOCALAPPDATA%\KogyokuBox\update\update.log`。

替换附件时如果上传中断，可从同一提交重跑发布。旧 KiboBox 0.3.3 及更早版本需手动下载安装一次。
