# KogyokuBox (小玉工具箱)

**English** | [简体中文](README.zh-CN.md)

A lightweight Windows desktop companion for *Azur Promilia* (*蓝色星原：旅谣*) that brings **My Kibos**, **My Characters**, **Full Codex**, **Cooking Profit**, **Crafting Recipes**, and **Inventory** together in one native app.

- **Download**: [GitHub Releases](https://github.com/kato-megumi-0923/KogyokuBox/releases/latest)
- **Companion Plugin**: [KogyokuBox-Plugin](https://github.com/kato-megumi-0923/KogyokuBox-Plugin)
- **Platform**: Windows 10 / 11 (64-bit)

---

## Download & Launch

1. Download the latest `KogyokuBox.exe` from [GitHub Releases](https://github.com/kato-megumi-0923/KogyokuBox/releases/latest).
2. Double-click to run — no WebView2 or external browser runtime required.
3. On first launch, your settings and local cache are stored under `%LOCALAPPDATA%\KogyokuBox` without modifying any original game save files.

---

## Key Features

| Page | What You Can Do |
| --- | --- |
| **My Kibos (我的奇波)** | Browse Kibos by cabin with **Cabin Overview & Switching**; inspect 6-stat IVs, skills, traits, talents, and evolution paths; search by **Species / Name / ID / Trait** with multi-filter support; includes **Release Helper** (protection rules, exempt cabins, species whitelist) and **Star-Link Missing Tracker**. |
| **My Characters (我的角色)** | Browse All / Owned / Unowned characters (auto-synced when the plugin is enabled), with full character splash backgrounds, 4-piece gear recommendations, gold-tier drop rates, and drop pool details. |
| **Codex (图鉴)** | Includes **Kibo List**, **Elemental Counters**, and **Homestead Setup**. Supports card/list views and multi-criteria filters; open any entry for evolution lines, tier ratings, team comps, external links, and full-size capture location maps. |
| **Cooking (烹饪)** | Calculates dish profits using your field count, Kibo tech, market trends, and current inventory; lists recipes, crafting value-add, missing materials (with one-click jump to craft/source), and recommended production plans. |
| **Crafting (加工)** | Browse craftable items by facility, automatically split into "Craftable Now" and "Missing Materials", with quick jumps between upstream and downstream recipes. |
| **Inventory (仓库)** | Summarizes bag items, total counts, usage categories, and Star-Link cards in both card and list views. |

---

## Two Ways to Sync Game Data

### Option 1: In-Game Plugin Live Sync (Recommended)

With the companion plugin enabled, KogyokuBox syncs your **Kibos, owned characters, inventory, equipment, and fruit trees** in real time once you enter the game world, along with optional utility mods such as the long-range radar:

1. Click the **Gear icon (Settings) → Plugins (Experimental)** in the top-right corner.
2. Click to download and install the plugin (or use **Local Import** with a `.zip` package if GitHub is slow).
3. Select your game installation folder, turn on the plugin master switch, and toggle the mods you want.
4. Launch the game and enter the open world; KogyokuBox connects automatically. Click Refresh in the top bar or wait for auto-sync.

> [!TIP]
> Both **CN** and **JP** clients are supported. KogyokuBox automatically detects the client directory and installs the matching loader file without manual DLL renaming, and maps JP skill/item descriptions into Chinese.

### Option 2: Offline `data.json` Import

If you prefer offline usage without the plugin:

1. Open **Settings → Data & Sync**.
2. Click **Re-detect** to locate `data.json` exported by `home.inventory`, or click **Choose File…** manually.
3. Enable **Live Sync** to auto-refresh whenever the file updates.

> Even without any imported data, **Codex**, **Cooking**, and **Crafting** calculators remain fully usable offline.

---

## Customization & Settings

Click the top-right gear icon to open Settings (supports instant cross-category search):

- **Appearance**: Switch between **System / Light / Dark** themes, **HD / Pixel** Kibo icons, and three fox app icons.
- **My Kibos / Release Helper**: Toggle empty slot display, customize detail card fields, and configure release protection rules.
- **Always on Top**: Click the pin icon in the top bar to keep KogyokuBox above your game window.
- **Mirrors & Updates**: Built-in GitHub mirror acceleration (configurable in **Settings → About & Updates**) with local SHA-256 verification and automatic replacement on next launch.

---

## FAQ

<details>
<summary>1. What if GitHub downloads or updates are slow or fail?</summary>

- Go to **Settings → About & Updates** and enable or switch the built-in GitHub mirror.
- For the plugin, you can also download the `.zip` archive separately and use **Local Import** under **Settings → Plugins (Experimental)**.

</details>

<details>
<summary>2. "My Characters" still shows Unowned, or plugin connection fails?</summary>

- Character ownership is synced in real time via the in-game plugin (all characters default to Unowned when the plugin is off).
- Please check: **1)** The plugin master switch and `kogyoku.petbridge` are enabled; **2)** The game folder in plugin settings matches the client you are running; **3)** Your character has entered the open world (data cannot be collected on the login screen or during loading transitions).

</details>

<details>
<summary>3. How do I cleanly uninstall the plugin?</summary>

- Disable or uninstall it directly from **Settings → Plugins (Experimental)**. KogyokuBox automatically restores your game directory and removes any injected loader files.

</details>

<details>
<summary>4. Is it safe? Does it upload my save or account data?</summary>

- Yes, it is completely local. No login is required and no save or character data is ever uploaded; all settings, caches, and snapshots stay on your PC under `%LOCALAPPDATA%\KogyokuBox`.

</details>

---

## Data Sources & Credits

- **Codex, Illustrations & Market Data**: [Promilia Wiki](https://promilia.wiki/pet)
- **Evolution Paths & Map Locations**: [BWiki Azur Promilia](https://wiki.biligame.com/ap/)
- **Desktop UI Framework**: [MyGo](https://github.com/egoist/mygo)

> All in-game assets and data belong to the respective rights holders of *Azur Promilia*.
