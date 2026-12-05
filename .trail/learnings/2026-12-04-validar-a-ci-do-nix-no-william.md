---
title: "Validar a CI do Nix no runner antes de declarar pronto, because local tests miss the daemon"
author: William
date: 2026-12-04
branch: codex/limpeza-projeto
cost: { minutes: 1, tokens: 1969 }
id: l-3ba8f6b4
scope: repo
status: active
src: agent
touches:
  - ".github/actions/prepare-build/action.yml"
  - ".github/workflows/m0.yml"
  - ".github/workflows/pc.yml"
---

## Decided
A integração de image-nix em workflows só foi considerada pronta depois de uma execução verde no GitHub Actions, because os testes locais de Go, Python e shell não cobrem o daemon Nix do runner.

## Tried and ruled out
Declarar a integração pronta depois de make test local deixou a CI quebrada em três jobs de boot, because o erro fails with Permission denied ao abrir o socket do daemon, que só aparece no runner.

## Watch out
Adicionar o usuário do runner a um grupo não vale no job em andamento, because os processos já iniciados mantêm os grupos antigos. A correção precisa executar o make com o grupo já aplicado ou ajustar o acesso ao socket. In the code: .github/actions/prepare-build/action.yml (etapa Instalar o Nix do Ubuntu), .github/workflows/m0.yml, .github/workflows/pc.yml, Makefile (alvo image-nix).
