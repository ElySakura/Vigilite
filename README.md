# Vigilite

Vigilite (ヴィジライト) は、VPS 上で常駐する Go 製の軽量リソース監視デーモンです。CPU、メモリ、ディスク使用率、指定プロセスの死活を定期監視し、異常時に Discord または Slack の Webhook へ通知します。

## Features

- CPU、メモリ、ディスク使用率の閾値監視
- `java`、`mysqld` など任意のプロセス名の死活監視
- Discord Embed 通知
- Slack Incoming Webhook 通知
- 同一アラートごとのクールダウン制御
- `systemd` による常駐運用を想定

## Requirements

- Go 1.22 以降
- Linux
- Discord Webhook URL または Slack Incoming Webhook URL

## Build

```bash
go mod tidy
go build -o vigilite ./cmd/vigilite
```

## Configuration

`config.example.json` を `config.json` にコピーし、ビルド後の `vigilite` バイナリと同じディレクトリに配置します。

```json
{
  "check_interval_seconds": 60,
  "cooldown_minutes": 15,
  "disk_mount_point": "/",
  "thresholds": {
    "cpu_percent": 90,
    "memory_percent": 85,
    "disk_percent": 90
  },
  "monitor_processes": ["java", "mysqld"],
  "notifier": {
    "type": "discord",
    "webhook_url": "https://discord.com/api/webhooks/..."
  }
}
```

Slack に送る場合は `notifier.type` を `slack` に変更します。

```json
{
  "notifier": {
    "type": "slack",
    "webhook_url": "https://hooks.slack.com/services/..."
  }
}
```

古い形式の `discord_webhook_url` も Discord 通知として読み込めます。

## Run

```bash
./vigilite
```

任意の設定ファイルを指定する場合:

```bash
./vigilite -config /etc/vigilite/config.json
```

1 回だけ監視して終了する場合:

```bash
./vigilite -config ./config.json -once
```

## systemd

配置例:

```bash
sudo install -m 0755 vigilite /opt/vigilite/vigilite
sudo install -m 0600 config.json /opt/vigilite/config.json
```

`/etc/systemd/system/vigilite.service`:

```ini
[Unit]
Description=Vigilite lightweight VPS monitor
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/opt/vigilite/vigilite
WorkingDirectory=/opt/vigilite
Restart=always
RestartSec=5
User=nobody
Group=nogroup

[Install]
WantedBy=multi-user.target
```

起動:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now vigilite
sudo systemctl status vigilite
```
