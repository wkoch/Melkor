---
title: O teste gráfico do Desktop passou no runner com acesso ao KVM
author: William
date: 2026-12-02
branch: codex/melkor-ci
id: l-04b0cf8c
scope: repo
status: active
src: agent
touches:
  - docs/MARCOS.md
  - tests/pc_desktop_vm.py
  - ".github/workflows/pc.yml"
---

## Decided
Habilite o acesso ao KVM no runner Ubuntu descartável quando /dev/kvm existir. Envie as teclas do login gráfico com pulsos de 120 ms e registre a aceleração, capturas de tela e o log do greetd. Esses ajustes passaram juntos no teste do Desktop.

## Tried and ruled out
Em TCG, o Desktop iniciou, aceitou login serial e levantou o Noctalia Greeter, mas o teste não viu o socket Wayland depois da digitação da senha. O log serial sozinho não distinguiu perda de teclas, autenticação ou demora da sessão.

## Watch out
Os testes Live e do instalador já demonstraram o caso TCG. No Desktop, guarde insumos para diagnóstico quando a VM falhar e publique os artefatos testados só após o sucesso. In the code: tests/pc_desktop_vm.py e .github/workflows/pc.yml. A execução aprovada é 46918501829.
