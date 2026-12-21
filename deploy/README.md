# Déploiement VPS — L'Assez

Guide rapide pour installer puis mettre à jour la plateforme (`daemon` Go + `apps/web` Astro 7 + `apps/planque` Vue 3) sans jamais écraser les données réelles.

## 1. Première installation sur le VPS

1. Cloner le dépôt dans `/opt/lassez`.
2. Créer `/opt/lassez/.env` (jamais dans Git) avec au minimum :
   - `APP_ENV=production`
   - `DAEMON_API_TOKEN=<secret fort aléatoire>`
   - `CORS_ALLOWED_ORIGINS=https://studio.lassez.fr`
   - `LASSEZ_SETTINGS_URL=http://127.0.0.1:4406/api/site/settings`
   - `GEMINI_API_KEY_1..4` (ou ajoutées ensuite depuis La Planque)
   - `QOE_API_KEY`, `QOE_API_URL`, `DISCORD_WEBHOOK_URL`, clés X / Bluesky
3. Installer les services systemd et Nginx :
   ```bash
   sudo cp deploy/lassez-daemon.service deploy/lassez-web.service /etc/systemd/system/
   sudo systemctl daemon-reload
   sudo systemctl enable --now lassez-daemon lassez-web
   sudo cp deploy/nginx-lassez.conf /etc/nginx/sites-available/lassez
   sudo ln -s /etc/nginx/sites-available/lassez /etc/nginx/sites-enabled/lassez
   sudo mkdir -p /var/cache/nginx/lassez
   sudo nginx -t && sudo systemctl reload nginx
   ```
4. Ouvrir La Planque (`https://studio.lassez.fr/settings`), saisir `DAEMON_API_TOKEN` et compléter l’onglet **Mentions légales** (`Site public`).

## 2. Mettre à jour à chaque push sur `main`

```bash
cd /opt/lassez && ./scripts/deploy.sh
```

Le script sauvegarde `data/pipeline.db` dans `data/backups/`, met à jour le code, recompile `daemon`, `apps/web` et `apps/planque`, redémarre `systemd` et vérifie `:4406/api/healthz` + `:4321/`.

## 3. Ce qui n’est jamais écrasé par un déploiement

- `data/pipeline.db`, `data/backups/`, `data/elections/`
- `.env`
- `daemon/config/.secrets.yaml`
- `daemon/config/site-settings.json`

Pensez simplement à copier `data/backups/` hors du VPS périodiquement et à brancher un ping externe (UptimeRobot / Better Stack) sur `https://lassez.fr/`.
