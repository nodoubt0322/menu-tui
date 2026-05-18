# menu

TUI 指令啟動器：以 YAML 定義巢狀清單，打字模糊過濾、灰底指令預覽、placeholder 表單，選中後在當前 terminal 執行該 linux 指令。

## Install

    go install github.com/danielhuang/menu/cmd/menu@latest

## Usage

把 config 放到 `$XDG_CONFIG_HOME/menu/menu.yaml` 或 `~/.config/menu/menu.yaml`，或用：

    menu --config /path/to/menu.yaml

範例見 `examples/menu.yaml`。

## Config

```yaml
title: "My Toolbox"
items:
  - name: "Docker"                # group
    items:
      - name: "List containers"
        cmd: ["docker", "ps"]     # argv 安全模式
      - name: "Logs"
        cmd: ["docker", "logs", "-f", "{{c}}"]
        vars:
          - name: c
            prompt: "Container"
            type: input
  - name: "Disk usage"
    cmd: "du -sh * | sort -h"     # 字串模式
    shell: true                    # 走 bash -c
    cwd: "~"
  - name: "Restart Nginx"
    cmd: "sudo systemctl restart nginx"
    confirm: true                  # y/N 確認
```

- 最多 3 層巢狀
- `cmd` 為陣列 → argv 安全模式；為字串 → shellwords 切；加 `shell: true` → `bash -c`
- `vars` 支援 `type: input` / `type: select`（含 `options`、`default`）
- `confirm: true` 執行前跳 y/N

## Keys

- `↑/↓` `j/k`：移動
- 打字：fuzzy 過濾
- `Enter`：選取 / 進入下一層
- `←` / `Esc`：返回（過濾有字時先清過濾）
- `q` / `Ctrl-C`：離開
