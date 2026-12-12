#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

revision=ff5aeb9e45e362e8d6bb1199aa82406285dd2a18
if [ ! -d ooz-zao ]; then
    git clone https://github.com/zao/ooz.git ooz-zao
fi
if [ ! -d ooz-zao/.git ]; then
    echo "ooz-zao exists but is not a Git checkout." >&2
    exit 1
fi
git -C ooz-zao fetch origin "$revision"
git -C ooz-zao checkout --detach "$revision"
git -C ooz-zao submodule update --init --recursive
bash build.sh
cp nanachi_ooz.dll ../../nanachi_ooz.dll
echo "Codec installed at the project root."
