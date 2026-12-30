#!/bin/bash
# Base firewall: all incoming traffic blocked except SSH, HTTP and HTTPS.
# IMPORTANT: open SSH BEFORE enabling ufw or access is lost.
set -euo pipefail

ufw default deny incoming
ufw default allow outgoing

ufw allow 22/tcp  comment 'SSH'
ufw allow 80/tcp  comment 'HTTP'
ufw allow 443/tcp comment 'HTTPS'

ufw --force enable
ufw status verbose
