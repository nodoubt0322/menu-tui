# menu — UI 視覺重設計 + Theme 切換

## 目標

為現有 `menu` TUI 加入：

1. **全新視覺框架**：分割面板佈局、脈動 glow 邊框動畫、雙色游標色條
2. **5 套色系 Theme**：紫青、青紫、琥珀金、電光綠、玫瑰薄荷
3. **Theme 切換功能**：TUI 內按 `T` 鍵跳出 picker，選完即時生效並寫回 config

## 不在範圍

- 主題自訂（使用者無法在 config 定義自訂色彩）
- 動態顏色插值（非平滑漸變，只做兩色交替）
- 深色/淺色自動偵測（只有深色背景主題）

---

## 架構

### 新增 / 修改的模組

```
internal/style/
  theme.go          # Theme struct + 5 個預定義主題 + 全域 Current
  style.go          # 所有樣式改用 Current.XXX 動態產生（函式取代變數）

internal/model/
  theme_picker.go   # ThemePicker view：列出主題 + 選取套用
  app.go            # 加入 glowPhase、windowSize、T 鍵處理、glow border 渲染
  messages.go       # 新增 ThemeChangedMsg、GlowTickMsg

internal/config/
  config.go         # Config 加入 Theme string 欄位
  write.go          # 新增 WriteTheme(path, theme string) error
```

### 資料流

```
T 鍵按下
  └─► App.Update → pushView{ ThemePickerView }

ThemePickerView Enter
  └─► ThemeChangedMsg{ ThemeName }
        └─► App.Update
              ├─ style.ApplyTheme(name)   // 更新全域 Current
              ├─ config.WriteTheme(path, name)  // 寫回 yaml
              └─ popView{}

tea.Tick(600ms)
  └─► GlowTickMsg
        └─► App.Update → glowPhase = !glowPhase → 重繪邊框色
```

---

## Theme 系統

### Theme struct

```go
type Theme struct {
    Name       string
    Primary    lipgloss.Color  // 主 accent、游標、active 文字
    Secondary  lipgloss.Color  // 次 accent、glow 交替色、⏎ 按鍵提示
    Background lipgloss.Color  // 終端背景色
    Surface    lipgloss.Color  // active 列背景、preview panel 背景
    Dim        lipgloss.Color  // 非 active 文字、分隔線
    Text       lipgloss.Color  // 一般文字
}
```

### 5 套預定義主題

| 名稱 | Primary | Secondary | 背景 |
|------|---------|-----------|------|
| `purple-cyan` | #b44fff | #00d4ff | #0a0a12 |
| `cyan-purple` | #00d4ff | #b44fff | #080c14 |
| `amber`       | #ff9500 | #ffcc00 | #0c0900 |
| `green`       | #00ff88 | #00ffcc | #030d08 |
| `rose-mint`   | #ff4488 | #44eebb | #100810 |

### 全域 Current + ApplyTheme

`style` 套件維護 `var Current Theme`，`ApplyTheme(name string)` 查表更新。所有樣式函式（`TitleStyle()`、`CursorStyle()` 等）從 `Current` 讀色，確保即時生效。

---

## 視覺佈局

### MenuList（重設計）

```
╔══ glow border (脈動：Primary ↔ Secondary) ══╗
║ ⬡ MY TOOLBOX           breadcrumb: root › Docker ║
║ ─────────────────────────────────────────── ║
║ ▸ 列出所有容器          │ PREVIEW              ║
║   看 container log      │ docker ps -a         ║
║   進入容器 shell        │ ⏎ 直接執行           ║
║ ─────────────────────────────────────────── ║
║ ↑↓ nav · ⏎ run · / filter · T theme · q quit║
╚════════════════════════════════════════════╝
```

- **左欄**：項目名稱（active 帶左側色條 + 背景漸層）
- **右欄**：指令預覽面板（固定寬 28 字元）；顯示 `PREVIEW` 標題 + 渲染前指令 + 執行提示
- **glow border**：使用 `tea.WindowSizeMsg` 取得終端尺寸，用 lipgloss Border 渲染外框；`GlowTickMsg` 每 600ms 交替 Primary/Secondary 邊框色
- **breadcrumb**：維持現有 App.View() 的麵包屑邏輯，移入 border 內部

### ThemePicker view

```
╔══ glow border ══════════════════════════╗
║ ⬡ MY TOOLBOX      breadcrumb: THEME     ║
║ ─────────────────────────────────────── ║
║ 選擇色系 · 即時預覽 · 自動寫入 config   ║
║                                         ║
║ ▸ ●● 紫 ↔ 青                  [當前]   ║
║   ●● 青 ↔ 紫                           ║
║   ●● 琥珀金                            ║
║   ●● 電光綠                            ║
║   ●● 玫瑰 ↔ 薄荷                       ║
║ ─────────────────────────────────────── ║
║ ↑↓ 移動 · ⏎ 套用+寫入 · Esc 取消       ║
╚═════════════════════════════════════════╝
```

- `●●` 為兩個 Unicode 實心圓（`●`），以 Primary / Secondary ANSI 前景色渲染，作為色票
- `[當前]` 標籤標示目前套用的主題
- `ThemePickerView` 建立時記錄 `originalTheme = Current.Name`
- 游標移動時即時呼叫 `ApplyTheme(hoveredTheme)`（不寫入 config）
- `Esc` → `ApplyTheme(originalTheme)` 還原 + `popView{}`
- `⏎` → `ApplyTheme(selectedTheme)` + `WriteTheme` + `popView{}`

### Form / Confirm

沿用現有佈局，只更新色彩來源改為 `Current` theme。

---

## Config 異動

### menu.yaml 新增欄位

```yaml
theme: purple-cyan   # 可選；預設 purple-cyan；不填等同預設
```

合法值：`purple-cyan` | `cyan-purple` | `amber` | `green` | `rose-mint`  
非法值：載入時印警告並降回 `purple-cyan`，不中止啟動。

### WriteTheme

```go
// WriteTheme 只更新 yaml 的 theme 欄位，不動其他內容。
// 實作：讀取原始 bytes → 正規表示式替換 `^theme:.*` 或附加至末尾。
func WriteTheme(path, theme string) error
```

讀寫失敗（權限問題等）：印 stderr 警告，不中止程式，theme 變更在當次 session 仍生效。

---

## 鍵位新增

| 按鍵 | 位置 | 行為 |
|------|------|------|
| `T` | MenuList（filter 空時） | push ThemePickerView |
| `T` | ThemePicker | 無作用（避免誤觸） |
| `T` | Form / Confirm | 無作用 |

`T` 只在 filter 為空時觸發，避免打字過濾時攔截。

---

## Glow 動畫實作

```go
// GlowTickMsg 由 App.Init() 啟動
func glowTick() tea.Cmd {
    return tea.Tick(600*time.Millisecond, func(t time.Time) tea.Msg {
        return GlowTickMsg{}
    })
}
```

`App` 持有 `glowPhase bool`，每次 `GlowTickMsg` 翻轉；`App.View()` 根據 phase 選 Primary/Secondary 作為 lipgloss Border 前景色，並 re-issue `glowTick()`。

邊框使用 `lipgloss.RoundedBorder()`，寬度 = `windowWidth`，高度自動。

---

## 錯誤處理

| 情境 | 行為 |
|------|------|
| `WriteTheme` 失敗 | stderr 警告一行，theme 當次 session 生效 |
| config `theme` 值非法 | stderr 警告，降回 `purple-cyan` |
| 終端太窄（< 60 字元）| 右側 preview panel 隱藏，只顯示左欄 |

---

## 測試策略

### 單元測試

- `style/theme_test.go`：`ApplyTheme` 合法/非法名稱，`Current` 確實更新
- `config/write_test.go`：`WriteTheme` 覆寫已有欄位、附加無欄位檔案、路徑不存在回傳 error
- `model/theme_picker_test.go`：上下鍵游標、Enter 發出 `ThemeChangedMsg`、Esc 發出 `PopViewMsg`

### 整合測試（現有 e2e_test.go 擴充）

- 按 `T` 鍵 → 確認 stack 頂端為 `ThemePickerView`
- Enter 選主題 → 確認 `Current.Name` 更新

### 刻意不測

- 實際 glow 動畫視覺效果（ANSI 太難斷言）
- `WriteTheme` 的檔案系統副作用（e2e 不需要）
