# menu-tui

以 YAML 定義的終端指令啟動器。支援巢狀選單、模糊搜尋、placeholder 表單、confirm 確認，以及即時主題切換。

## 功能

- **巢狀選單**：最多 3 層，Group / Item 自由組合
- **Fuzzy 過濾**：打字即時篩選，不需按任何快捷鍵
- **表單變數**：`{{var}}` 佔位符，執行前跳出 input / select 表單填入
- **Confirm**：高風險指令加 `confirm: true`，執行前跳 y/N 確認
- **主題切換**：5 套內建配色，`T` 鍵開啟 ThemePicker 即時預覽
- **安全執行**：`cmd` 為陣列時走 argv，不過 shell；`shell: true` 才走 `bash -c`

## 安裝

```bash
go install github.com/danielhuang/menu/cmd/menu@latest
```

或從原始碼建置：

```bash
git clone https://github.com/nodoubt0322/menu-tui.git
cd menu-tui
go build -o menu ./cmd/menu
```

## 使用方式

將設定放到預設路徑：

```
$XDG_CONFIG_HOME/menu/menu.yaml
~/.config/menu/menu.yaml
```

或手動指定：

```bash
menu --config /path/to/menu.yaml
```

## 設定範例

```yaml
title: "My Toolbox"
theme: "purple-cyan"   # 選填，見 Themes 章節

items:
  - name: "Docker"
    desc: "常用 Docker 指令"
    items:
      - name: "列出所有容器"
        cmd: ["docker", "ps", "-a"]

      - name: "看 container log"
        cmd: ["docker", "logs", "-f", "{{container}}"]
        vars:
          - name: container
            prompt: "Container name or id"
            type: input

      - name: "進入容器 shell"
        cmd: ["docker", "exec", "-it", "{{container}}", "{{shell}}"]
        vars:
          - name: container
            prompt: "Container"
            type: input
          - name: shell
            prompt: "Shell"
            type: select
            options: ["bash", "sh", "zsh"]
            default: "bash"

  - name: "系統"
    items:
      - name: "重啟 Nginx"
        cmd: "sudo systemctl restart nginx"
        confirm: true          # 執行前跳 y/N

      - name: "查 disk 使用量"
        cmd: "du -sh * | sort -h"
        shell: true            # 走 bash -c
        cwd: "~"
```

## Config 欄位說明

| 欄位 | 型別 | 說明 |
|------|------|------|
| `title` | string | 視窗標題（選填） |
| `theme` | string | 主題名稱（選填） |
| `items` | list | 選單項目清單 |
| `items[].name` | string | 顯示名稱（必填） |
| `items[].desc` | string | 第二行說明文字（選填） |
| `items[].cmd` | string \| list | 要執行的指令 |
| `items[].shell` | bool | `true` → `bash -c`（預設 false） |
| `items[].cwd` | string | 執行目錄，支援 `~` 展開 |
| `items[].confirm` | bool | 執行前跳 y/N 確認 |
| `items[].vars` | list | 表單變數，詳見下方 |
| `items[].items` | list | 子選單（巢狀，最多 3 層） |

### vars 欄位

| 欄位 | 說明 |
|------|------|
| `name` | 對應 `{{name}}` 佔位符 |
| `prompt` | 表單提示文字 |
| `type` | `input`（自由輸入）或 `select`（下拉選單） |
| `default` | 預設值 |
| `options` | `select` 模式的選項清單 |

## 按鍵說明

| 按鍵 | 動作 |
|------|------|
| `↑` / `↓` 或 `k` / `j` | 移動選項 |
| 打字 | Fuzzy 過濾 |
| `Enter` | 選取 / 進入子選單 |
| `←` / `Esc` | 返回（有過濾時先清除過濾） |
| `T` | 開啟 ThemePicker |
| `q` / `Ctrl-C` | 離開 |

## 主題

內建 5 套主題，可在 config 的 `theme` 欄位設定，或按 `T` 鍵在 ThemePicker 即時預覽切換：

| 主題名稱 | 風格 |
|----------|------|
| `purple-cyan` | 紫 + 青（預設） |
| `cyan-purple` | 青 + 紫 |
| `amber` | 琥珀橘 |
| `green` | 駭客綠 |
| `rose-mint` | 玫瑰 + 薄荷 |

ThemePicker 中：`↑/↓` 即時預覽，`Enter` 確認並寫入設定檔，`Esc` 還原。

## 授權

MIT
