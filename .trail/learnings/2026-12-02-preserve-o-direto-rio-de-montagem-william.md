---
title: Preserve o diretório de montagem ao extrair uma raiz OCI
author: William
date: 2026-12-02
branch: codex/melkor-ci
id: l-a75958cb
scope: repo
status: active
src: agent
touches:
  - ".github/workflows/pc.yml"
  - core/board/pc/post-build.sh
  - docs/MARCOS.md
  - docs/TESTES.md
  - tests/test_build_scripts.py
---

## Decided
Extraia a camada Chromium sem sobrescrever os metadados do diretório de montagem criado pelo pós-build. O diretório precisa continuar gravável para o processo de build limpar a árvore temporária depois de gerar o SquashFS.

## Tried and ruled out
O Buildroot gerou a imagem no runner Ubuntu, mas a limpeza falhou ao remover todas as entradas de primeiro nível do runtime Chromium. A reprodução com um tar que traz a raiz 0555 reproduziu o mesmo Permission denied. A opção --no-overwrite-dir preservou a permissão e permitiu a limpeza.

## Watch out
Um SquashFS escrito antes de um erro de pós-processamento não é evidência de build aprovado. O cache das camadas pode ser salvo após a montagem e a gravação dos hashes. As imagens continuam sujeitas ao teste de VM antes de virarem artefatos para assinatura. In the code: core/board/pc/post-build.sh, tests/test_build_scripts.py e .github/workflows/pc.yml.
