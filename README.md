# 小玉工具箱（KogyokuBox）

《蓝色星原：旅谣》Windows 离线工具箱：将**我的奇波**、**全量图鉴**、**烹饪收益**、**加工配方**与**物品仓库**整合进同一个轻量桌面应用。

> 只读取你手动选择或自动检测到的本地 `data.json`，不连接游戏进程，也不读写游戏内存。除了「检查更新」、行情同步与外部详情链接外，其余功能均可完全离线使用。

---

## 下载与运行

前往 [GitHub Releases](https://github.com/kato-megumi-0923/KogyokuBox/releases/latest) 下载最新版 `KogyokuBox.exe`，双击即可运行。

- **运行环境**：Windows 10 / 11 x64
- **原生架构**：纯 Go 原生渲染（[MyGo](https://github.com/egoist/mygo)），不依赖 WebView2 或浏览器运行时
- **开屏预热**：启动时展示开屏动画并在后台并行预热各页面数据与缩略图，进入后切页即开即用
- **数据目录**：首次启动会在 `%LOCALAPPDATA%\KogyokuBox` 保存配置与缓存，不会改动旧版目录

---

## 快速上手：导入存档数据

打开右上角齿轮进入 **设置 → 数据与同步 → 选择文件…**，选择 `home.inventory` 导出的 `data.json`。

- **一份文件通用**：同时包含奇波、背包、种子仓与田地数量，五个入口共用，无需二次导入。
- **自动检测与实时同步**：启动时会自动检测本机的 AzurLua 与 `home.inventory` 导出文件（未检测到可点击「重新检测」）；开启「实时同步」后，每 2 秒自动检查文件变更并刷新。
- **离线可用**：未导入存档时仍可正常浏览图鉴、加工与收益估算；导入后，我的奇波、仓库及烹饪排产会按你的实际库存计算。

---

## 核心功能

| 入口 | 功能说明 |
| --- | --- |
| **我的奇波** | 包含 **小屋** 与 **星结补漏** 两个子页。按小屋浏览个体（支持带搜索框的小屋下拉、小屋总览网格弹窗及左右切换，兼容多小屋扩展），查看六维、技能、词条、天赋与进化路线；支持多维筛选、放生助手（规则配置 / 免检小屋 / 物种白名单）以及三档平滑折叠的星结补漏统计。 |
| **图鉴** | 包含 **奇波一览**、**属性克制** 与 **家园配置** 三个子页。支持卡片 / 列表双视图，按元素、阶段、定位、工种、骑乘、牧场产物筛选；详情页提供进化路线、两列资料、强度评级、适配队伍、外链跳转及捕捉点位（支持地区缩略图与大图弹窗）。 |
| **烹饪** | 结合田地数量、奇波科技、行情与背包库存计算料理收益；支持查看配方、加工增值与缺料清单（支持一键跳转至对应加工/材料），并生成推荐排产。 |
| **加工** | 按设施横向浏览加工产物，自动区分「现在能搓」与「缺料」，支持卡片 / 列表双视图及上下游配方跳转。 |
| **仓库** | 汇总背包物品、总件数、用途分类与星结卡（含红果等特殊物品识别与跳转），支持卡片 / 列表查看库存明细。 |

### 常用设置

点击右上角齿轮打开设置弹窗，支持跨分类搜索：

- **我的奇波 / 放生助手**：可切换「跳过空白位」（默认按真实槽位展示单间小屋空位，开启后紧凑排列），并配置详情卡展示项与放生保护规则。
- **外观**：支持跟随系统 / 浅色 / 深色主题，以及高清 / 像素风格奇波图标与三套狐狸程序图标。
- **插件**：安装、启用或卸载「奇波数据采集」插件。启用后由小玉启动本机采集桥并等待游戏内运行时连接；停用插件或退出小玉时采集桥会自动关闭，刷新回退到本地 JSON。
- **关于与更新**：支持手动与静默检查更新，更新下载过程中会直接显示实时进度条，下载并校验完成后下次启动自动替换升级。

---

## 数据与隐私

- 只读取用户手动选择或本机自动检测到的导出数据文件，绝不读写游戏进程内存。
- 不需要登录，不上传本地存档。
- 检查更新仅请求 GitHub Releases；更新包在本地校验文件大小与 SHA-256 后再执行替换。
- 奇波采集插件只在启用期间运行，采集桥仅监听 `127.0.0.1`，快照在本机进程间传输，不上传。
- 对旧版 `KiboBox` / `KiboSelector` 及 `AzurCalc` / `HomesteadCalc` 的配置仅作只读回退读取，不会删除或改写旧目录。

---

## 从源码构建

构建环境要求：**Windows**、**Go 1.27.3+**、**PowerShell 5.1+**。

```powershell
./build.ps1
```

构建产物位于 `build/` 目录：

- `build/KogyokuBox.exe`
- `build/latest.json`（更新清单：版本号、文件大小、SHA-256 与更新说明）

> [!NOTE]
> 请务必使用 `build.ps1` 打包。直接执行 `go build` 会生成带控制台黑窗的可执行文件，且不包含程序图标。版本号定义在 `mygo.json`，发版时需同步更新 `internal/app/app.go` 中的内置版本号，完整发版步骤见 [RELEASING.md](RELEASING.md)。

---

## 目录结构

```text
main.go                           程序入口
internal/app/app.go               原生窗口初始化、版本常量与生命周期
internal/app/ui_app.go            根视图、顶栏导航、开屏与全局弹窗调度
internal/app/ui_splash.go         启动开屏动画与后台并行预热
internal/app/ui_pets*.go          我的奇波（小屋、槽位、总览弹窗、筛选、放生、星结补漏）
internal/app/ui_pet_detail.go     奇波个体详情卡片
internal/app/ui_catalog*.go       图鉴（奇波一览、详情、捕捉点位、属性克制、家园配置）
internal/app/ui_home*.go          烹饪收益计算引擎、料理详情与推荐排产
internal/app/ui_craft.go          加工页面与设施浏览
internal/app/ui_storage.go        仓库页面与物品明细
internal/app/ui_settings*.go      设置弹窗与跨分类搜索
internal/app/native_data.go       本地 data.json 存档读取与解析
internal/app/datasource.go        AzurLua / home.inventory 路径自动检测
internal/app/ocr*.go              行情识别与辅助工具
internal/app/update.go            GitHub Releases 检查更新与静默替换
internal/app/window_settings.go   窗口尺寸记忆与恢复
assets/data/                      内置游戏数据、图标、地图与版本清单
tools/                            辅助脚本与旧版参考（build-engine.py、check-engine.mjs 等）
```

程序内嵌 `assets/` 下的运行资源；`tools/reference/` 保存了旧版计算引擎与界面参考。如需重新生成烹饪计算参考并核对收益榜，可运行：

```powershell
python tools/build-engine.py
node tools/check-engine.mjs
```

本地配置与回退路径：

- `%LOCALAPPDATA%\KogyokuBox`：`settings.json`、`pets-cache.json`、`update\`
- 奇波配置回退：`KogyokuBox → KiboBox → KiboSelector`
- 家园设置回退：`KogyokuBox → AzurCalc → HomesteadCalc`
- 窗口尺寸：`KogyokuBox` 与旧版 `KiboBox\window.json` 兼容读取

---

## 数据来源与技术栈

- **奇波图鉴、插画与行情**：[星原档案室](https://promilia.wiki/pet)
- **进化路线与弗利斯点位**：[BWiki 蓝色星原](https://wiki.biligame.com/ap/)
- **桌面 UI 框架**：[MyGo](https://github.com/egoist/mygo)

> 游戏内素材与数据版权均归《蓝色星原：旅谣》权利方所有。
