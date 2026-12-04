---
title: MARCOS.md guarda só o estado por marco; o detalhe das validações fica no histórico Git
author: William
date: 2026-12-04
branch: codex/limpeza-projeto
cost: { minutes: 5, tokens: 173049 }
id: l-4a8359ae
scope: repo
status: active
src: agent
touches:
  - README.md
  - catalogo/README.md
  - docs/ARQUITETURA.md
  - docs/INSTALACAO.md
  - docs/MARCOS.md
  - docs/TESTES.md
  - AGENTS.md
---

## Decided
Em docs/MARCOS.md, cada marco aparece como um resumo: entrega, o que foi demonstrado e o que falta. Os comandos e logs de cada validação saem do arquivo e permanecem no histórico Git até o commit 97a98cf. Os procedimentos vigentes ficam em docs/TESTES.md.

## Tried and ruled out
Manter o registro completo de comandos e SHA-256 em MARCOS.md deixou o arquivo com 57 KB, com cada marco repetindo tabelas de execuções já superadas. Isso dificultava achar o estado atual.

## Watch out
AGENTS.md pede que o documento de marcos registre comandos e evidências. O resumo atual contraria essa leitura, então quem for ampliar o arquivo deve decidir antes se a evidência volta ao arquivo ou fica em releases e execuções do Actions. In the code: docs/MARCOS.md, docs/TESTES.md, AGENTS.md (seção Para concluir).
