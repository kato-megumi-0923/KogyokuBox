# 发版流程（KogyokuBox）

> 这份清单给任何人用：自己发、让 AI 发，都照这个顺序走。
> 版本号只在发版时递增，平时改代码不要动。

## 一、改版本号（三处必须一致）

| 位置 | 改什么 |
|---|---|
| `mygo.json` | `"version": "0.4.0"` |
| `internal/app/app.go` | `loadBuildInfo` 里的 `fallback := buildInfo{Version: "0.4.0", Display: "0.4.0"}` |
| GitHub tag | 发版时打成 `v0.4.0-<YYYYMMDD>` |

> tag 千万别沿用旧版本号。客户端的版本比较是「远端低于本地就不更新」，tag 留在旧版本会让所有人显示「已是最新」，实际永远收不到更新。
> 0.4.0 是 KogyokuBox 首个正式版，版本号必须高于旧 KiboBox 的 0.3.4，否则旧客户端不会把它当成更新。

## 二、先写更新日志，再编译

在 `README.md` 的「更新日志」段最上面加一条：

```markdown
### 0.4.0 · 20261206

- 这次改了什么（用用户能看懂的说法，不写函数名）
```

**顺序不能反**：`build.ps1` 会从 README 这一段抽取文字，写进 `build/latest.json` 的 `notes` 字段，更新弹窗显示的就是它。先编译后写日志 → 用户看到的是空的更新说明。

## 三、构建

```powershell
./build.ps1
```

产出两个文件，都要用：

- `build/KogyokuBox.exe` —— 程序本体
- `build/latest.json` —— 更新清单（版本、大小、SHA-256、更新说明），编译时自动生成

`build/version.json` 里的版本号和 UTC 构建时间也是这时写进去的，不用手改。

## 四、提交与打 tag

```bash
git add -A
git commit -m "Release 0.4.0"
git tag v0.4.0-20261206
git push origin HEAD --tags
```

## 五、创建 Release（两个附件）

```bash
gh release create v0.4.0-20261206 build/KogyokuBox.exe build/latest.json \
  --title "小玉工具箱 0.4.0 · 20261206" \
  --notes-file build/release-notes.md
```

- **`latest.json` 必须一起传**：客户端优先读 `releases/latest/download/latest.json`，走 CDN 不占用 `api.github.com` 每小时 60 次的配额；缺了它会退回 API，很容易撞限额。
- Release 正文就是更新弹窗里显示的说明，别写 Markdown 加粗（弹窗是纯文本渲染，`**` 会原样显示），用短横线列表就行。
- 附件名保持 `KogyokuBox.exe` 和 `latest.json`，客户端按这两个名字拼下载地址。

## 六、只保留一条正式 Release

新版本发布后，只保留最新一条正式 Release。旧 KiboBox 0.3.4 目前作为 Pre-release 历史保留，不参与 Latest；若要彻底清理：

```bash
gh release delete <旧 tag> --cleanup-tag --yes
git tag -d <旧 tag>                          # 清本地
git push origin :refs/tags/<旧 tag>           # 远端还有残留才需要
```

## 七、验证

1. **等 1~2 分钟**。`releases/latest/download/` 走 CDN，刚传完可能还拿到上一次缓存。
2. 确认清单是新包：

   ```bash
   curl -sL https://github.com/kato-megumi-0923/KogyokuBox/releases/latest/download/latest.json
   ```

   看 `version`、`size`、`sha256` 是不是这次构建的。

3. 端到端验一次更新：把**旧版本**的 exe 复制到别的目录运行（不要动 `build/KogyokuBox.exe`），等它检测到新版本、下载、点「立即重启更新」，确认标题变成新版本号、再检查显示「已是最新」。
   - 替换过程会在同目录短暂出现 `.exe.old`，新进程启动 30 秒后自动删除。
   - 失败时看 `%LOCALAPPDATA%\KogyokuBox\update\update.log`。

## 八、提醒群友

0.3.3 及更早的 KiboBox 版本没有更新器，收不到自动更新，必须手动下载安装一次；从 KogyokuBox 0.4.0 起可静默升级。
