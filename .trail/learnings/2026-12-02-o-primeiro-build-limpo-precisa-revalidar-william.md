---
title: O primeiro build limpo precisa revalidar os pacotes fixados do Desktop
author: William
date: 2026-12-02
branch: codex/melkor-ci
id: l-3e463340
scope: repo
status: active
src: agent
touches:
  - ".github/workflows/m0.yml"
  - ".github/workflows/pc.yml"
  - README.md
  - apps/firefox_test.go
  - docs/ARQUITETURA.md
  - docs/TESTES.md
  - apps/desktop/alpine-3.24.lock
  - apps/desktop/alpine-3.24-sdk.lock
  - scripts/pc-desktop-layer.py
---

## Decided
Confira as URLs dos locks do Desktop ao testar a CI em um runner sem cache. Quando o mirror retira um APK, atualize a versão e o SHA-256 das entradas afetadas em ambos os locks e teste a imagem candidata. O apk ainda verifica o pacote na imagem Alpine fixada.

## Tried and ruled out
O cache local permitia montar o Desktop enquanto o runner limpo falhava no primeiro APK ausente. Alterar a política de hashes ou resolver dependências no build tornaria a candidata dependente do estado do mirror e esconderia a regressão.

## Watch out
O cache do Actions é descartável. Um acerto de cache demonstra reaproveitamento, enquanto uma execução fria demonstra disponibilidade das entradas. In the code: apps/desktop/alpine-3.24.lock, apps/desktop/alpine-3.24-sdk.lock e scripts/pc-desktop-layer.py. Na primeira execução fria o mirror respondeu 404 para 13 nomes fixados.
