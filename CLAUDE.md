# CLAUDE.md

## 構成

- `backend/` — GoのAPIサーバー(Gin)。詳細は`backend/ARCHITECTURE.md`
- `frontend/` — Nuxtの検索画面
- `infra/` — Docker Compose(ローカル起動)、Terraform(AWS: common/individual分割)

## 実行環境

- Docker Compose(ローカル起動): Windowsにはdocker CLIがないため、WSL側で実行する(`wsl bash -lc "make up"`等)
- Terraform: Windows側でmise管理(`infra/.mise.toml`)。PowerShellからそのまま`terraform`を実行する

## 実行権限

`infra/`配下のTerraform(`plan`/`apply`/`force-unlock`含む)はstaging環境に対して、確認を取らず実行してよい。
(destroyや本番(prod)相当の環境は対象外。本番環境を追加する場合は別途確認する)
