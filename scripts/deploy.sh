#!/usr/bin/env bash
set -euo pipefail

# Déploiement VPS simple et sûr pour L'Assez (daemon Go + Astro 7 + La Planque).
# Ne touche jamais aux données (data/, .env, daemon/config/.secrets.yaml, site-settings.json).

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_DIR"

echo "==> 1/5 Sauvegarde SQLite avant déploiement"
if [[ -f "data/pipeline.db" ]]; then
  mkdir -p data/backups
  chmod 700 data/backups
  BACKUP_FILE="data/backups/pre-deploy-$(date +%Y%m%d-%H%M%S).db"
  if command -v sqlite3 >/dev/null 2>&1; then
    sqlite3 data/pipeline.db ".backup '$BACKUP_FILE'"
    chmod 600 "$BACKUP_FILE"
    echo "    Backup créé : $BACKUP_FILE"
  else
    cp -p data/pipeline.db "$BACKUP_FILE"
    echo "    Copie créée (sqlite3 absent) : $BACKUP_FILE"
  fi
else
  echo "    data/pipeline.db absent, étape ignorée."
fi

echo "==> 2/5 Mise à jour du code (main)"
git pull --ff-only origin main

echo "==> 3/5 Build du daemon Go"
(
  cd daemon
  go build -o ./bin/daemon.new ./cmd/daemon
  mv -f ./bin/daemon.new ./bin/daemon
)

echo "==> 4/5 Build Astro 7 & La Planque"
npm --prefix apps/web ci --no-audit --no-fund
npm --prefix apps/web run build
npm --prefix apps/planque ci --no-audit --no-fund
npm --prefix apps/planque run build

echo "==> 5/5 Redémarrage systemd & vérifications"
if command -v systemctl >/dev/null 2>&1; then
  sudo systemctl restart lassez-daemon lassez-web
  sleep 2
  systemctl is-active --quiet lassez-daemon && echo "    lassez-daemon: actif"
  systemctl is-active --quiet lassez-web && echo "    lassez-web: actif"
else
  echo "    systemctl non disponible : redémarrez les services manuellement."
fi

curl -fsS http://127.0.0.1:4406/api/healthz >/dev/null && echo "    healthz daemon: OK"
curl -fsS http://127.0.0.1:4321/ >/dev/null && echo "    front Astro: OK"

echo "Déploiement terminé."
