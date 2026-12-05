# Marcos de implementação

Este documento mostra, para cada marco, o que ele entrega, o que já foi demonstrado e o que falta. Os comandos e logs de cada validação não ficam mais aqui: estão no histórico Git deste arquivo até o commit `97a98cf` (`git show 97a98cf:docs/MARCOS.md`). Os procedimentos vigentes estão em [TESTES.md](TESTES.md).

| Marco | Estado | Resumo |
| --- | --- | --- |
| [M0](#m0--do-checkout-ao-console) Do checkout ao console | Concluído | Imagem x86-64 com dinit como PID 1 e login serial em QEMU/OVMF. |
| [M1](#m1--atualização-ab-recuperável) Atualização A/B recuperável | Parcial | Atualização A/B, fallback, recuperação e DoH validados em laboratório. Falta Kibi, mídia de recuperação e hardware. |
| [M2](#m2--desktop-wayland-utilizável) Desktop Wayland utilizável | Parcial | Sessão gráfica, greeter e aplicativos validados em QEMU. Falta validação física e portais. |
| [M3](#m3--perfil-nativo-e-estação-de-trabalho) Perfil nativo e estação de trabalho | Parcial | Perfis, gerações, importação DEB/RPM e catálogo separado funcionando. Faltam o ciclo completo com mais aplicativos e o retorno entre cores. |
| [M4](#m4--instalar-e-usar-no-computador) Instalar e usar no computador | Parcial | Instalador, ISO e canais publicados. Falta o teste de instalação e uso no notebook. |

## M0 — Do checkout ao console

**Entrega:** receita mínima x86-64 compilada das fontes, com kernel, musl, dinit como PID 1, rootfs somente leitura e console serial. `/etc/os-release` identifica o sistema como `melkor`.

**Demonstrado:** em 20 de novembro de 2026, a receita do commit `bd7454b` gerou a imagem a partir do Buildroot 2025.02.20 fixado, com verificação de SHA-256 e boot UEFI/OVMF. O teste de boot confirmou login, identidade `melkor`, dinit como PID 1 e raiz SquashFS montada com `ro`. Um disco vazio falha por timeout, como esperado.

**Notas:** o M0 original usava GRUB 2.12. A migração para Limine ocorreu em 22 de novembro de 2026 e está descrita em [ARQUITETURA.md](ARQUITETURA.md). A transição para LLVM/libc++ ficou para o M2.

## M1 — Atualização A/B recuperável

**Entrega:** bootloader, confirmação de saúde, assinatura das imagens, persistência de dados, atualização A → B, fallback automático, seleção manual de A, recuperação após interrupção da gravação, Kibi no core e mídia de recuperação.

**Demonstrado em laboratório:**

- Atualização A → B, retorno manual a A, fallback automático após falha e recuperação após interrupção de escrita, com bundles inválidos rejeitados e o slot ativo preservado (`make test-update`).
- Quad9 via DoH como resolvedor do sistema, em IPv4 e IPv6. Sem o acesso ao Quad9, a consulta falha sem cair para DNS em texto claro (`make test-dns`).
- Primeira prévia para QEMU publicada como [`v0.1.0-alpha.1`](https://github.com/wkoch/Melkor/releases/tag/v0.1.0-alpha.1).
- Assinatura oficial de bundles e canal HTTPS: já usados em releases do PC (ver M4).

**Pendente:** Kibi, mídia de recuperação e teste de instalação em disco físico.

## M2 — Desktop Wayland utilizável

**Entrega:** Umbriel, Noctalia, Luciole e Alacritty em musl; sessão dinit; Mesa, áudio e portais; ABNT2, acentos, clipboard, bloqueio e recuperação de sessão. O teste de saúde da candidata deve detectar falha que impeça o login gráfico.

**Demonstrado em QEMU:**

- Login gráfico com Noctalia Greeter sobre Cage, recusa de senha incorreta, alternância entre VT1 e VT2, e retorno à tela de login ao encerrar Umbriel.
- Terminal Alacritty com Nushell, Luciole aberto por `Super+E` e os navegadores Firefox ESR, Brave Origin e Blanc com áudio na placa HDA virtual.
- Desktop aprovado no GitHub Actions em 2 de dezembro de 2026 ([execução 46918501829](https://github.com/wkoch/Melkor/actions/runs/46918501829)).

**Pendente:**

- Validação no HP: áudio real, desbloqueio no Noctalia e biometria.
- Portais de arquivos (xdg-desktop-portal e GVfs). O backend `FileChooser` do Luciole já é ativado, mas a integração completa não.
- Teste de saúde com falha exclusiva do login gráfico, que não tem registro de execução.
- ABNT2 e clipboard entre aplicativos não têm validação registrada.

## M3 — Perfil nativo e estação de trabalho

**Entrega:** catálogo selecionado, receitas fixadas, build isolado, ativação atômica por perfil, retorno de gerações, importação de pacotes DEB e RPM, e um ciclo completo com um aplicativo pequeno antes da expansão.

**Demonstrado:**

- CLI estático em Go e perfil versionado com gerações. Nushell 0.117.0 foi instalado e revertido em perfil descartável. Uma falha no build preserva a geração ativa (20 de novembro de 2026).
- Importação isolada de `tree` (DEB e RPM) e `jq` (RPM), com rejeição de checksum divergente, dependência ausente e assinatura RPM inválida. O retorno de gerações reativou o Nushell e o DEB com seus dados.
- Catálogo separado em [Melkor-Recipes](https://github.com/wkoch/Melkor-Recipes): o primeiro PR foi integrado, a tag assinada `v0.1.0` aponta para o merge `0e936c1`, e a sincronização por HTTPS instalou a receita em um perfil novo.
- Piloto do Firefox no perfil de usuário (2 de dezembro de 2026): importação, verificação sem rede, remoção, reativação da geração anterior e abertura de página local em modo headless.
- Perfil Nix na imagem PC implementado, com comandos `instalar`, `geracoes` e `voltar`. A validação em imagem construída ainda não foi concluída.

**Pendente:**

- Ciclo completo com Rhun, Git e servidores de linguagem.
- Cobertura de falta de espaço, instalações concorrentes e limpeza de gerações.
- Retorno A/B entre dois cores de versões diferentes, com a camada e os dados persistentes do Firefox.
- Podman e o CLI de aplicativos na imagem instalada, com lançamento gráfico dos aplicativos importados.

## M4 — Instalar e usar no computador

**Entrega:** instalador e mídia de resgate, imagem pré-construída e modo de build local, instalação em disco virtual vazio, atualização a partir de versão anterior com documentos e aplicativos, validação em hardware próprio e recuperação documentada antes do uso diário.

**Demonstrado:**

- Instalação offline pela ISO, por CD UEFI e pelo Ventoy, em NVMe virtual com setores de 512 bytes e 4Kn. A confirmação recusada preserva o destino, as duas contas são provisionadas, os slots A e B iniciam, e o disco vizinho mantém o hash.
- Canal do PC: PC Core `pc-v0.1.0-alpha.4-core` e canal [`pc-stable`](https://github.com/wkoch/Melkor/releases/tag/pc-stable) (21 de novembro). Canal do desktop publicado com [`pc-v0.1.0-alpha.5-desktop`](https://github.com/wkoch/Melkor/releases/tag/pc-v0.1.0-alpha.5-desktop) (22 de novembro).
- A pré-release [`pc-v0.1.0-alpha.6-desktop`](https://github.com/wkoch/Melkor/releases/tag/pc-v0.1.0-alpha.6-desktop) (24 de novembro) publicou a ISO, o bundle revisão 2 assinado com a chave RAUC oficial e o `SHA256SUMS`. O manifesto do canal desktop para esse build não estava publicado no registro.
- Atualização HTTPS e troca de canal testadas em VM, incluindo recusa de assinatura adulterada, certificado desconhecido e SHA-256 divergente.
- Workflow PC no GitHub Actions (2 de dezembro de 2026): a primeira execução produziu o PC Core e a ISO Live, testados em QEMU. A execução seguinte aprovou o instalador com o Desktop e o SquashFS do Desktop testados em VM.
- Hardware HP ProBook x360 435 G7: a alpha.2 iniciou pelo Ventoy com console local, teclado e NVMe detectados. A alpha.3 inicializou a Intel AX200 (`wlan0` em `managed`) com o firmware embutido no kernel. A associação a uma rede e a consulta DoH pelo Wi-Fi ainda não foram testadas no notebook.

**Pendente:**

- Instalação física no notebook e uso da sessão Umbriel/Noctalia no HP.
- Associação Wi-Fi, DHCP e DoH pelo Wi-Fi no notebook.
- Suspensão, hibernação e acionamento pela tampa. A proposta está em [ARQUITETURA.md](ARQUITETURA.md) e não foi validada no HP.
- Kibi e mídia de recuperação.
- Medição em hardware: GPU, armazenamento, rede, áudio, monitores e latência de abertura dos aplicativos.
- Documentação de recuperação revisada antes de promover o Melkor a sistema de uso diário.
