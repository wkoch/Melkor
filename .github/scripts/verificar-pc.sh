#!/usr/bin/env bash
set -euo pipefail

saida=$1
revisao=$2
chaves=core/board/pc/keys
(
    cd "$saida/build/images"
    sha256sum -c ../../SHA256SUMS
)
extrair() {
    "$saida/build/host/bin/unsquashfs" -cat "$saida/build/images/rootfs.squashfs" "$1"
}
cmp "$chaves/channel.pem" <(extrair etc/melkor-update/channel.pem)
cmp <(sed -n '/^-----BEGIN CERTIFICATE-----$/,/^-----END CERTIFICATE-----$/p' "$chaves/rauc.pem") \
    <(extrair etc/rauc/keyring.pem)
[[ $(extrair etc/melkor-update/revision) == "$revisao" ]]
git rev-parse HEAD > "$saida/COMMIT"
