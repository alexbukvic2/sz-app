#!/usr/bin/env bash
# Installs the VM settings from this folder: sudo ./deploy/host/install.sh
# Safe to run again; run it after every change to a file in deploy/host/.
set -euo pipefail
cd "$(dirname "$0")"

install -m 644 sshd.conf /etc/ssh/sshd_config.d/10-sz-app.conf
sshd -t
systemctl reload ssh

install -m 644 -D journald.conf /etc/systemd/journald.conf.d/sz-app.conf
systemctl restart systemd-journald

install -m 644 unattended-upgrades.conf /etc/apt/apt.conf.d/52sz-app
install -m 644 cron /etc/cron.d/sz-app

echo "host settings installed"
