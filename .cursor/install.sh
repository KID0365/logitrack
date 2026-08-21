#!/usr/bin/env bash
# Idempotent repository bootstrap for LogiTrack Cloud Agents.
# Runs once when the environment build snapshot is created (after checkout).
set -euo pipefail

export DEBIAN_FRONTEND=noninteractive

# MySQL 8.0 server is a stable system dependency; install it if missing.
if ! command -v mysqld >/dev/null 2>&1; then
  sudo apt-get update -y
  sudo apt-get install -y mysql-server-8.0
fi

# Bring MySQL up so the application database and user can be provisioned.
sudo service mysql start
for _ in $(seq 1 30); do
  if sudo mysqladmin ping --silent 2>/dev/null; then
    break
  fi
  sleep 1
done

# Provision the application database and dedicated dev user (idempotent).
sudo mysql <<'SQL'
CREATE DATABASE IF NOT EXISTS logitrack CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'logitrack'@'%' IDENTIFIED WITH mysql_native_password BY 'logitrack';
GRANT ALL PRIVILEGES ON logitrack.* TO 'logitrack'@'%';
FLUSH PRIVILEGES;
SQL

# Local development env file (gitignored). Only created if absent.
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

# Fetch dependencies and verify the whole module compiles.
# GOTOOLCHAIN=auto downloads the Go version pinned in go.mod when needed.
# Building ./... checks every package without leaving binaries in the tree.
go mod download
go build ./...
