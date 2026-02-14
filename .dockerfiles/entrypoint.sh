#!/bin/sh

printf "Configuring tube ..."
[ -z "${DATA}" ] && DATA="/data"

export DATA

RUN_UID="${PUID:-1000}"
RUN_GID="${PGID:-1000}"

printf "Switching UID=%s and GID=%s\n" "${RUN_UID}" "${RUN_GID}"

# Fix ownership of /data directory before switching users
# This ensures the target user can write to the mounted volume
chown -R "${RUN_UID}:${RUN_GID}" "${DATA}"

exec su-exec "${RUN_UID}:${RUN_GID}" "$@"
