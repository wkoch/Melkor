---
title: trail check aponta conflitos por palavras comuns em prosa de docs
author: William
date: 2026-12-04
branch: codex/melkor-ci
cost: { minutes: 1, tokens: 77375 }
id: l-8cf85315
scope: repo
status: active
src: agent
touches:
  - ".github/actions/prepare-build/action.yml"
  - ".github/workflows/m0.yml"
  - ".github/workflows/pc.yml"
  - Makefile
  - README.md
  - apps/cmd/melkor-storage/main.go
  - apps/cmd/melkor-storage/nix.go
  - apps/cmd/melkor-storage/nix_test.go
  - apps/main.go
  - apps/nix.go
---

## Decided
Ao commitar a integração Nix, tratei os 20 alertas de `trail check` como falsos positivos. Eles cruzam palavras comuns em português ("para que", "que melkor teste", "arquivo com") com trechos de aprendizados antigos, sem relação com o comportamento que o commit reintroduz. Justifiquei isso na mensagem do commit e não alterei o texto da documentação.

## Tried and ruled out
Não reescrevi os trechos de README e docs só para silenciar o alerta. Isso mexeria em prosa correta para satisfazer um match lexical.

## Watch out
Antes de aceitar um alerta, leia o trecho apontado e o aprendizado citado. Se o match for só de palavras comuns, registre a justificativa no commit. In the code: README.md:60, docs/ARQUITETURA.md:16,124,142, docs/MARCOS.md:145 (apontados por `trail check` no commit 3dd2a5f).
