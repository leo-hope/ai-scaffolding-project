#!/usr/bin/env bash
set -euo pipefail

if [[ -f .env.local ]]; then
  echo ".env.local already exists; refusing to overwrite local credentials." >&2
  exit 1
fi

if ! command -v brew >/dev/null 2>&1; then
  echo "Homebrew is required to install mysql@8.4." >&2
  exit 1
fi

brew list --versions mysql@8.4 >/dev/null 2>&1 || brew install mysql@8.4
brew services start mysql@8.4

mysql_bin="$(brew --prefix mysql@8.4)/bin/mysql"
mysql_exec() {
  MYSQL_PWD="${MYSQL_ROOT_PASSWORD:-}" "$mysql_bin" -uroot "$@"
}

for _ in $(seq 1 30); do
  if mysql_exec -e "SELECT 1" >/dev/null 2>&1; then
    break
  fi
  sleep 1
done
if ! mysql_exec -e "SELECT 1" >/dev/null 2>&1; then
  echo "MySQL did not become ready. Set MYSQL_ROOT_PASSWORD if the local root account requires one." >&2
  exit 1
fi

database="ai_scaffolding_project"
username="ai_scaffolding"
password="$(uuidgen | tr -d '-')$(uuidgen | tr -d '-')"

mysql_exec <<SQL
CREATE DATABASE IF NOT EXISTS \`$database\` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS '$username'@'localhost' IDENTIFIED BY '$password';
ALTER USER '$username'@'localhost' IDENTIFIED BY '$password';
GRANT ALL PRIVILEGES ON \`$database\`.* TO '$username'@'localhost';
FLUSH PRIVILEGES;
SQL

umask 077
cat > .env.local <<EOF
APP_ENV=local
HTTP_ADDR=:8080
MYSQL_DSN=$username:$password@tcp(127.0.0.1:3306)/$database?charset=utf8mb4&parseTime=true&loc=Local
DB_AUTO_MIGRATE=true
EOF

echo "MySQL is ready. Local credentials were written to .env.local."
echo "Run: go run ./cmd"
