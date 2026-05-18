# menu — TUI 指令啟動器設計

## 目標

提供一個 Go 寫的單一 binary `menu`，使用者在終端執行後跳出互動式清單。清單由外部 YAML config 定義，可巢狀（最多 3 層），每項顯示文字描述與灰底的對應 linux 指令預覽。選中葉節點後若該指令含 `{{var}}` placeholder，跳 form 收集變數，最後直接在當前 terminal 執行該指令並退回 shell。

## 不在範圍

- 環境變數插值（`{{$HOME}}`）
- 執行歷史紀錄、log 檔、收藏排序
- 視覺快照測試
- 自訂主題（lipgloss 樣式集中但不開放使用者覆寫）
- 發佈流程、套件管理（先做最小可用品）

## 架構

Go 單一 binary，分層 Model 路線（bubbletea + lipgloss）。

```
cmd/menu/main.go            # 進入點，flag 處理 --config 等
internal/config             # YAML 載入、驗證、樹狀建構
  config.go                 # Item / Group / Placeholder struct + Decode
  validate.go               # 深度檢查（≤3 層）、placeholder 語法檢查
internal/model              # bubbletea Model 們
  app.go                    # 主 Model：管 view 堆疊，路由 msg
  menulist.go               # 單層 list view（含 fzf 過濾）sub-model
  form.go                   # placeholder 收集 sub-model
  confirm.go                # y/N 確認 sub-model
internal/runner             # 把選定 Item + 填好的變數 → exec.Cmd
  render.go                 # 字串插值 {{var}} → 實際值
  exec.go                   # 透過 tea.ExecProcess 跑指令並傳回 exit code
internal/style              # lipgloss 風格集中放（colors、灰底等）
go.mod
```

預設執行模式為「參數陣列（安全）」；個別 entry 可標 `shell: true` 改用 `bash -c`。

## Config schema（YAML）

config 解析順序：`--config` flag → `$XDG_CONFIG_HOME/menu/menu.yaml` → `~/.config/menu/menu.yaml`。

```yaml
title: "My Toolbox"             # 可選
items:
  - name: "Docker"              # 顯示在 list
    desc: "Docker 常用指令"      # 可選副標
    items:                      # 有 items → 是 group；最深再 1 層
      - name: "列出所有容器"
        cmd: ["docker", "ps", "-a"]
      - name: "看某個 container 的 log"
        cmd: ["docker", "logs", "-f", "{{container}}"]
        vars:
          - name: container
            prompt: "Container name or id"
            type: input
            default: ""
      - name: "進入容器 shell"
        cmd: ["docker", "exec", "-it", "{{container}}", "{{shell}}"]
        cwd: "~/work"
        vars:
          - name: container
            prompt: "Container"
            type: input
          - name: shell
            prompt: "Shell"
            type: select
            options: ["bash", "sh", "zsh"]
            default: "bash"

  - name: "重啟 Nginx"
    cmd: "sudo systemctl restart nginx"
    confirm: true

  - name: "查 disk 使用量（管線）"
    cmd: "du -sh * | sort -h"
    shell: true
```

### 規則

- `items` 與 `cmd` 互斥：有 `items` 就是 group，有 `cmd` 就是 leaf。
- `cmd` 可為 `[]string`（argv，安全）或 `string`：
  - `shell: false`（預設）：用 shellwords 切字串
  - `shell: true`：整段交給 `bash -c`
- `cwd`：可選，支援 `~` 與 `~user` 展開；不存在時執行期報錯。
- `vars[]`：順序即 form 詢問順序；`type` 為 `input` 或 `select`；`select` 必須有 `options`，`default` 若指定需在 `options` 內。
- `confirm: true`：執行前跳 y/N 確認頁，顯示渲染後的指令。
- 載入期一次列出所有錯誤（不修一個炸一個）後 `exit 2`。

## UI 與操作

```
┌─ My Toolbox › Docker ─────────────────────────────────────────────────┐
│ Filter: log_                                                          │
│                                                                       │
│ ▸ 看某個 container 的 log         │ docker logs -f {{container}}      │
│   進入容器 shell                  │ docker exec -it {{c}} {{shell}}   │
│   列出所有容器                    │ docker ps -a                      │
│                                                                       │
│ ↑↓ 移動  ⏎ 選取  ← 返回  / 搜尋  q 離開                                │
└───────────────────────────────────────────────────────────────────────┘
```

- 左欄：`name`（粗體）+ 第二行 `desc`（dim）
- 右欄：灰底（`Background(lipgloss.Color("236"))`）顯示渲染前的 `cmd` 預覽，保留 `{{var}}` 樣式
- breadcrumb：`title › 上層 › 當前層`
- 過濾：直接打字或按 `/` 進入過濾，fuzzy match（`sahilm/fuzzy`），高亮命中字元
- 鍵位：`↑/↓` `j/k`、`Enter` 進入、`←/h/Esc` 返回、`q/Ctrl-C` 離開。不做數字快捷以免與「打字即過濾」衝突

選 leaf 且有 `vars` → 切 form view：

```
┌─ 看某個 container 的 log ─────────────────────────────────────────────┐
│ docker logs -f {{container}}                                          │
│                                                                       │
│ Container name or id                                                  │
│ > my-app_                                                             │
│                                                                       │
│ Shell                                                                 │
│   ( ) bash    ( ) sh    (•) zsh                                       │
│                                                                       │
│ ⏎ 下一個 / 執行   Esc 取消                                             │
└───────────────────────────────────────────────────────────────────────┘
```

- `type: input` → textinput；`type: select` → 單選 radio（左右鍵切）
- 最後一格 Enter 觸發執行；`confirm: true` 時先過 confirmView
- 執行透過 `tea.ExecProcess`，bubbletea 暫時讓出 tty 給子程序

## 狀態機與資料流

主 Model `App` 持 view 堆疊 `stack []view`：

```go
type view interface {
    tea.Model
    Title() string
}
```

`App.Update` 路由：

```
key msg ─► stack[top].Update
            ├─ popView{}        → stack = stack[:len-1]；空了則 quit
            ├─ pushView{v}      → stack = append(stack, v)
            ├─ runCmdMsg{...}   → tea.ExecProcess + Quit
            └─ tea.Cmd          → 透傳
```

各 view 行為：

```
menuListView(node)
  Enter on group  ─► pushView{ menuListView(child) }
  Enter on leaf
     ├─ vars 空 & 無 confirm  ─► runCmdMsg{ leaf, {} }
     ├─ vars 空 & confirm     ─► pushView{ confirmView }
     └─ vars 非空              ─► pushView{ formView }
  Esc / ←        ─► popView{}

formView(leaf)
  收齊 vars
     ├─ leaf.confirm  ─► pushView{ confirmView{leaf, vars} }
     └─ 否            ─► runCmdMsg{ leaf, vars }
  Esc             ─► popView{}

confirmView(leaf, vars)
  y       ─► runCmdMsg{ leaf, vars }
  n / Esc ─► popView{}
```

`runCmdMsg` 由 `App.Update` 接住 → `runner.Render` → `tea.ExecProcess(cmd, …)` → 收到 `execDoneMsg` 後 `tea.Quit`，main.go 以子程序 exit code 結束。

不變量：

- 堆疊底永遠是最上層 menuListView
- `runCmdMsg` 一旦發出，後續 view 不再處理輸入
- form 沒填完前不送 `runCmdMsg`

## 錯誤處理

### A. 啟動期（載入 config）

- config 路徑都沒中 → 印 usage + 範例 yaml 路徑，`exit 2`
- YAML 解析錯 → 印行號與上下文，`exit 2`
- 語意錯（`items`/`cmd` 同存、深度 >3、`{{var}}` 未宣告、`select` 缺 `options` 等）→ 一次列出所有錯誤後 `exit 2`
- 進入 TUI 前不開 alternate screen，早期錯誤訊息留得住

### B. TUI 互動期

- `defer recover` 把 bubbletea/renderer panic 轉 stderr + `exit 1`，避免 terminal 卡 raw mode
- Ctrl-C → 標準 `tea.Quit`，`exit 130`

### C. 執行期

- `tea.ExecProcess` 還原 tty；子程序 stdout/stderr 不攔
- 子程序非零退出 → 原樣傳遞 exit code
- `exec.LookPath` 失敗 → `menu: <cmd>: command not found` + `exit 127`
- `cwd` 不存在 → 印錯誤 + `exit 1`，不嘗試建目錄
- `shell: true` 模式下 `bash` 不在 PATH → 同上 127

### 刻意不做

- 不攔截子程序 stderr 重排版（會壞顏色、進度條）
- 不做執行 timeout
- 不寫 log 檔；debug 走 `MENU_DEBUG=1` → stderr

## 測試策略

比例約 70 / 25 / 5。

### A. 單元測試

- `internal/config`：合法 YAML 結構、各類非法 config 錯誤訊息（table-driven）、config 路徑解析順序（`t.Setenv` + 暫存目錄）
- `internal/runner/render`：`{{var}}` 在 argv token 內插值、`cwd` 的 `~` 展開、argv 模式不受 shell 元字元影響、`shell: true` 產生 `bash -c <string>`
- `internal/model` 各 sub-model：餵 `tea.KeyMsg` 進 `Update`，斷言回傳 cmd / 狀態
  - menulist：fuzzy filter 結果、上下鍵游標邊界、Enter 在 group/leaf 回傳的 msg 型別
  - form：input/select 切換、最後一格觸發 runCmdMsg、Esc 回傳 popView

### B. 整合測試

- 用 `teatest`（`github.com/charmbracelet/x/exp/teatest`）餵按鍵序列，斷言：
  - 多層 submenu 進入 / 返回路徑
  - 過濾 + 選 leaf + 填 form + 觸發 runCmdMsg 內容正確
  - confirm 流程：y 觸發、n 取消
- `runner.Exec` 抽介面 `Executor`，整合測試用 fake 紀錄參數

### C. E2E 煙霧測試

- 提供 `examples/menu.yaml`
- CI 用 `expect` 或 `go test + pty` 跑「選 echo hello → 看到 hello」確認 ExecProcess 鏈路
- 不追求覆蓋率，純防 regression

### 刻意不做

- 不做視覺快照測（ANSI 噪音大）
- 不測 bubbletea 自身

### CI

`go test ./... -race` + `golangci-lint run`。
