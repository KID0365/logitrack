#!/usr/bin/env bash
# Per-boot runtime reconciliation for LogiTrack Cloud Agents.
# Starts MySQL and ensures the application database/user exist, then returns.
set -euo pipefail

# Start MySQL (idempotent: service start is a no-op if already running).
sudo service mysql start
for _ in $(seq 1 30); do
  if sudo mysqladmin ping --silent 2>/dev/null; then
    break
  fi
  sleep 1
done

# Ensure the database and user exist (covers a fresh data directory).
sudo mysql <<'SQL'
CREATE DATABASE IF NOT EXISTS logitrack CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'logitrack'@'%' IDENTIFIED WITH mysql_native_password BY 'logitrack';
GRANT ALL PRIVILEGES ON logitrack.* TO 'logitrack'@'%';
FLUSH PRIVILEGES;
SQL

# Ensure the local dev env file exists for this boot.
if [ ! -f .env ]; then
  cat > .env <<'ENV'
DB_USER=logitrack
DB_PASSWORD=logitrack
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=logitrack
SERVER_PORT=8080
ENV
fi
