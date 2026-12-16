/* EngineX OS website content — trilingual (s: zh-CN, t: zh-TW, e: en).
 * Keep copy short, picture-first, and plain for DJs. */
(function () {
  const L = (s, t, e) => ({ s, t, e });
  const V = "5.4.0.3";
  const TAG = "v5.4.0.3";
  const BASE = "https://github.com/Cd1s/EngineX-OS/releases/latest/download/";

  const MODELS = [
    ["SC5000", "Denon DJ SC5000 Prime", "JP07", "gen1", `SC5000-${V}-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img`],
    ["SC5000M", "Denon DJ SC5000M Prime", "JP08", "gen1", `SC5000M-${V}-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img`],
    ["SC6000", "Denon DJ SC6000 Prime", "JP13", "gen1", `SC6000-${V}-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img`],
    ["SC6000M", "Denon DJ SC6000M Prime", "JP14", "gen1", `SC6000M-${V}-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img`],
    ["PRIME 4", "Denon DJ PRIME 4", "JC11", "gen1", `PRIME4-${V}-EngineX-OS-Denon-PRIME-4-JC11-Update.img`],
    ["PRIME 2", "Denon DJ PRIME 2", "JC16", "gen1", `PRIME2-${V}-EngineX-OS-Denon-PRIME-2-JC16-Update.img`],
    ["PRIME GO", "Denon DJ PRIME GO", "JP11", "gen1", `PRIMEGO-${V}-EngineX-OS-Denon-PRIME-GO-JP11-Update.img`],
    ["Mixstream Pro", "Numark Mixstream Pro", "NH08", "gen1", `MIXSTREAMPRO-${V}-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img`],
    ["SC LIVE 4", "Denon DJ SC LIVE 4", "JP21", "gen2", `SCLIVE4-${V}-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`],
    ["SC LIVE 2", "Denon DJ SC LIVE 2", "JP20", "gen2", `SCLIVE2-${V}-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img`],
    ["PRIME 4+", "Denon DJ PRIME 4+", "JC11S", "gen2", `PRIME4PLUS-${V}-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img`],
    ["PRIME GO+", "Denon DJ PRIME GO+", "JP11S", "gen2", `PRIMEGOPLUS-${V}-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img`],
    ["Mixstream Pro+", "Numark Mixstream Pro+", "NH08S", "gen2", `MIXSTREAMPROPLUS-${V}-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img`],
    ["Mixstream Pro Go", "Numark Mixstream Pro Go", "NH10", "gen2", `MIXSTREAMPROGO-${V}-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img`],
    ["PRIME 4 G2", "Denon DJ PRIME 4 G2", "JP24", "gen2_64", `PRIME4G2-${V}-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img`],
    ["SYSTEM ONE", "Rane SYSTEM ONE", "RMZ2", "gen2_64", `SYSTEMONE-${V}-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img`],
  ].map(([short, name, board, gen, file]) => ({ short, name, board, gen, file, url: BASE + file }));

  const INSTALLER_BASE = V === "5.4.0.3"
    ? "https://github.com/Cd1s/EngineX-OS/releases/download/installer-5.4.0.3-20261215/"
    : BASE;
  const INSTALLERS = [
    ["Windows 10/11 x64", `EngineX-Installer-${V}-windows-amd64.zip`],
    ["macOS Apple Silicon", `EngineX-Installer-${V}-macos-arm64.zip`],
    ["macOS Intel", `EngineX-Installer-${V}-macos-amd64.zip`],
    ["Linux x86_64", `EngineX-Installer-${V}-linux-amd64.tar.gz`],
  ].map(([name, file]) => ({ name, file, url: INSTALLER_BASE + file }));

  const HOME = {
    lead: L(
      "基于 Engine OS 5.4.0 的定制系统，支持 16 款 Denon DJ、Numark 与 Rane 独立设备。",
      "基於 Engine OS 5.4.0 的客製系統，支援 16 款 Denon DJ、Numark 與 Rane 獨立設備。",
      "Custom system on Engine OS 5.4.0 for 16 Denon DJ, Numark & Rane standalone units."
    ),
    cta: {
      dl: L(`下载 ${V}`, `下載 ${V}`, `Download ${V}`),
      docs: L("使用指南", "使用指南", "User Guide"),
    },
    shot: {
      name: "12-4deck-shadow.png",
      alt: L("EngineX OS 四轨同屏波形主界面", "EngineX OS 四軌同螢幕波形主畫面", "EngineX OS 4-deck waveforms on a standalone DJ deck"),
    },
    features: [
      {
        href: "#stems",
        shot: "01-deck-stems-official-pads.png",
        t: L("实时 4 轨 Stems 分轨", "即時 4 軌 Stems 分軌", "Real-time 4-part Stems"),
        d: L(
          "曲目左滑即可拆出人声、旋律、贝斯与鼓组，打碟时直接用打击垫或 EQ 控制。",
          "曲目左滑即可拆出人聲、旋律、貝斯與鼓組，演出時直接用打擊墊或 EQ 控制。",
          "Swipe left on any track to split Vocals, Melody, Bass, and Drums for pad or EQ control."
        ),
      },
      {
        href: "#streaming",
        shot: "03-sources-5-streaming-platforms.png",
        t: L("7 大流媒体与扫码登录", "7 大串流與掃碼登入", "7 streaming services & QR login"),
        d: L(
          "手机扫码即可登录 TIDAL、网易云、Spotify、Deezer、SoundCloud、Beatport 与 Apple Music。",
          "手機掃碼即可登入 TIDAL、網易雲、Spotify、Deezer、SoundCloud、Beatport 與 Apple Music。",
          "Scan with your phone to browse TIDAL, NetEase, Spotify, Deezer, SoundCloud, Beatport, and Apple Music."
        ),
      },
      {
        href: "#rekordbox",
        shot: "29-rekordbox-folder-stems.png",
        t: L("Rekordbox U 盘与联机", "Rekordbox 隨身碟與連線", "Rekordbox USB & Pro DJ Link"),
        d: L(
          "插上 rekordbox U 盘秒开歌单与热标，也能用网线直接联机 CDJ-3000 与 XDJ-AZ。",
          "插上 rekordbox 隨身碟秒開歌單與熱標，也能以網路線直接連線 CDJ-3000 與 XDJ-AZ。",
          "Plug in rekordbox USB sticks for instant playback, or link over Ethernet with CDJ-3000 and XDJ-AZ."
        ),
      },
      {
        href: "#readonly",
        icon: "usb-lock",
        t: L("只读 U 盘保护", "唯讀隨身碟保護", "Read-only USB protection"),
        d: L(
          "播放借来或备份用的 U 盘时不写入任何数据，保持原有曲库与 Cue 完好无损。",
          "播放借來或備份用的隨身碟時不寫入任何資料，保持原有曲庫與 Cue 完好無損。",
          "Play borrowed or backup USB drives safely without writing cues, analysis, or library changes."
        ),
      },
      {
        href: "#views",
        shot: "22-paired-player.png",
        t: L("联机双轨与四轨视图", "連線雙軌與四軌檢視", "Linked 4-deck & paired views"),
        d: L(
          "同屏查看联机碟机的实时波形，并可保存 5 组常用界面布局与缩放比例。",
          "同螢幕檢視連線播放機的即時波形，並可儲存 5 組常用版面配置與縮放比例。",
          "See your partner deck's live waveforms on screen, with 5 saved layout views and UI scale."
        ),
      },
      {
        href: "#fx",
        shot: "33-profile-playback-color-fx.png",
        t: L("先锋风格 Color FX 与音质保护", "先鋒風格 Color FX 與音質保護", "Color FX & audio protection"),
        d: L(
          "17 种 Color FX 风格可选，搭配主输出防破音软限幅与拔盘保护。",
          "17 種 Color FX 風格可選，搭配主輸出防破音軟限幅與拔碟保護。",
          "Pick from 17 Pioneer-style Color FX, unlock Beat FX, and keep your master output clean."
        ),
      },
      {
        href: "#controls",
        shot: "08-control-center.png",
        t: L("控制中心与四语切换", "控制中心與四語切換", "Control Center & 4 languages"),
        d: L(
          "下拉快捷切换波形样式与智能同步，支持简中、繁中、英语与西班牙语实时切换。",
          "下拉快捷切換波形樣式與智慧同步，支援繁中、簡中、英語與西班牙語即時切換。",
          "Switch waveform styles and Smart Sync in one tap, with live 4-language menu switching."
        ),
      },
      {
        href: "#webui",
        shot: "14-webui-console.png",
        t: L("网页控制台与 Wi-Fi 传歌", "網頁主控台與 Wi-Fi 傳歌", "Web Console & Wi-Fi drop"),
        d: L(
          "在手机或电脑浏览器里无线传歌、管理 Stems，或直接开启直播推流。",
          "在手機或電腦瀏覽器裡無線傳歌、管理 Stems，或直接開啟直播推流。",
          "Use your phone or laptop browser to drop tracks over Wi-Fi, manage Stems, or stream live."
        ),
      },
      {
        href: "#update",
        shot: "06-preferences-enginex-github-update.png",
        t: L("屏幕一键更新与扩展 Mod", "螢幕一鍵更新與擴充 Mod", "On-deck updates & Mod Hub"),
        d: L(
          "碟机连网即可一键升级到最新版本，还能按需安装 DMX 控灯等社区 Mod。",
          "播放機連網即可一鍵升級至最新版本，還能依需求安裝 DMX 控燈等社群 Mod。",
          "Update EngineX straight from the deck over Wi-Fi, and add optional Mods like DMX lighting."
        ),
      },
    ],
  };

  const SECTIONS = [
    /* ───────────── 1. Install ───────────── */
    {
      id: "install",
      title: L("安装 EngineX OS", "安裝 EngineX OS", "Install EngineX OS"),
      nav: L("安装", "安裝", "Install"),
      blocks: [
        { k: "p", x: L(
          "一代机型直接用 U 盘刷入；原厂二代机型只需连接电脑用安装器解锁一次，之后同样用 U 盘或屏幕在线更新。先到 <a href=\"#downloads\">下载页</a> 找到你的机型。",
          "一代機型直接用隨身碟刷入；原廠二代機型只需連接電腦用安裝器解鎖一次，之後同樣用隨身碟或螢幕線上更新。先到 <a href=\"#downloads\">下載頁</a> 找到你的機型。",
          "First-gen decks install straight from a USB stick. Stock second-gen decks unlock once with a computer, then update from USB or Wi-Fi. Grab your file on the <a href=\"#downloads\">Downloads</a> page first."
        ) },
        { k: "h", id: "usb", x: L("一代机（U 盘直刷，免电脑）", "一代機（隨身碟直刷，免電腦）", "First-gen decks (USB stick)") },
        { k: "steps", items: [
          {
            t: L("下载对应机型的 `*-Update.img`，不要改名，直接复制到 FAT32 或 exFAT U 盘根目录。", "下載對應機型的 `*-Update.img`，不要改名，直接複製到 FAT32 或 exFAT 隨身碟根目錄。", "Download your model's `*-Update.img` and copy it unrenamed to the root of a FAT32 or exFAT USB drive."),
          },
          {
            t: L("把 U 盘插到碟机上，打开 **设置 → 关于 / 更新 → 固件更新模式**。", "將隨身碟插上播放機，開啟 **設定 → 關於 / 更新 → 韌體更新模式**。", "Plug the USB drive into your deck and open **Settings → About / Update → Firmware Update Mode**."),
            shot: "06c-about-version.png",
            cap: L("设置 → 关于 / 更新：查看版本号与进入固件更新模式", "設定 → 關於 / 更新：查看版本號與進入韌體更新模式", "Settings → About / Update"),
          },
          {
            t: L("选择 **选项 → USB/SD**，等待刷写完成并自动重启即可。", "選擇 **選項 → USB/SD**，等待刷寫完成並自動重新啟動即可。", "Tap **Options → USB/SD** and wait for the deck to finish and reboot into EngineX OS."),
          },
        ] },
        { k: "h", id: "installer", x: L("二代机首次安装（电脑安装器）", "二代機首次安裝（電腦安裝器）", "Second-gen decks (first install)") },
        { k: "note", tone: "warn", x: L(
          "先用官方工具把二代机升级到官方 Engine OS 5.4.0 或更新版本，拔掉所有 U 盘/SD 卡并备份内置曲库——首次 USB 解锁会清空机身内置存储。",
          "先用官方工具把二代機升級至官方 Engine OS 5.4.0 或更新版本，拔除所有隨身碟/SD 卡並備份內建曲庫——首次 USB 解鎖會清空機身內建儲存空間。",
          "Update your deck to official Engine OS 5.4.0 or newer first, unplug USB/SD drives, and back up internal music — first-time USB unlock erases internal storage."
        ) },
        { k: "steps", items: [
          {
            t: L("下载并解压你电脑系统的 `EngineX-Installer`。", "下載並解壓縮你電腦系統的 `EngineX-Installer`。", "Download and unzip `EngineX-Installer` for Windows, macOS, or Linux."),
          },
          {
            t: L("用 USB 线连接碟机和电脑，在碟机上进入 **设置 → 关于 / 更新 → 固件更新模式**。", "用 USB 線連接播放機與電腦，在播放機上進入 **設定 → 關於 / 更新 → 韌體更新模式**。", "Connect the deck to your computer over USB and enter **Settings → About / Update → Firmware Update Mode**."),
          },
          {
            t: L("运行 `Install-EngineX.bat`（Windows）、`Install-EngineX.command`（macOS）或 `./install-enginex.sh`（Linux），按屏幕提示完成。", "執行 `Install-EngineX.bat`（Windows）、`Install-EngineX.command`（macOS）或 `./install-enginex.sh`（Linux），依畫面提示完成。", "Run `Install-EngineX.bat` (Windows), `Install-EngineX.command` (macOS), or `./install-enginex.sh` (Linux) and follow the prompts."),
            d: L("刷写过程中请勿断电或拔线。`PRIME 4 G2` 与 `SYSTEM ONE` 写入完成后需手动关机再开机。", "刷寫過程中請勿斷電或拔線。`PRIME 4 G2` 與 `SYSTEM ONE` 寫入完成後需手動關機再開機。", "Keep power and USB connected while writing. On `PRIME 4 G2` and `SYSTEM ONE`, power off and back on when finished."),
          },
        ] },
      ],
    },

    /* ───────────── 2. Downloads ───────────── */
    {
      id: "downloads",
      title: L("下载固件与安装器", "下載韌體與安裝器", "Downloads"),
      nav: L("下载", "下載", "Downloads"),
      blocks: [
        { k: "p", x: L(
          `当前版本：**EngineX OS ${V}**（基于官方 Engine OS 5.4.0）。16 款机型统一使用 \`*-Update.img\` 升级包。`,
          `目前版本：**EngineX OS ${V}**（基於官方 Engine OS 5.4.0）。16 款機型統一使用 \`*-Update.img\` 升級包。`,
          `Current version: **EngineX OS ${V}** (on official Engine OS 5.4.0). All 16 models use unified \`*-Update.img\` files.`
        ) },
        { k: "h", id: "installer-dl", x: L("电脑安装器（二代机首次安装 / 恢复原厂）", "電腦安裝器（二代機首次安裝 / 恢復原廠）", "Desktop Installer (first-time Gen-2 & restore)") },
        { k: "installers" },
        { k: "h", id: "models", x: L("16 款机型固件（*-Update.img）", "16 款機型韌體（*-Update.img）", "All 16 Models (*-Update.img)") },
        { k: "models" },
      ],
    },

    /* ───────────── 3. Update & Restore ───────────── */
    {
      id: "update",
      title: L("升级与恢复原厂", "升級與恢復原廠", "Update & Restore"),
      nav: L("升级与恢复", "升級與恢復", "Update"),
      blocks: [
        { k: "h", id: "ota", x: L("在碟机屏幕一键升级", "在播放機螢幕一鍵升級", "Update on the deck") },
        { k: "steps", items: [
          {
            t: L("把已安装 EngineX OS 的碟机连上 Wi-Fi 或有线网络。", "將已安裝 EngineX OS 的播放機連上 Wi-Fi 或有線網路。", "Connect your deck to Wi-Fi or Ethernet."),
          },
          {
            t: L("打开 **设置 → 关于 / 更新**，看到新版本提示后点 **更新** 即可自动校验并升级。", "開啟 **設定 → 關於 / 更新**，看到新版本提示後點 **更新** 即可自動驗證並升級。", "Open **Settings → About / Update** and tap **Update**. The deck verifies and installs the update automatically."),
            d: L("没有网络时，也可以把新的 `*-Update.img` 放进 U 盘根目录离线升级。", "沒有網路時，也可以把新的 `*-Update.img` 放進隨身碟根目錄離線升級。", "Prefer offline? Put the new `*-Update.img` on a USB stick instead."),
            shot: "06-preferences-enginex-github-update.png",
            cap: L("设置 → 关于 / 更新：点击「更新」在线升级", "設定 → 關於 / 更新：點擊「更新」線上升級", "Settings → About / Update: tap Update"),
          },
        ] },
        { k: "h", id: "restore", x: L("随时恢复官方 Engine OS", "隨時恢復官方 Engine OS", "Return to official Engine OS") },
        { k: "steps", items: [
          {
            t: L("**二代机**：打开网页控制台（`:8080`），点击 **卸载恢复原厂**（保留曲库与设置）。", "**二代機**：開啟網頁主控台（`:8080`），點擊 **解除安裝恢復原廠**（保留曲庫與設定）。", "**Second-gen decks**: open the Web Console (`:8080`) and click **Revert to Stock** (keeps your music and settings)."),
          },
          {
            t: L("**一代机**：让碟机和电脑连在同一网络，运行安装器文件夹里的 `Restore-Official-Firmware` 按提示刷回官方 5.4.0。", "**一代機**：讓播放機與電腦連在同一網路，執行安裝器資料夾裡的 `Restore-Official-Firmware` 依提示刷回官方 5.4.0。", "**First-gen decks**: connect the deck and computer to the same network and run `Restore-Official-Firmware` from the installer folder."),
          },
        ] },
      ],
    },

    /* ───────────── 4. What's New ───────────── */
    {
      id: "whatsnew",
      title: L(`5.4.0.3 更新内容`, `5.4.0.3 更新內容`, `What's New in ${V}`),
      nav: L("更新内容", "更新內容", "What's New"),
      blocks: [
        { k: "p", x: L(
          "本次更新基于官方 Engine OS 5.4.0，重点提升启动速度、分轨管理与曲目分析体验。",
          "本次更新基於官方 Engine OS 5.4.0，重點提升啟動速度、分軌管理與曲目分析體驗。",
          "Built on official Engine OS 5.4.0, this update focuses on faster startup, better Stems management, and smoother track analysis."
        ) },
        { k: "ul", x: [
          L("**启动更快，慢速 U 盘录音更稳**：缩短开机时间；向较慢的 U 盘录音后，停止、弹出或关机不再卡住。", "**啟動更快，慢速隨身碟錄音更穩**：縮短開機時間；向較慢的隨身碟錄音後，停止、退出或關機不再卡住。", "**Faster startup & reliable slow-USB recording**: quicker boot and smooth stop, eject, and shutdown when recording to slower USB drives."),
          L("**可选 BeatGridX 分析引擎**：在 `配置 → 曲库 → 分析引擎` 选择 `Engine`（默认）或 `BeatGridX`，也可在文件夹和歌单上直接点 `分析`。", "**可選 BeatGridX 分析引擎**：在 `設定檔 → 曲庫 → 分析引擎` 選擇 `Engine`（預設）或 `BeatGridX`，也可在資料夾與歌單上直接點 `分析`。", "**Optional BeatGridX analyzer**: pick `Engine` (default) or `BeatGridX` under `Profile → Library → Analysis Engine`, or batch-analyze folders and playlists."),
          L("**Stems 管理与来源标记**：在网页控制台 `曲库 → Stems 管理` 集中重算或删除 Stems，在碟机 Stems 列表左滑重算、右滑删除，并显示分轨来源标记。", "**Stems 管理與來源標記**：在網頁主控台 `曲庫 → Stems 管理` 集中重算或刪除 Stems，在播放機 Stems 清單左滑重算、右滑刪除，並顯示分軌來源標記。", "**Stems Manager & source labels**: manage all `.stems` files in the Web Console, swipe left/right in the on-deck Stems list to re-analyze or delete, and see which engine created each file."),
          L("**17 种 Color FX 与 Mixstream 混响**：`配置 → 播放 → 全局 Color FX 风格` 新增 17 种先锋风格效果并支持按按键分别指定；Mixstream Pro 系列的 `Reverb` 滤波效果恢复出声。", "**17 種 Color FX 與 Mixstream 殘響**：`設定檔 → 播放 → 全域 Color FX 風格` 新增 17 種先鋒風格效果並支援依按鍵分別指定；Mixstream Pro 系列的 `Reverb` 濾波效果恢復出聲。", "**17 Color FX styles & Mixstream Reverb**: choose from 17 Pioneer-style Color FX under `Profile → Playback → Global Color FX Style`, assign styles per Sweep FX button, and use `Reverb` on Mixstream Pro models."),
          L("**二代 32 位机支持 Mac APFS 只读**：`SC LIVE 2/4`、`PRIME 4+`、`PRIME GO+` 与 `Mixstream Pro+ / Pro Go` 可直接读取 Mac APFS 磁盘。", "**二代 32 位元機支援 Mac APFS 唯讀**：`SC LIVE 2/4`、`PRIME 4+`、`PRIME GO+` 與 `Mixstream Pro+ / Pro Go` 可直接讀取 Mac APFS 磁碟。", "**Read-only Mac APFS on 32-bit Gen-2 decks**: plug in Mac APFS drives read-only on `SC LIVE 2/4`, `PRIME 4+`, `PRIME GO+`, and `Mixstream Pro+ / Pro Go`."),
          L("**更多流媒体与硬件细节**：支持 OneDrive、Google Drive 与 Deezer 家庭账号；`SYSTEM ONE` 竖屏布局更完整；`LC6000` 可接在 USB 集线器上使用。", "**更多串流與硬體細節**：支援 OneDrive、Google Drive 與 Deezer 家庭帳號；`SYSTEM ONE` 直立螢幕版面更完整；`LC6000` 可接在 USB 集線器上使用。", "**Streaming & hardware polish**: OneDrive, Google Drive, and Deezer Family support; cleaner portrait layout on `SYSTEM ONE`; `LC6000` works through a USB hub."),
        ] },
        { k: "p", x: L(
          "完整版本历史与技术说明请见 <a href=\"https://github.com/Cd1s/EngineX-OS/releases\" target=\"_blank\" rel=\"noopener\">GitHub Releases ↗</a>。",
          "完整版本紀錄與技術說明請見 <a href=\"https://github.com/Cd1s/EngineX-OS/releases\" target=\"_blank\" rel=\"noopener\">GitHub Releases ↗</a>。",
          "For full release history and technical notes, see <a href=\"https://github.com/Cd1s/EngineX-OS/releases\" target=\"_blank\" rel=\"noopener\">GitHub Releases ↗</a>."
        ) },
        { k: "h", id: "next", x: L("即将推出", "即將推出", "Coming next") },
        { k: "note", tone: "new", x: L(
          "下一版将在碟机屏幕上直接加入 **只读 U 盘** 开关，并在插入 U 盘时提供只读弹窗选择。详见 <a href=\"#readonly\">只读 U 盘</a>。",
          "下一版將在播放機螢幕上直接加入 **唯讀隨身碟** 開關，並在插入隨身碟時提供唯讀彈窗選擇。詳見 <a href=\"#readonly\">唯讀隨身碟</a>。",
          "A dedicated on-deck **Read-only USB** setting and an insert-time prompt when plugging in a drive are coming in the next update. See <a href=\"#readonly\">Read-only USB</a>."
        ) },
      ],
    },

    /* ───────────── 5. Stems ───────────── */
    {
      id: "stems",
      title: L("4 轨 Stems 分轨", "4 軌 Stems 分軌", "4-Part Stems"),
      nav: L("Stems 分轨", "Stems 分軌", "Stems"),
      blocks: [
        { k: "p", x: L(
          "把任意本地、rekordbox 或流媒体曲目拆成人声、旋律、贝斯与鼓组四轨，演出时用打击垫或通道 EQ 旋钮即时开关。",
          "把任意本機、rekordbox 或串流曲目拆成人聲、旋律、貝斯與鼓組四軌，演出時用打擊墊或通道 EQ 旋鈕即時開關。",
          "Separate any local, rekordbox, or streaming track into Vocals, Melody, Bass, and Drums, then control them with Performance Pads or channel EQ knobs."
        ) },
        { k: "shot", name: "01-deck-stems-official-pads.png", cap: L("主界面的 4 轨 Stems 打击垫控制与 3-Band 波形", "主畫面的 4 軌 Stems 打擊墊控制與 3-Band 波形", "4-part Stems pad controls and 3-Band waveform") },
        { k: "h", id: "how", x: L("使用步骤", "使用步驟", "How to split a track") },
        { k: "steps", items: [
          {
            t: L("在任意歌单里把曲目**向左滑**，点 **Stems** 开始分轨（不会打断当前播放）。", "在任意歌單裡把曲目**向左滑**，點 **Stems** 開始分軌（不會中斷目前播放）。", "Swipe left on any track in a playlist and tap **Stems** (playback stays uninterrupted)."),
            shot: "05-streaming-playlists-bpm-swipe.png",
            cap: L("在歌单中左滑一键分轨", "在歌單中左滑一鍵分軌", "Swipe left to split Stems"),
          },
          {
            t: L("完成后在侧边栏 **Stems** 列表里直接加载。在该列表左滑可重新分析，右滑可删除 Stems。", "完成後在側邊欄 **Stems** 清單裡直接載入。在該清單左滑可重新分析，右滑可刪除 Stems。", "Open the **Stems** sidebar list to load finished tracks. Swipe left there to re-analyze or right to delete Stems."),
            shot: "02-library-native-stems-list.png",
            cap: L("曲库侧边栏的 Stems 专属列表", "曲庫側邊欄的 Stems 專屬清單", "Stems list in the library sidebar"),
          },
          {
            t: L("按打击垫切入 Stems 模式，或在 `配置 → 播放 → 分轨 EQ 模式`（或 `Shift + Cue`）改用通道 EQ 旋钮控制。", "按打擊墊切入 Stems 模式，或在 `設定檔 → 播放 → 分軌 EQ 模式`（或 `Shift + Cue`）改用通道 EQ 旋鈕控制。", "Use Stems pad mode, or turn on `Profile → Playback → Stems EQ Mode` (or press `Shift + Cue`) to control stems with channel EQ knobs."),
          },
        ] },
        { k: "h", id: "mode", x: L("选择分轨方式", "選擇分軌方式", "Choose where Stems render") },
        { k: "p", x: L(
          "在 `设置 → 服务 → Stems 分轨方式`（`配置 → 曲库` 与网页控制台也有同一项）可以免重启切换：",
          "在 `設定 → 服務 → Stems 分軌方式`（`設定檔 → 曲庫` 與網頁主控台也有同一項）可以免重啟切換：",
          "Switch live without restarting under `Settings → Services → Stems Processing` (also in `Profile → Library` and the Web Console):"
        ) },
        { k: "table",
          head: [L("选项", "選項", "Mode"), L("说明", "說明", "How it works")],
          rows: [
            [L("`官方引擎`（默认）", "`官方引擎`（預設）", "`Official (Engine)` (default)"), L("64 位机型使用原厂 Stems Pro；32 位机型自动按「自动」顺序处理。", "64 位元機型使用原廠 Stems Pro；32 位元機型自動依「自動」順序處理。", "Uses built-in Stems Pro on 64-bit models; follows Auto on 32-bit models.")],
            [L("`自动`", "`自動`", "`Auto`"), L("优先用服务器，其次局域网电脑，最后回退到本机分轨。", "優先用伺服器，其次區域網路電腦，最後退回本機分軌。", "Tries your Server, then a LAN Computer, then On Deck.")],
            [L("`局域网电脑`", "`區域網路電腦`", "`LAN Computer`"), L("用同一 Wi-Fi/网线下的电脑运行安装器自带的 `stems` 工具，分轨音质高且免配置 IP。", "用同一 Wi-Fi/網路線下的電腦執行安裝器附帶的 `stems` 工具，分軌音質高且免設 IP。", "Uses a computer on your local network running the bundled `stems` helper for high-quality separation.")],
            [L("`服务器`", "`伺服器`", "`Server`"), L("连接你自建的远程分轨后端，外出演出也能用高音质分轨。", "連接你自建的遠端分軌後端，外出演出也能用高音質分軌。", "Uses your own remote Stems server from anywhere.")],
            [L("`本机分轨`", "`本機分軌`", "`On Deck`"), L("完全离线在碟机本地分轨（基础音质，无需电脑或网络）。", "完全離線在播放機本機分軌（基礎音質，無須電腦或網路）。", "Runs completely offline on the deck itself (basic quality, no computer needed).")],
          ],
        },
        { k: "p", x: L(
          "**即时 Stems**（默认关闭）：分轨方式为 `自动`、`局域网电脑` 或 `服务器` 时，在 `设置 → 服务 → 即时 Stems`（网页控制台也有同一项）开启后，载入曲目时自动开始分轨，由该电脑或服务器计算，不保存结果；它需要保持在线。",
          "**即時 Stems**（預設關閉）：分軌方式為 `自動`、`區域網路電腦` 或 `伺服器` 時，在 `設定 → 服務 → 即時 Stems`（網頁主控台也有同一項）開啟後，載入曲目時自動開始分軌，由該電腦或伺服器計算，不儲存結果；它需要保持在線。",
          "**Instant Stems** (off by default): with `Auto`, `LAN Computer` or `Server`, turn on `Settings → Services → Instant Stems` (also in the Web Console) and Stems start by themselves when a track is loaded, computed by that computer or server. Nothing is saved, and it has to stay online."
        ) },
        { k: "h", id: "manager", x: L("在网页控制台批量管理", "在網頁主控台批次管理", "Manage Stems in the Web Console") },
        { k: "p", x: L(
          "在网页控制台打开 **曲库 → Stems 管理**，可以筛选驱动器或生成来源，勾选曲目一键重新分析或清理不需要的 Stems。",
          "在網頁主控台開啟 **曲庫 → Stems 管理**，可以篩選磁碟機或產生來源，勾選曲目一鍵重新分析或清理不需要的 Stems。",
          "Open **Library → Stems Manager** in the Web Console to filter by drive or source, then re-analyze or delete `.stems` files in one place."
        ) },
        { k: "shot", name: "35-webui-stems-manager.png", cap: L("网页控制台 → 曲库 → Stems 管理", "網頁主控台 → 曲庫 → Stems 管理", "Web Console → Library → Stems Manager") },
      ],
    },

    /* ───────────── 6. Streaming & Cloud ───────────── */
    {
      id: "streaming",
      title: L("流媒体与云端音源", "串流與雲端音源", "Streaming & Cloud"),
      nav: L("流媒体", "串流", "Streaming"),
      blocks: [
        { k: "p", x: L(
          "音源菜单内置 7 个流媒体服务以及 WebDAV、NAS、OneDrive、Google Drive，全部支持手机扫码登录与本地离线缓存。",
          "來源選單內建 7 個串流服務以及 WebDAV、NAS、OneDrive、Google Drive，全部支援手機掃碼登入與本機離線快取。",
          "Access 7 streaming services plus WebDAV, NAS, OneDrive, and Google Drive right from Sources, with phone QR sign-in and offline caching."
        ) },
        { k: "shot", name: "03-sources-5-streaming-platforms.png", cap: L("来源页：7 大流媒体服务一屏列出", "來源頁：7 大串流服務一螢幕列出", "Sources screen with all 7 streaming services") },
        { k: "h", id: "login", x: L("扫码登录与音质设置", "掃碼登入與音質設定", "Sign in & audio quality") },
        { k: "steps", items: [
          {
            t: L("打开 **设置 → 服务**，勾选你要使用的平台，并在 `流媒体音质` 选择 FLAC 无损或 320 kbps。", "開啟 **設定 → 服務**，勾選你要使用的平台，並在 `串流音質` 選擇 FLAC 無損或 320 kbps。", "Open **Settings → Services**, turn on the services you use, and choose FLAC or 320 kbps under `Streaming Quality`."),
            shot: "09-settings-services-streaming.png",
            cap: L("设置 → 服务：按平台开关流媒体", "設定 → 服務：依平台開關串流", "Settings → Services: toggle streaming services"),
          },
          {
            t: L("回到 **来源** 页面点击对应平台，用手机扫描屏幕二维码完成登录。", "回到 **來源** 頁面點擊對應平台，用手機掃描螢幕 QR Code 完成登入。", "Open **Sources**, tap a service, and scan the QR code with your phone."),
            shot: "04-streaming-qr-login.png",
            cap: L("手机扫码登录并同步歌单", "手機掃碼登入並同步歌單", "Scan the QR code with your phone"),
          },
        ] },
        { k: "h", id: "spotify", x: L("Spotify 浏览与匹配播放", "Spotify 瀏覽與比對播放", "Spotify browsing & matched playback") },
        { k: "note", x: L("Spotify 暂停原生音频，保留登录浏览并匹配其他已登录服务：在碟机登录 Spotify 后可浏览歌单、收藏与搜索，播放新曲目时会自动从你已登录的其他服务匹配音频。Apple Music 保留原厂入口并新增 `Apple Music (EngineX)`。", "Spotify 暫停原生音訊，保留登入瀏覽並比對其他已登入服務：在播放機登入 Spotify 後可瀏覽歌單、收藏與搜尋，播放新曲目時會自動從你已登入的其他服務比對音訊。Apple Music 保留原廠入口並新增 `Apple Music (EngineX)`。", "Spotify native audio is paused; sign in to browse playlists, likes, and search, and play new tracks matched from another signed-in service. Stock `Apple Music` stays available alongside `Apple Music (EngineX)`.") },
        { k: "note", x: L("在 Web 控制台 → 音乐 → **Spotify 音源**（与碟机 `设置 → 服务 → Spotify 音源` 同步）可选择优先匹配的平台。", "在 Web 主控台 → 音樂 → **Spotify 音源**（與播放機 `設定 → 服務 → Spotify 音源` 同步）可選擇優先比對的平台。", "Pick your preferred match provider under Web console → Music → **Spotify audio source** (synced with `Settings → Services → Spotify Audio Source`).") },
        { k: "shot", name: "24b-spotify-source-console.png", cap: L("网页控制台：Spotify 匹配音源设置", "網頁主控台：Spotify 比對音源設定", "Web Console: Spotify audio source setting") },
        { k: "h", id: "cloud", x: L("WebDAV、NAS 与跨机复制登录", "WebDAV、NAS 與跨機複製登入", "WebDAV, NAS & copy logins") },
        { k: "ul", x: [
          L("**自建曲库与网盘**：在 `设置 → 服务 → 云端` 添加多台 WebDAV、NAS、OneDrive 或 Google Drive，它们会直接出现在 `来源` 列表里。", "**自建曲庫與雲端硬碟**：在 `設定 → 服務 → 雲端` 新增多台 WebDAV、NAS、OneDrive 或 Google Drive，會直接出現在 `來源` 清單裡。", "**Cloud & NAS**: add WebDAV, NAS, OneDrive, or Google Drive under `Settings → Services → Cloud` so they appear directly in `Sources`."),
          L("**换机免重登**：在 `设置 → 设备 → 从另一台设备复制登录信息` 输入 `设备代码`，就能把账号和服务器复制到另一台碟机。", "**換機免重登**：在 `設定 → 裝置 → 從另一台裝置複製登入資訊` 輸入 `裝置代碼`，就能把帳號與伺服器複製到另一台播放機。", "**Copy logins**: use `Settings → Device → Copy logins from another deck` with the `Device code` to transfer logins to a second deck."),
        ] },
        { k: "shot", name: "13-preferences-services.png", cap: L("设置 → 服务：云端存储、音质与 Pro DJ Link", "設定 → 服務：雲端儲存、音質與 Pro DJ Link", "Settings → Services: Cloud, quality, and Pro DJ Link") },
      ],
    },

    /* ───────────── 7. Rekordbox & Pro DJ Link ───────────── */
    {
      id: "rekordbox",
      title: L("Rekordbox U 盘与 Pro DJ Link", "Rekordbox 隨身碟與 Pro DJ Link", "Rekordbox & Pro DJ Link"),
      nav: L("Rekordbox / CDJ", "Rekordbox / CDJ", "Rekordbox / CDJ"),
      blocks: [
        { k: "h", id: "usb", x: L("插上 rekordbox U 盘直接打碟", "插上 rekordbox 隨身碟直接演出", "Plug in a rekordbox USB drive") },
        { k: "steps", items: [
          {
            t: L("插入 rekordbox 5、6 或 7 导出的 U 盘（支持 FAT32、exFAT、NTFS、Mac HFS+，以及 32 位机型的只读 APFS）。", "插入 rekordbox 5、6 或 7 匯出的隨身碟（支援 FAT32、exFAT、NTFS、Mac HFS+，以及 32 位元機型的唯讀 APFS）。", "Plug in any rekordbox 5, 6, or 7 USB drive (FAT32, exFAT, NTFS, Mac HFS+, plus read-only APFS on 32-bit decks)."),
            shot: "29-rekordbox-folder-stems.png",
            cap: L("插盘秒开 rekordbox 歌单、封面、热标与拍线", "插碟秒開 rekordbox 歌單、封面、熱標與拍線", "Instant rekordbox playlists, artwork, cues, and grids"),
          },
          {
            t: L("在 `配置 → 曲库 → rekordbox 曲库视图` 可切换文件夹显示方式。演完请先安全 **弹出**，再插回 rekordbox 或 CDJ。", "在 `設定檔 → 曲庫 → rekordbox 曲庫檢視` 可切換資料夾顯示方式。演出完請先安全 **退出**，再插回 rekordbox 或 CDJ。", "Choose how playlists are grouped in `Profile → Library → rekordbox Library View`. Always **Eject** before moving the stick back to rekordbox or a CDJ."),
          },
        ] },
        { k: "note", x: L(
          "如果同一块 U 盘里**同时**已有 Engine 曲库和 rekordbox 导出，EngineX 默认保持你的 Engine 曲库原样不动；想只读不写入请见 <a href=\"#readonly\">只读 U 盘</a>。",
          "如果同一個隨身碟裡**同時**已有 Engine 曲庫與 rekordbox 匯出，EngineX 預設保持你的 Engine 曲庫原樣不動；想唯讀不寫入請見 <a href=\"#readonly\">唯讀隨身碟</a>。",
          "If a drive already holds both an Engine library and a rekordbox export, EngineX leaves your existing Engine library untouched by default. To block all writes on a drive, see <a href=\"#readonly\">Read-only USB</a>."
        ) },
        { k: "h", id: "cdj", x: L("与 CDJ-3000 / XDJ-AZ 联机", "與 CDJ-3000 / XDJ-AZ 連線", "Link with CDJ-3000 & XDJ-AZ") },
        { k: "steps", items: [
          {
            t: L("用网线把碟机与 CDJ、XDJ-AZ 或开启 `LINK` 的电脑 rekordbox 连到同一局域网。", "用網路線把播放機與 CDJ、XDJ-AZ 或開啟 `LINK` 的電腦 rekordbox 連到同一區域網路。", "Connect your deck and CDJ, XDJ-AZ, or rekordbox (Export mode with `LINK`) over Ethernet."),
          },
          {
            t: L("打开 **设置 → 服务 → Pro DJ Link**，即可互相浏览 U 盘/SD 曲库、同步 MASTER 并在屏幕看到对方波形。", "開啟 **設定 → 服務 → Pro DJ Link**，即可互相瀏覽隨身碟/SD 曲庫、同步 MASTER 並在螢幕看到對方波形。", "Turn on **Settings → Services → Pro DJ Link** to share drives, hand over MASTER, and view linked waveforms."),
          },
        ] },
        { k: "h", id: "analysis", x: L("分析引擎：Engine 或 BeatGridX", "分析引擎：Engine 或 BeatGridX", "Track analysis: Engine or BeatGridX") },
        { k: "p", x: L(
          "在 `配置 → 曲库 → 分析引擎`（或网页控制台）可选择未分析曲目的分析引擎：升级后这里一律为 `Engine`（之前开过 `AI 节拍网格` 也一样），要使用 BeatGridX 请在这里选择 `BeatGridX`。服务给 BeatGridX 一次分析预算：估算曲目时长的 10% 加 20 秒，最低 20 秒；超时或失败时交由 Engine 接手，整首曲目可能比只用 Engine 更久。",
          "在 `設定檔 → 曲庫 → 分析引擎`（或網頁主控台）可選擇未分析曲目的分析引擎：升級後這裡一律為 `Engine`（之前開過 `AI 節拍網格` 也一樣），要使用 BeatGridX 請在這裡選擇 `BeatGridX`。服務給 BeatGridX 一次分析預算：估算曲目時長的 10% 加 20 秒，最低 20 秒；逾時或失敗時交由 Engine 接手，整首曲目可能比只用 Engine 更久。",
          "Pick `Engine` (default) or `BeatGridX` under `Profile → Library → Analysis Engine` (also in the Web Console). After upgrading it starts on `Engine` — choose `BeatGridX` there to use it. For each unanalyzed track, the service gives BeatGridX one budget of max(20 seconds, 10% of the estimated track length + 20 seconds); if it times out, stock Engine takes over, so the track can take longer than with Engine alone."
        ) },
        { k: "shots", items: [
          { name: "30-profile-library-analysis-engine.png", cap: L("配置 → 曲库：选择 Engine 或 BeatGridX", "設定檔 → 曲庫：選擇 Engine 或 BeatGridX", "Profile → Library: choose Engine or BeatGridX") },
          { name: "36-webui-analyze-library.png", cap: L("网页控制台：按文件夹或歌单批量分析", "網頁主控台：依資料夾或歌單批次分析", "Web Console: batch-analyze folders or playlists") },
        ] },
      ],
    },

    /* ───────────── 8. Read-only USB ───────────── */
    {
      id: "readonly",
      title: L("只读 U 盘", "唯讀隨身碟", "Read-only USB"),
      nav: L("只读 U 盘", "唯讀隨身碟", "Read-only USB"),
      blocks: [
        { k: "p", x: L(
          "使用朋友的 U 盘、备份盘或不想被改动的演出盘时，可以开启只读模式：碟机照常读歌播放，不会把 Cue、分析结果或曲库修改写回磁盘。",
          "使用朋友的隨身碟、備份碟或不想被改動的演出碟時，可以開啟唯讀模式：播放機照常讀歌播放，不會把 Cue、分析結果或曲庫修改寫回磁碟。",
          "Use read-only mode when playing from a borrowed stick or backup drive. Tracks load and play normally while cues, analysis, and library edits are never written back to the drive."
        ) },
        { k: "h", id: "console", x: L("方式一：全局只读（网页控制台）", "方式一：全域唯讀（網頁主控台）", "Option 1: All drives (Web Console)") },
        { k: "steps", items: [
          {
            t: L("在手机或电脑浏览器打开碟机网页控制台（`http://<碟机IP>:8080`）。", "在手機或電腦瀏覽器開啟播放機網頁主控台（`http://<播放機IP>:8080`）。", "Open the deck's Web Console in your browser at `http://<deck-ip>:8080`."),
          },
          {
            t: L("进入 **设置 → 媒体 / 曲库 → 只读媒体**，打开开关。", "進入 **設定 → 媒體 / 曲庫 → 唯讀媒體**，開啟開關。", "Go to **Settings → Media / Library → Read-only media** and turn it on."),
          },
          {
            t: L("先安全**弹出** U 盘/SD 卡再**重新插入**，设置随即生效。", "先安全**退出**隨身碟/SD 卡再**重新插入**，設定隨即生效。", "**Eject** and **re-insert** your USB/SD drive for the change to take effect."),
          },
        ] },
        { k: "h", id: "perdrive", x: L("方式二：只保护某一个 rekordbox U 盘", "方式二：只保護某一個 rekordbox 隨身碟", "Option 2: Single rekordbox drive") },
        { k: "steps", items: [
          {
            t: L("把 rekordbox U 盘插到电脑上，打开根目录（与 `PIONEER` 文件夹同一层）。", "把 rekordbox 隨身碟插到電腦上，開啟根目錄（與 `PIONEER` 資料夾同一層）。", "Open the root of your rekordbox USB drive on a computer (beside the `PIONEER` folder)."),
          },
          {
            t: L("新建一个名为 `ENGINEX-RB-OFF` 的**空文件夹**。", "建立一個名為 `ENGINEX-RB-OFF` 的**空資料夾**。", "Create an empty folder named `ENGINEX-RB-OFF`."),
          },
          {
            t: L("安全弹出后插回碟机——该盘上的导入与 Cue 写回都会自动停用。删掉这个文件夹即可恢复。", "安全退出後插回播放機——該碟上的匯入與 Cue 寫回都會自動停用。刪除這個資料夾即可恢復。", "Eject and plug it into the deck — imports and cue write-back stay off for that drive until you delete the folder."),
          },
        ] },
        { k: "note", tone: "new", x: L(
          "下一版将直接在碟机屏幕上提供只读 U 盘设置，并在插入 U 盘时弹出只读选择提示，无需打开电脑或网页控制台。",
          "下一版將直接在播放機螢幕上提供唯讀隨身碟設定，並在插入隨身碟時彈出唯讀選擇提示，無須開啟電腦或網頁主控台。",
          "The next update adds an on-deck Read-only USB setting and an insert-time popup when you plug in a drive, so you won't need the Web Console."
        ) },
      ],
    },

    /* ───────────── 9. Views & Layout ───────────── */
    {
      id: "views",
      title: L("联机视图与界面布局", "連線檢視與版面配置", "Views & Linked Decks"),
      nav: L("视图与布局", "檢視與版面", "Views & Layout"),
      blocks: [
        { k: "p", x: L(
          "两台独立碟机用网线相连后，可以直接在主屏幕上同时查看本机与对端碟机的实时波形，并保存最多 5 组界面布局。",
          "兩台獨立播放機以網路線相連後，可以直接在主螢幕上同時檢視本機與對端播放機的即時波形，並儲存最多 5 組版面配置。",
          "Link two players over Ethernet to watch both decks' live waveforms on one screen, and save up to 5 custom layout presets."
        ) },
        { k: "shot", name: "12-4deck-shadow.png", cap: L("双机四轨同屏视图与实时影子波形", "雙機四軌同螢幕檢視與即時影子波形", "Linked 4-deck view with live shadow waveforms") },
        { k: "h", id: "paired", x: L("开启联机双轨或四轨", "開啟連線雙軌或四軌", "Turn on Linked View") },
        { k: "steps", items: [
          {
            t: L("用网线连接两台碟机，在屏幕上打开 **布局 → ENGINEX 视图预设**。", "用網路線連接兩台播放機，在螢幕上開啟 **版面 → ENGINEX 視圖預設**。", "Connect your decks by Ethernet and open **Layout → ENGINEX VIEW PRESET**."),
            shot: "23-paired-player-setting.png",
            cap: L("布局 → ENGINEX 视图预设：打开「显示联机碟机」并设置碟轨角色", "版面 → ENGINEX 視圖預設：開啟「顯示聯機碟機」並設定碟軌角色", "Layout → ENGINEX VIEW PRESET: Show Linked Player & Deck Role"),
          },
          {
            t: L("打开 **显示联机碟机**，再按习惯组合 `2 轨 / 4 轨` 与 `2 条波形 / 4 条波形`（例如 2 轨 + 2 条波形即双碟机配对）。", "開啟 **顯示聯機碟機**，再依習慣組合 `2 軌 / 4 軌` 與 `2 條波形 / 4 條波形`（例如 2 軌 + 2 條波形即雙播放機配對）。", "Turn on **Show Linked Player**, then combine `2 Decks / 4 Decks` with `2 Waveforms / 4 Waveforms` (2 Decks + 2 Waveforms = Paired Player)."),
            shot: "22-paired-player.png",
            cap: L("双碟机配对视图：本机在上，对端碟机在下", "雙播放機配對檢視：本機在上，對端播放機在下", "Paired Player: your deck on top, partner deck below"),
          },
        ] },
        { k: "h", id: "presets", x: L("保存视图、缩放与波形颜色", "儲存視圖、縮放與波形顏色", "Saved views, scale & waveforms") },
        { k: "shots", items: [
          { name: "11-layout-manager.png", cap: L("布局页：视图 1–5、界面缩放、双栏浏览与热标倒数", "版面頁：視圖 1–5、介面縮放、雙欄瀏覽與熱標倒數", "Layout: Views 1–5, UI Scale, Dual-Column Browser") },
          { name: "17-profile-display.png", cap: L("配置 → 显示：切换 Denon / RGB / 3-Band 波形", "設定檔 → 顯示：切換 Denon / RGB / 3-Band 波形", "Profile → Display: Denon / RGB / 3-Band waveforms") },
        ] },
      ],
    },

    /* ───────────── 10. FX & Sound ───────────── */
    {
      id: "fx",
      title: L("效果与音质保护", "效果與音質保護", "FX & Sound"),
      nav: L("效果与音质", "效果與音質", "FX & Sound"),
      blocks: [
        { k: "h", id: "colorfx", x: L("17 种先锋风格 Color FX", "17 種先鋒風格 Color FX", "17 Pioneer-style Color FX") },
        { k: "steps", items: [
          {
            t: L("在带混音台的一体机上，打开 `配置 → 播放 → 全局 Color FX 风格`（或控制中心 `Color FX` 磁贴），从 17 种效果中任选一种（如 `Filter`、`Dub Echo`、`Space`、`Low Cut Echo`、`Mobius Saw`），选 `关` 则用原厂。", "在帶混音台的一體機上，開啟 `設定檔 → 播放 → 全域 Color FX 風格`（或控制中心 `Color FX` 磁貼），從 17 種效果中任選一種（如 `Filter`、`Dub Echo`、`Space`、`Low Cut Echo`、`Mobius Saw`），選 `關` 則用原廠。", "On all-in-one mixers, open `Profile → Playback → Global Color FX Style` (or the Control Center `Color FX` tile) and choose any of 17 styles (`Filter`, `Dub Echo`, `Space`, `Low Cut Echo`, `Mobius Saw`, and more), or `Off` for stock."),
            shot: "33-profile-playback-color-fx.png",
            cap: L("配置 → 播放：全局 Color FX 风格", "設定檔 → 播放：全域 Color FX 風格", "Profile → Playback: Global Color FX Style"),
          },
          {
            t: L("想让每个 Sweep FX 按键对应不同效果，把 `Color FX 触发按键` 设为 `按滤波效果按键`，再分别选择各键风格。", "想讓每個 Sweep FX 按鍵對應不同效果，把 `Color FX 觸發按鍵` 設為 `依濾波效果按鍵`，再分別選擇各鍵風格。", "To assign a different effect to each Sweep FX button, set `Color FX Button` to `Per Sweep FX` and pick each button's style."),
          },
        ] },
        { k: "h", id: "sound", x: L("音质与现场安全保护", "音質與現場安全保護", "Audio & booth protection") },
        { k: "ul", x: [
          L("**0dB 防破音软限幅与自动增益**：在 `配置 → 播放` 开启，大音量演出不削波破音，曲目响度更一致。", "**0dB 防破音軟限幅與自動增益**：在 `設定檔 → 播放` 開啟，大音量演出不削波破音，曲目響度更一致。", "**Master Soft Clipper & Auto-Gain**: keeps loud sets clean without clipping and balances track levels (`Profile → Playback`)."),
          L("**推子回音与 Mixstream 扩展效果**：一体机支持推子回音（Fader Echo）；Mixstream Pro 系列解锁全部 26 种 Beat FX 并恢复 `Reverb` 滤波效果。", "**推桿回音與 Mixstream 擴充效果**：一體機支援推桿回音（Fader Echo）；Mixstream Pro 系列解鎖全部 26 種 Beat FX 並恢復 `Reverb` 濾波效果。", "**Fader Echo & Mixstream FX**: smooth echo tails when pulling channel faders down; Mixstream Pro unlocks all 26 Beat FX plus `Reverb` Sweep FX."),
          L("**设备拔出保护**：在 `配置 → 安全` 开启后，哪怕演出时误拔 U 盘，正在播放的已缓存曲目也会继续播完。", "**儲存裝置拔除保護**：在 `設定檔 → 安全` 開啟後，哪怕演出時誤拔隨身碟，正在播放的已快取曲目也會繼續播完。", "**Drive Removal Protection**: keeps the playing cached track going even if a USB stick is accidentally pulled (`Profile → Safety`)."),
        ] },
        { k: "shots", items: [
          { name: "16-profile-playback.png", cap: L("配置 → 播放：防破音软限幅与自动增益", "設定檔 → 播放：防破音軟限幅與自動增益", "Profile → Playback: Soft Clipper & Auto-Gain") },
          { name: "25-profile-safety.png", cap: L("配置 → 安全：设备拔出保护与同步保护容差", "設定檔 → 安全：儲存裝置拔除保護與同步保護容差", "Profile → Safety: Drive Removal Protection & Sync Guard") },
        ] },
      ],
    },

    /* ───────────── 11. Controls & Languages ───────────── */
    {
      id: "controls",
      title: L("控制中心、操控与语言", "控制中心、操控與語言", "Controls & Languages"),
      nav: L("操控与语言", "操控與語言", "Controls"),
      blocks: [
        { k: "p", x: L(
          "保持原厂操作手感，把常用切换放进下拉控制中心，并支持简体中文、繁體中文、English 与 Español 实时切换。",
          "維持原廠操作手感，把常用切換放進下拉控制中心，並支援繁體中文、简体中文、English 與 Español 即時切換。",
          "Everything feels like stock Engine OS, with quick toggles in Control Center and live switching between English, Simplified Chinese, Traditional Chinese, and Spanish."
        ) },
        { k: "shots", items: [
          { name: "08-control-center.png", cap: L("下拉控制中心：波形样式、智能同步、量化与蓝牙", "下拉控制中心：波形樣式、智慧同步、量化與藍牙", "Control Center: Waveform Style, Smart Sync, Quantize") },
          { name: "06b-preferences-device.png", cap: L("设置 → 设备：语言切换、打击垫亮度与复制设置", "設定 → 裝置：語言切換、打擊墊亮度與複製設定", "Settings → Device: Language, Pad Brightness & Copy Settings") },
        ] },
        { k: "h", id: "cues", x: L("Cue、Loop 与 Sync 操控", "Cue、Loop 與 Sync 操控", "Cues, Loops & Sync") },
        { k: "ul", x: [
          L("**联动跳拍与 Loop 长度**：在 `配置 → Cue / Loop` 可开启 `Link Beat Jump / Loop Size Controls`，并完整保留原厂智能 Loop（stock Smart Loops）。", "**連動跳拍與 Loop 長度**：在 `設定檔 → Cue / Loop` 可開啟 `Link Beat Jump / Loop Size Controls`，並完整保留原廠智慧 Loop（stock Smart Loops）。", "**Linked Beat Jump & Loops**: turn on `Link Beat Jump / Loop Size Controls` under `Profile → Cues / Loops` alongside stock Smart Loops."),
          L("**关闭 Sync 时恢复原 BPM**：`Restore BPM on Sync Off` 只在速度推子居中时生效——推子居中关 Sync 即平滑回到原速，推子不在中间则保持同步速度。", "**關閉 Sync 時還原原 BPM**：`Restore BPM on Sync Off` 只在速度推桿置中時生效——推桿置中關 Sync 即平滑回到原速，推桿不在中間則維持同步速度。", "**Restore BPM on Sync Off**: only works with the pitch fader at the centre — turning Sync off returns to the track's original BPM when centered, or keeps the synced tempo if moved."),
          L("**自定义打击垫模式与蓝牙音频**：支持自定义 4 个打击垫模式键、隐藏 Roll 三连音，并支持蓝牙输入与输出到蓝牙音箱。", "**自訂打擊墊模式與藍牙音訊**：支援自訂 4 個打擊墊模式鍵、隱藏 Roll 三連音，並支援藍牙輸入與輸出至藍牙喇叭。", "**Custom Pad Modes & Bluetooth**: remap Pad Mode buttons, hide Roll triplets, and stream Bluetooth audio in or out."),
        ] },
        { k: "shots", items: [
          { name: "24-profile-cues-loops.png", cap: L("配置 → Cue / Loop 设置", "設定檔 → Cue / Loop 設定", "Profile → Cues / Loops settings") },
          { name: "07-bluetooth-audio.png", cap: L("蓝牙音频输入与输出控制", "藍牙音訊輸入與輸出控制", "Bluetooth audio input and output") },
        ] },
      ],
    },

    /* ───────────── 12. Web Console & Mods ───────────── */
    {
      id: "webui",
      title: L("网页控制台与 Mod 插件", "網頁主控台與 Mod 外掛", "Web Console & Mods"),
      nav: L("控制台与 Mod", "主控台與 Mod", "Web Console & Mods"),
      blocks: [
        { k: "h", id: "open", x: L("打开网页控制台", "開啟網頁主控台", "Open the Web Console") },
        { k: "steps", items: [
          {
            t: L("把手机或电脑连到与碟机相同的 Wi-Fi 或局域网。", "把手機或電腦連到與播放機相同的 Wi-Fi 或區域網路。", "Connect your phone or computer to the same Wi-Fi or LAN as your deck."),
          },
          {
            t: L("在碟机 **设置 → 关于 / 更新** 查看地址（如 `http://192.168.1.50:8080`），在浏览器打开并输入屏幕上的 8 位访问码。", "在播放機 **設定 → 關於 / 更新** 查看位址（如 `http://192.168.1.50:8080`），在瀏覽器開啟並輸入螢幕上的 8 位存取碼。", "Find the address (`http://<deck-ip>:8080`) in **Settings → About / Update**, open it in your browser, and enter the 8-character access code."),
            shot: "14-webui-console.png",
            cap: L("网页控制台主界面", "網頁主控台主畫面", "Web Console overview"),
          },
        ] },
        { k: "h", id: "features", x: L("常用功能与 Mod 扩展", "常用功能與 Mod 擴充", "What you can do") },
        { k: "ul", x: [
          L("**Wi-Fi 拖拽传歌**：直接把手机或电脑里的音乐拖进浏览器，无需拔插 U 盘。", "**Wi-Fi 拖曳傳歌**：直接把手機或電腦裡的音樂拖進瀏覽器，無須拔插隨身碟。", "**Wi-Fi Music Drop**: drag audio files straight onto your deck's USB or internal drive over Wi-Fi."),
          L("**直播推流与曲库工具**：一键向 Icecast / Shoutcast 直播内录音频，或批量重定位丢失曲目、导出下载日志。", "**直播推流與曲庫工具**：一鍵向 Icecast / Shoutcast 直播內錄音訊，或批次重新定位遺失曲目、下載日誌。", "**Live Stream & library tools**: broadcast your master output to Icecast/Shoutcast, relocate missing tracks, or download logs."),
          L("**安装扩展 Mod**：在 <a href=\"#mods\">Mod 社区</a> 下载 DMX 控灯、Tailscale 远程访问、俱乐部纯净模式等 `.tar.gz` 插件包，再到网页控制台上传安装。", "**安裝擴充 Mod**：在 <a href=\"#mods\">Mod 社群</a> 下載 DMX 控燈、Tailscale 遠端存取、俱樂部純淨模式等 `.tar.gz` 外掛包，再到網頁主控台上傳安裝。", "**Optional Mods**: download Mods (DMX Studio, Tailscale Remote, Minimal Club Mode, and more) from <a href=\"#mods\">Mod Hub</a> and upload the `.tar.gz` package in the Web Console."),
        ] },
        { k: "shots", items: [
          { name: "15-webui-wifi-drop.png", cap: L("网页控制台：Wi-Fi 传歌与碟机设置", "網頁主控台：Wi-Fi 傳歌與播放機設定", "Web Console: Wi-Fi drop & deck settings") },
          { name: "37-webui-community-mods.png", cap: L("网页控制台：浏览与管理 Mod 插件", "網頁主控台：瀏覽與管理 Mod 外掛", "Web Console: browse and manage Mods") },
        ] },
      ],
    },

    /* ───────────── 13. FAQ ───────────── */
    {
      id: "faq",
      title: L("常见问题", "常見問題", "FAQ"),
      nav: L("常见问题", "常見問題", "FAQ"),
      blocks: [
        { k: "faq", items: [
          {
            q: L("支持哪些机型？", "支援哪些機型？", "Which models are supported?"),
            a: L("支持 16 款 Denon DJ、Numark 与 Rane 独立设备：SC5000 / SC5000M / SC6000 / SC6000M / PRIME 4 / PRIME 2 / PRIME GO / Mixstream Pro（一代），以及 SC LIVE 4 / SC LIVE 2 / PRIME 4+ / PRIME GO+ / Mixstream Pro+ / Mixstream Pro Go / PRIME 4 G2 / Rane SYSTEM ONE（二代）。完整下载列表见 <a href=\"#downloads\">下载页</a>。", "支援 16 款 Denon DJ、Numark 與 Rane 獨立設備：SC5000 / SC5000M / SC6000 / SC6000M / PRIME 4 / PRIME 2 / PRIME GO / Mixstream Pro（一代），以及 SC LIVE 4 / SC LIVE 2 / PRIME 4+ / PRIME GO+ / Mixstream Pro+ / Mixstream Pro Go / PRIME 4 G2 / Rane SYSTEM ONE（二代）。完整下載清單見 <a href=\"#downloads\">下載頁</a>。", "All 16 Denon DJ, Numark, and Rane standalone units: SC5000, SC5000M, SC6000, SC6000M, PRIME 4, PRIME 2, PRIME GO, Mixstream Pro (Gen 1), plus SC LIVE 4, SC LIVE 2, PRIME 4+, PRIME GO+, Mixstream Pro+, Mixstream Pro Go, PRIME 4 G2, and Rane SYSTEM ONE (Gen 2). See <a href=\"#downloads\">Downloads</a>."),
          },
          {
            q: L("刷机或升级会清空我的音乐吗？", "刷機或升級會清空我的音樂嗎？", "Will installing erase my music?"),
            a: L("一代机 U 盘刷机和所有机型的后续升级都不会清空音乐和设置。只有原厂二代机**第一次**用 USB 解锁时会清空机身内置存储，操作前请先拔掉 U 盘/SD 卡并做好备份。", "一代機隨身碟刷機與所有機型的後續升級都不會清空音樂與設定。只有原廠二代機**第一次**用 USB 解鎖時會清空機身內建儲存空間，操作前請先拔除隨身碟/SD 卡並做好備份。", "First-gen USB installs and all later updates keep your music and settings. Only a stock second-gen deck's **first** USB unlock erases internal storage — unplug USB/SD drives and back up first."),
          },
          {
            q: L("能随时恢复回官方原厂系统吗？", "能隨時恢復回官方原廠系統嗎？", "Can I switch back to official Engine OS?"),
            a: L("可以。二代机在网页控制台点「卸载恢复原厂」即可（不丢数据）；一代机用安装器里的 `Restore-Official-Firmware` 刷回官方 5.4.0。步骤见 <a href=\"#update-restore\">恢复原厂</a>。", "可以。二代機在網頁主控台點「解除安裝恢復原廠」即可（不遺失資料）；一代機用安裝器裡的 `Restore-Official-Firmware` 刷回官方 5.4.0。步驟見 <a href=\"#update-restore\">恢復原廠</a>。", "Yes. On second-gen decks, click Revert to Stock in the Web Console (keeps your library). On first-gen decks, run `Restore-Official-Firmware` from the installer folder. See <a href=\"#update-restore\">Restore</a>."),
          },
          {
            q: L("Spotify 怎么播放音乐？", "Spotify 怎麼播放音樂？", "How does Spotify playback work?"),
            a: L("在碟机登录 Spotify 后可以浏览你的歌单、收藏和搜索曲目。EngineX 不直接从 Spotify 拉取音频；播放新曲目时会自动从你在碟机上登录的另一个流媒体服务匹配同一首歌。详见 <a href=\"#streaming-spotify\">Spotify 设置</a>。", "在播放機登入 Spotify 後可以瀏覽你的歌單、收藏與搜尋曲目。EngineX 不直接從 Spotify 串流音訊；播放新曲目時會自動從你在播放機上登入的另一個串流服務比對同一首歌。詳見 <a href=\"#streaming-spotify\">Spotify 設定</a>。", "Sign in to Spotify on the deck to browse playlists, liked songs, and search. EngineX does not stream audio directly from Spotify — playing a new track matches it from another service you are signed into on the deck. See <a href=\"#streaming-spotify\">Spotify setup</a>."),
          },
          {
            q: L("演出现场没有网络也能用吗？", "演出現場沒有網路也能用嗎？", "Does everything work offline at gigs?"),
            a: L("可以。本地 U 盘/SD、rekordbox 曲库、本机 Stems、Color FX、联机视图、只读 U 盘以及已缓存的流媒体离线曲库全部支持完全离线使用。", "可以。本機隨身碟/SD、rekordbox 曲庫、本機 Stems、Color FX、連線檢視、唯讀隨身碟以及已快取的串流離線曲庫全部支援完全離線使用。", "Yes. Local drives, rekordbox sticks, on-deck Stems, Color FX, linked views, read-only USB, and your cached Offline Library all work completely offline."),
          },
          {
            q: L("遇到问题去哪里反馈？", "遇到問題去哪裡回報？", "Where do I report a problem?"),
            a: L("在 <a href=\"https://github.com/Cd1s/EngineX-OS/issues\" target=\"_blank\" rel=\"noopener\">GitHub Issues</a> 提交反馈并写明你的机型和版本号；在网页控制台点击「下载日志」附上自动脱敏的日志能更快定位问题。", "在 <a href=\"https://github.com/Cd1s/EngineX-OS/issues\" target=\"_blank\" rel=\"noopener\">GitHub Issues</a> 提交回報並寫明你的機型與版本號；在網頁主控台點擊「下載日誌」附上自動脫敏的日誌能更快定位問題。", "Open an issue on <a href=\"https://github.com/Cd1s/EngineX-OS/issues\" target=\"_blank\" rel=\"noopener\">GitHub Issues</a> with your deck model and version. Attaching logs from “Download logs” in the Web Console helps us diagnose faster."),
          },
        ] },
      ],
    },
  ];

  window.DOCS = { version: V, tag: TAG, base: BASE, models: MODELS, installers: INSTALLERS, sections: SECTIONS, home: HOME };
})();
