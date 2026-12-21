#!/bin/sh
# Общий пароль команды для панели: создаём htpasswd из переменных окружения при старте контейнера.
set -eu
if [ -z "${PANEL_PASSWORD:-}" ]; then
  echo "10-htpasswd.sh: PANEL_PASSWORD не задан — панель без пароля не запускаем" >&2
  exit 1
fi
printf '%s:%s\n' "${PANEL_USER:-team}" "$(printf %s "$PANEL_PASSWORD" | mkpasswd -m sha512 -P 0)" > /etc/nginx/.htpasswd
chmod 644 /etc/nginx/.htpasswd
