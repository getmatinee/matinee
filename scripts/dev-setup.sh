#!/usr/bin/env bash
# Copyright (C) 2024-2026 Swissmakers GmbH
# Author: Michael André Reber
# License: AGPL-3.0-or-later
# https://github.com/getmatinee/matinee
#
# Clones the Matinee component repositories into their workspace paths. MATINEE_GIT_BASE points it at another forge

set -euo pipefail

cd "$(dirname "$0")/.."

BASE="${MATINEE_GIT_BASE:-https://github.com/getmatinee}"

clone() {
    if [ -d "$2/.git" ]; then
        echo "$2: already cloned"
    elif [ -d "$2" ] && [ -n "$(ls -A "$2")" ]; then
        echo "$2: exists and is not a clone, skipped"
    else
        git clone "$BASE/$1.git" "$2"
    fi
}

clone matinee-server matinee-server
clone matinee-web matinee-web
clone matinee-translations matinee-translations
clone matinee-ffmpeg matinee-ffmpeg
clone matinee-container matinee-container
clone matinee-rpm _dev/matinee-rpm
clone matinee-deb _dev/matinee-deb
clone matinee-win _dev/matinee-win
clone matinee-clients _dev/matinee-clients
clone matinee-mobile _dev/matinee-mobile
clone matinee-tv _dev/matinee-tv
clone matinee-plugins _dev/matinee-plugins

echo "workspace ready"
