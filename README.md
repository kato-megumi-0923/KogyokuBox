# 小玉工具箱（KogyokuBox）

《蓝色星原：旅谣》的 Windows 离线工具箱：管理奇波仓库、查全量图鉴、算属性克制与家园配置，并把烹饪收益、加工配方和物品库存放进同一个应用。

> 只读你自己选择的本地 `data.json`，不连接游戏进程，也不读写游戏内存。除了「检查更新」会访问 GitHub，其余功能都可以离线使用。

## 下载与运行

从 [GitHub Releases](https://github.com/kato-megumi-0923/KogyokuBox/releases/latest) 下载 `KogyokuBox.exe`，双击运行。

- Windows 10 / 11 x64
- 纯 Go 原生渲染（MyGo），不依赖 WebView2 或浏览器运行时
- 首次启动会创建 `%LOCALAPPDATA%\KogyokuBox`，不会改动旧版目录

## 先导入数据

**设置 → 数据与同步 → 选择文件…**，选择 `home.inventory` 导出的 `data.json`。

这一份文件同时包含奇波、背包、种子仓和田地数量，五个入口共用，不需要再导入第二个 JSON。应用启动时也会自动检测本机的 AzurLua 与 `home.inventory` 导出文件；检测不到时点「重新检测」。

没有数据文件也能使用图鉴、加工和收益估算；导入后，我的奇波、仓库和烹饪结果才会按你的实际存档计算。

## 五个入口

| 入口 | 能做什么 |
| --- | --- |
| **我的奇波** | 按小屋浏览个体，查看六维、技能、词条、天赋和进化路线；支持搜索、筛选、放生助手和星结补漏 |
| **图鉴** | 奇波一览、属性克制、家园配置；卡片 / 列表两种视图，按元素、阶段、定位、工种、骑乘、牧场产物筛选 |
| **烹饪** | 按田地、科技、行情和库存计算料理收益；查看配方、加工增值、缺料，生成推荐排产 |
| **加工** | 按设施浏览加工产物，区分「现在能搓」和「缺料」，查看材料、产物和加工提速 |
| **仓库** | 汇总背包物品、总件数、用途分类和星结卡；卡片 / 列表查看库存明细 |

> 「我的奇波 → 仓库」是奇波个体仓库；顶部的「仓库」是物品库存，两者不是同一个页面。

在「设置 → 我的奇波 → 卡片显示」可以切换「跳过空白位」。默认展示单间小屋的空白位，并按真实槽位排列；打开开关后卡片紧凑排列。从右上角齿轮打开设置。

## 数据与隐私

- 只读取你手动选择或自动检测到的本地数据文件；开启「实时同步」后每 2 秒检查一次文件是否变化
- 不需要登录，不上传存档，不读取游戏进程内存
- 更新检查只请求 GitHub Releases；更新包会在本地校验大小和 SHA-256 后再替换
- 旧 KiboBox / KiboSelector 的配置只读回退读取，不会删除或改写旧目录

## 从源码构建

需要 Windows、Go 1.27.3+、PowerShell 5.1+：

```powershell
./build.ps1
```

产物：

- `build/KogyokuBox.exe`
- `build/latest.json`（更新清单，版本、大小、SHA-256、更新说明）

版本号写在 `mygo.json`，发版时同步 `internal/app/app.go` 的内置版本。发布说明和滚动发布步骤见 [发版流程](RELEASING.md)。

> 必须走 `build.ps1`。直接 `go build` 得到的是控制台程序，双击会多一个黑窗，Explorer 里也没有程序图标。

## 目录与实现

```text
main.go                          启动入口
internal/app/app.go              原生窗口和启动流程
internal/app/ui_app.go           根视图、导航与窗口外壳
internal/app/ui_pets*.go          我的奇波、个体筛选、仓库选项、星结补漏
internal/app/ui_catalog*.go       图鉴、属性克制、家园配置、捕捉点位
internal/app/ui_home*.go          烹饪收益、作物、推荐排产
internal/app/ui_craft.go          加工
internal/app/ui_storage.go        仓库
internal/app/ui_settings.go       设置
internal/app/native_data.go       本地存档读取与解析
internal/app/datasource.go        AzurLua / home.inventory 自动检测
internal/app/update.go            检查更新与替换
assets/data/                     游戏数据、图片、地图及构建生成的 version.json
assets/icons/                    程序图标
tools/reference/                 旧版烹饪、放生计算和界面图标参考
```

界面由 Go 侧的 MyGo 组件树构建。程序内嵌 `assets/` 下的运行资源，旧版 JavaScript 参考放在 `tools/reference/`。生成烹饪计算参考并打印旧引擎的收益榜，可以使用下列命令。

```powershell
python tools/build-engine.py
node tools/check-engine.mjs
```

配置目录：

- `%LOCALAPPDATA%\KogyokuBox`：`settings.json`、`pets-cache.json`、`update\`
- 奇波配置回退：`KogyokuBox → KiboBox → KiboSelector`
- 家园设置回退：`KogyokuBox → AzurCalc → HomesteadCalc`
- 窗口尺寸读取 `KiboBox\window.json`，旧文件保持原样

## 数据与素材来源

- 奇波图鉴、插画与行情：[星原档案室](https://promilia.wiki/pet)
- 进化路线与弗利斯点位：[BWiki 蓝色星原](https://wiki.biligame.com/ap/)

> 图鉴、图标和地图数据已随程序本地打包；仅行情同步和外部详情链接会访问对应站点。

## 技术栈

- Windows 桌面框架：[MyGo](https://github.com/egoist/mygo)

> 游戏内素材与数据版权均归《蓝色星原：旅谣》权利方所有。
