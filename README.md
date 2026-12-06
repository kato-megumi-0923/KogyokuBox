# 小玉工具箱（KogyokuBox）

《蓝色星原：旅谣》的 Windows 离线工具箱：管理奇波仓库、查全量图鉴、算属性克制与家园配置，并把烹饪收益、加工配方和物品库存放进同一个应用。

> 只读你自己选择的本地 `data.json`，不连接游戏进程，也不读写游戏内存。除了「检查更新」会访问 GitHub，其余功能都可以离线使用。

## 下载与运行

从 [GitHub Releases](https://github.com/kato-megumi-0923/KogyokuBox/releases/latest) 下载 `KogyokuBox.exe`，双击运行。

- Windows 10 / 11 x64
- 需要 WebView2 Runtime；系统一般已经自带，缺失时 Windows 会提示安装
- 首次启动会创建 `%LOCALAPPDATA%\KogyokuBox`，不会改动旧版目录

## 先导入数据

**设置 → 数据导入 → 选择文件…**，选择 `home.inventory` 导出的 `data.json`。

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

版本号写在 `mygo.json`；`main.go` 的 `loadBuildInfo` 里有一份同版本 fallback，发版时两处一起改。更新日志必须先写进本文件的「更新日志」，再执行构建——`latest.json` 会从这里抽取说明。

> 必须走 `build.ps1`。直接 `go build` 得到的是控制台程序，双击会多一个黑窗，Explorer 里也没有程序图标。

## 目录与实现

```text
main.go                 Go 宿主、窗口、数据源与更新器
web/                    前端页面与样式
web/pages.js            五个一级页面的 render 函数与空容器模板
web/home/               烹饪收益计算与界面
web/production.js       加工、仓库数据与渲染
tools/build-engine.py   从旧计算器重新生成 home/engine.js
tools/check-engine.mjs  用同一份 settings.json 对拍计算结果
```

家园收益的计算逻辑保持在 `web/home/engine.js`，纯计算、不依赖 DOM；界面在 `web/home/view.js`，样式在 `web/home/home.css`。

```powershell
python tools/build-engine.py
node tools/check-engine.mjs
```

配置目录：

- `%LOCALAPPDATA%\KogyokuBox`：`settings.json`、`pets-cache.json`、`update\`
- 奇波配置回退：`KogyokuBox → KiboBox → KiboSelector`
- 家园设置回退：`KogyokuBox → AzurCalc → HomesteadCalc`
- 窗口尺寸读取 `KiboBox\window.json`，旧文件保持原样

## 更新日志

### 0.4.1 · 20261206

- 界面开始迁移到原生渲染，「我的奇波」列表、详情与筛选弹窗已按旧版重新实现
- 筛选弹窗里的下拉全部改成整行高亮的单选 / 多选列表，评级按 SSS 到 F 顺序展示
- 修复弹窗内下拉列表无法滚动、下拉面板出现双层卡片的问题

### 0.4.0 · 20261206

- KogyokuBox 的首个正式版，版本号接在旧 KiboBox 0.3.4 之后
- 合并 KiboBox 与家园收益计算器，统一为「我的奇波 / 图鉴 / 烹饪 / 加工 / 仓库」五个入口
- 一级页和子页切换改成按点击方向水平平移，长列表切页明显更顺
- 图鉴范围按钮位置固定，已开 / 未开切换不再带着整组按钮前移或抖动
- 修复加工、仓库首次进入和切换数据文件后的加载、失败重试与启动页竞态
- 家园收益、作物、推荐、库存继续沿用本地计算，料理与物品图标全部本地化
- 检查更新支持静默下载，确认后自动替换并重启

### 0.1.0 · 20261205

- 加工、仓库、烹饪的物品图标全部切换为游戏本地导出素材，移除线上图标依赖
- 合并 KiboBox 与家园收益计算器，包名与产物改为 KogyokuBox
- 家园页按设计稿重写：分段导航、共用参数条、指标卡、七列收益表、料理抽屉、奇波与科技弹窗、推荐排产、库存编辑
- 新增派工子页，按真实个体工种评分比较，并标出家园在岗
- 新增矿场与星结卡的静态结构页

## 数据与素材来源

- 奇波图鉴、插画与行情：[星原档案室](https://promilia.wiki/pet)
- 进化路线与弗利斯点位：[BWiki 蓝色星原](https://wiki.biligame.com/ap/)

> 图鉴、图标和地图数据已随程序本地打包；仅行情同步和外部详情链接会访问对应站点。

## 技术栈

- Windows 桌面框架：[MyGo](https://github.com/egoist/mygo)

> 游戏内素材与数据版权均归《蓝色星原：旅谣》权利方所有。
