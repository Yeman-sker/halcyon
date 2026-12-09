# Halcyon

> 白瓷 × 冰川釉蓝磨砂玻璃 × 燕麦象牙棉纸风格的 macOS 原生个人健康与 60 天减脂管理应用，基于 [MyGo](https://github.com/egoist/mygo) 原生 Metal GPU UI 框架与 Kage 着色器构建。

零 WebView、纯 Go（`CGO_ENABLED=0`）原生渲染，内嵌 4 幅成套白瓷与冰川蓝磨砂器物扉页图，采用**信息极简 + 右侧磨砂抽屉渐进披露**架构。完整设计规范见 [DESIGN.md](DESIGN.md)。

## 核心亮点

1. **左扉页 × 右主区的书册式双栏版式**
   - 左扉页（392px）采用燕麦亚麻特种纸基（`shaders/folio_bg.kage`）与椭圆径向无缝羽化着色器（`shaders/folio_art.kage`），随四屏切换平滑交叉淡入白瓷羽镇纸、冰蓝波浪雕塑、磨砂水杯与白瓷沙漏。
   - 右主区采用象牙手抄棉纸 + 冰川蓝空气光晕（`shaders/page_bg.kage`），配淡砚石板墨字阶（`#373B44`）与冰川釉蓝磨砂按钮，彻底告别高反差纯黑与杂乱绿/黄配色。
2. **原生级微动效与流畅交互**
   - 顶部悬浮磨砂胶囊导航（`今日 · 趋势 · 饮食 · 冲刺`）配备弹簧物理白色滑块，内嵌 28 枚正版 **Kubai Icons Duotone 逐层动态图标**（按 `<g data-l="N">` 预拆层缓存，悬停与点击触发克制的逐层旋转/跃出/掀盖微动效）；
   - 右侧磨砂滑出抽屉（快速记餐、**餐食实拍照片详情画廊**、护小腿守则、身体自检、自定义记餐、控卡准则、周一空腹复盘、两阶段说明、**今日成果分享海报**）支持背景虚化遮罩点击与 `Esc` 优雅关闭；
   - **饮食页联动 Cindy 实拍相册与备菜轻提示**：中段等高磨砂双卡呈现「接下来吃什么」与可点击勾选的「备菜清单」，下段「今日记录」附自动 EXIF 方向校正的圆角实拍缩略图，点击任意餐次滑出大图画廊与 Cindy 简评；
   - 热量/蛋白/饮水进度条与数字平滑缓动；首页 4 项指标悬停渐显 7 日均值/目标提示；趋势图支持指标切换平滑变形与鼠标悬停任意柱子实时跟随读数；`每日明细` 默认折叠点击平滑展开；饮食记录行悬停渐显删除按钮；支持一键导出或复制 `1200 × 1600` 竖版品牌分享海报 PNG（默认隐藏体重隐私开关）。
3. **真实 Apple 健康同步、自动热刷新与 Cindy 教练联动**
   - 自动读取、合并并静默监听 `~/Library/Mobile Documents/iCloud~is~workflow~my~workflows/Documents/HealthSync/health-*.txt`（兼容 `sample\tSleep`）与 `halcyon-journal.json`（每 2 秒轻量检查文件变化与 0 点跨日自动切换，无变化零重绘开销）。
   - 所有写入采用同目录 `flock` 文件锁 + 临时文件原子 rename，GUI 操作与外部 CLI 写入自动合并防覆盖。
   - 当日 `CoachDirective` 支持由 Cindy 动态下发定制课表、模式标签（`Cindy 调整` / `备考保精力` / `恢复降载`）与简短叮嘱，实时呈现于首页课表卡。

## 命令行控制桥 `halcyonctl`

`cmd/halcyonctl` 提供零 GUI 依赖（`CGO_ENABLED=0`）的命令行接口，供 Cindy 或终端脚本读写当日手账、下发教练处方并导出 `1200 × 1600` 分享海报：

```bash
# 编译并安装到 ~/.local/bin/halcyonctl
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ~/.local/bin/halcyonctl ./cmd/halcyonctl

# 读取融合后的当日状态（加 --json 供 Agent 解析）
halcyonctl status --json

# 记餐（支持实拍照片自动 EXIF 校正缩放归档与备注）/ 补挂照片 / 饮水 / 训练 / 身体 / 体重里程碑
halcyonctl meal add --slot 午餐 --name "番茄虾仁老豆腐蛋锅" --cal 560 --protein 44 \
  --photo /path/to/lunch.jpg --note "清汤少油，蛋白密度高"
halcyonctl meal photo --id m-122000 --add /path/to/angle2.jpg --note "补充第二张实拍"
halcyonctl water add 250
halcyonctl workout set --cardio=true --stretch=true
halcyonctl body set --leg mild_soreness --sleep 7.5
halcyonctl checkin add --weight 83.2 --waist 91.5

# 同步「接下来吃什么 & 备菜清单」轻提示（跨日保留）
halcyonctl mealplan set \
  --meal "今晚|巴沙鱼时蔬嫩豆腐锅|少油清炖 · 鱼柳 180g" \
  --meal "明早|水煮双蛋 + 无糖豆浆|出门前 10 分钟搞定" \
  --grocery "嫩牛肉卷 / 巴沙鱼柳|明早盒马买，当天清" \
  --bought "老豆腐 + 番茄|已备齐"
halcyonctl mealplan show --json
halcyonctl mealplan clear

# 下发或清除 Cindy 当日教练指令（桌面端 2 秒内自动热刷新）
halcyonctl coach set --workout "操场轻松快走 45m" --detail "备考保精力 · 穿缓震鞋" --note "23 点前入睡" --mode exam_care
halcyonctl coach clear

# 导出 1200×1600 品牌分享海报 PNG
halcyonctl poster --hide-weight=true
```

## 快捷键

- `⌘1` 今日 · `⌘2` 趋势 · `⌘3` 饮食 · `⌘4` 冲刺
- `⌘E` 分享今日手账海报 · `⌘R` 同步 Apple 健康 · `Esc` 关闭当前抽屉

## 构建与启动

```bash
# 运行全部单元测试与 UI 交互测试
go test -count=1 -v ./...

# 打包可双击运行的 macOS 原生应用包 build/Halcyon.app
./scripts/build-app.sh
open build/Halcyon.app

# 开发模式直接运行
./run.sh
```
