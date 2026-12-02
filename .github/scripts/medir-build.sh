#!/usr/bin/env bash
set -euo pipefail

saida=$1
shift
pasta=$(dirname -- "$saida")
mkdir -p -- "$pasta"
{
    printf 'segundos,bytes_livres\n'
    printf '%s,%s\n' "$SECONDS" "$(df --output=avail -B1 "$pasta" | awk 'NR == 2 {print $1}')"
} > "$saida"

amostrar() {
    printf '%s,%s\n' "$SECONDS" "$(df --output=avail -B1 "$pasta" | awk 'NR == 2 {print $1}')" >> "$saida"
}
while sleep 5; do amostrar; done &
medidor=$!
encerrar() {
    kill "$medidor" 2>/dev/null || true
    wait "$medidor" 2>/dev/null || true
    amostrar
    if [[ -n ${GITHUB_STEP_SUMMARY:-} ]]; then
        awk -F, -v etapa="$(basename -- "$saida" .csv)" '
            NR == 2 { inicial = minimo = $2 }
            NR >= 2 && $2 < minimo { minimo = $2 }
            END {
                printf "- %s em %d s. Menor espaço livre amostrado de %.2f GiB, %.2f GiB abaixo da leitura inicial.\n",
                    etapa, $1, minimo / 1073741824, (inicial - minimo) / 1073741824
            }
        ' "$saida" >> "$GITHUB_STEP_SUMMARY"
    fi
}
trap encerrar EXIT
"$@"
