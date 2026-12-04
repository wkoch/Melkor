# Testes e evidências

O Bazzite hospeda o desenvolvimento. Builds limpos produzem imagens que o QEMU inicializa com UEFI/OVMF. Cada cenário começa com disco virtual e variáveis UEFI próprios. Dentro de um cenário de atualização, preserve ambos através de todos os reboots para que o bootloader do Melkor execute a recuperação. Um snapshot restaurado pelo host invalidaria esse resultado.

## Cobertura do código próprio

`make test` usa Go 1.24 ou posterior com compilador C, Python 3.11 ou posterior, GNU Make, Bash, Git, OpenSSH e kcov. Go usa o detector de corridas. `coverage.py` é dependência de testes do host, fixada por versão e SHA-256. O kcov 43 foi validado com o RPM assinado do Fedora 45. [coverage.py](https://pypi.org/project/coverage/7.17.3/) · [kcov](https://github.com/SimonKagstrom/kcov)

```sh
python3 -m venv out/test-venv
out/test-venv/bin/python -m pip install --require-hashes --only-binary=:all: -r tests/requirements.txt
make test TEST_PYTHON=out/test-venv/bin/python
```

Use `KCOV=/caminho/do/kcov` se o executável estiver fora do `PATH`. No Bazzite, o kcov do RPM Fedora 45 pode ser extraído para `out/host-tools/` com `rpm2cpio`, porque o host é imutável. Não use o kcov do contêiner `melkor-build` por meio de `distrobox enter`: os testes de shell criam arquivos em `/tmp` e chamam `podman`, e o contêiner enxerga outro ambiente. A suíte e a integração contínua exigem ao menos 80% das instruções Go em `apps/`, 80% na métrica de instruções e ramos dos verificadores Python em `scripts/` e 80% das linhas instrumentadas de cada script Shell próprio em `scripts/` e `core/`. Os relatórios ficam em `out/coverage/test-*/`. As fontes de terceiros e as configurações declarativas ficam fora da métrica. O boot UEFI e a leitura da GPT são exercitados pelos testes de integração.

Os casos de maior risco verificam downloads HTTPS e rejeitam redirecionamento para HTTP, fonte com hash divergente e resposta acima do limite de 512 MiB. O preparo do Buildroot confere o commit antes de publicar o bundle ou executar suas receitas. Também exercitamos rejeição de artefato, perfil concorrente, falta de espaço simulada, preservação da geração ativa e imagens com partições ou slots incorretos. Os testes locais usam fontes e perfis temporários. Os testes de boot operam sobre discos virtuais.

Em 20 de novembro de 2026, `make test` passou no Bazzite com 85,9% em Go, 95,0% em Python e 95,7% em Shell. Relatórios em `out/coverage/test-z0s8sadd/`. A compilação real de `melkor instalar nushell` passou com Podman rootless. Uma segunda execução, com `melkor atualizar` e um SHA-256 divergente no catálogo de teste, rejeitou a fonte antes da extração e preservou a geração e o binário ativos. Logs em `out/nushell-cobertura.UGhjQr/`.

Em 22 de novembro de 2026, `make test TEST_PYTHON=out/test-venv/bin/python KCOV=$PWD/out/host-tools/kcov` passou no Bazzite, com kcov 43 extraído do RPM Fedora 45 e `coverage.py` 7.17.3 no ambiente virtual do projeto. Resultado: 80,7% em Go (1523/1888 instruções), 91,8% em Python e 97,7% em Shell. Relatórios em `out/coverage/test-*/`. Os 56 testes Python passaram sem o wrapper kcov, e a suíte completa também passou com ele.

| Caso | Ação | Resultado observável |
| --- | --- | --- |
| Boot mínimo | Iniciar pelo disco, aguardar login serial e consultar o convidado. | Identidade Melkor, dinit como PID 1 e rootfs somente para leitura. Timeout ou atributo incorreto gera falha. |
| Mídia de diagnóstico | Iniciar pelo USB UEFI virtual ao lado de um NVMe virtual gravável. | Login comum, framebuffer e raiz em RAM. O NVMe aparece sem ser montado e o hash integral do disco permanece igual. |
| Atualização válida | Partir de A, criar documento persistente, aplicar imagem B assinada e reiniciar. | B inicia, passa a verificação de saúde, confirma o slot e mantém o documento. |
| Imagem inválida | Apresentar imagem adulterada ou de alvo incompatível. | A candidata é rejeitada antes da ativação. O slot inicializável anterior continua selecionável. |
| Interrupção | Desligar a VM durante a gravação de B, antes da ativação. Ligar com o mesmo disco e estado UEFI. | A inicia por conta própria. Documento e perfil ainda são utilizáveis. Uma nova tentativa consegue aplicar a atualização. |
| Falha após ativação | Iniciar B com falha proposital antes da confirmação. Repetir o número de tentativas previsto. | O bootloader volta a A. O executor verifica os identificadores do core e do perfil, faz login e lê o documento. Após M2, repetir com falha exclusiva do login gráfico. |
| Recuperação manual | Selecionar a geração anterior no boot. Em console sem rede, editar com Kibi uma configuração persistente de usuário que quebre o desktop. | A geração escolhida sobe. O arquivo salvo é legível e a sessão volta a iniciar depois da correção. Repetir a edição com a mídia de resgate. |
| Instalação de disco inteiro | Iniciar a mídia em uma VM com dois discos virtuais, escolher um e confirmar seu identificador. | O alvo contém ESP, slots A/B, dados e swap em arquivo. O segundo disco conserva seu hash. |
| Conta comum e digital | Tentar escrever no core e na ESP como usuário comum. No notebook, cadastrar a digital, bloquear a sessão, desbloquear por digital e repetir com o sensor indisponível. | Escrita negada ao usuário comum. Senha alternativa funciona. A administração exige autenticação root separada. |
| Navegadores de fábrica | Abrir Firefox, Brave Origin e Blanc em Wayland, carregar uma página, tocar áudio e testar um download. | Os três iniciam com sandbox habilitado e aceitam uma versão candidata pelo fluxo do perfil. |
| DNS do sistema | Iniciar com DHCP IPv4 e com IPv6 por anúncios de roteador. Consultar um domínio com um aplicativo nativo e repetir nos navegadores e em um contêiner. Bloquear o DoH e observar o tráfego de saída. | Consultas chegam ao Quad9 via HTTPS autenticado. A falha fica visível sem redirecionamento automático para DNS externo em texto claro. |
| Importação DEB e RPM | Instalar um aplicativo local com dependências e scripts em imagem descartável. Repetir com pacote incompatível ou dependência ausente. | O gerenciador da distribuição resolve o pacote dentro do contêiner. O aplicativo inicia com seus próprios dados, o core mantém os hashes e uma rejeição preserva a versão ativa. |
| Shell interativo | Abrir Alacritty com o perfil padrão e executar no Nushell a expressão `[1 2 3] \| math sum`. Em separado, executar um script POSIX com `/bin/sh`. | A expressão retorna 6 e o script termina com o status esperado. O login de recuperação funciona sem o perfil de aplicativos. |
| Sessão Wayland | Abrir arquivo de teste pelo portal e salvar via Luciole. Abrir Alacritty e Rhun, digitar “ação” e “órgão”, testar clipboard e navegar até definições com rust-analyzer e gopls. | Conteúdo reaberto idêntico, acentos corretos e navegação funcional, com Xwayland ausente. |
| Atualização do Nushell | Provocar uma falha na construção ou validação de uma nova versão. Abrir uma nova janela do Alacritty. | A geração anterior continua ativa e o shell interativo inicia com a versão anterior. |
| Catálogo | Buscar, compilar, instalar e abrir um app. Repetir com hash inválido, build interrompido ou falta de espaço. Remover o app e coletar temporários. | Sucesso ativa uma geração completa. Falha preserva a anterior. Arquivos protegidos do core conservam seus hashes; gerações retidas continuam utilizáveis. |
| Dependências | Examinar manifestos, scripts, bibliotecas ELF, recursos incorporados e eventos durante boot, sessão ociosa, áudio, autorização e instalação. | Relatório por fluxo diferencia ferramenta do build, biblioteca presente, motor inicializado e script efetivamente executado. Instrumentar motores estáticos quando a lista de processos for insuficiente. |

## Verificação do boot M0

Execute `make test-boot OUT=out/m0` com a imagem já gerada. O executor usa QEMU com OVMF, KVM quando `/dev/kvm` está acessível e TCG como alternativa. A imagem de disco é aberta somente para leitura. Cada execução guarda `serial.log` e `result.json` em uma nova pasta de `OUT/tests/`.

Para exercitar o caso de falha, use um ambiente com Python 3.11 ou posterior, QEMU e OVMF disponíveis. Crie um disco vazio descartável dentro do checkout e informe um prazo curto em TCG.

```sh
mkdir -p out
cenario=$(mktemp -d "$PWD/out/m0-negativo.XXXXXX")
truncate -s 72M "$cenario/disco-vazio.img"
python3 scripts/test-boot.py "$cenario/disco-vazio.img" \
    --log-dir "$cenario/tests" --accel tcg --timeout 10
```

O processo deve terminar com código `1`. Em `result.json`, verifique a mensagem de timeout ao aguardar o prompt de login. A saída que o firmware enviar ao console fica em `serial.log`.

## Boot da mídia de diagnóstico

Execute `make check-env BOARD=live`, `make image BOARD=live OUT=out/live-hp` e `make test-boot BOARD=live OUT=out/live-hp`. O teste usa QEMU com TCG, OVMF, `sfdisk` e `mke2fs`. O pendrive virtual abre em modo somente leitura. O NVMe virtual gravável contém uma GPT e um volume ext4 válido. A sessão verifica raiz em RAM, framebuffer, detecção dos dispositivos, permissões do usuário comum e escrita no home volátil. O executor calcula o hash do NVMe antes e depois da sessão.

Para iniciar a ISO como CD UEFI, execute `distrobox enter -n melkor-build -- python3 scripts/test-boot.py out/live-hp/build/images/melkor-live.iso --live --log-dir out/live-hp/iso-tests`. Em um host que já tem os pré-requisitos do QEMU e OVMF, execute o mesmo comando a partir de `python3`. Para testar o Ventoy, copie essa mesma ISO para a partição de dados de um pendrive Ventoy virtual, selecione o modo normal no menu e confirme o login pelo console de vídeo da VM.

O teste Live verifica a presença do firmware da AX200 e dos dois arquivos da base regulatória. O executor consulta o domínio mundial com `iw reg get` e examina `dmesg` para detectar falhas de carregamento ou de assinatura da base. Para validar a incorporação no kernel, compare a seção `.rodata` de `drivers/base/firmware_loader/builtin/iwlwifi-cc-a0-77.ucode.gen.o` à fonte verificada e cheque o símbolo `_fw_iwlwifi_cc_a0_77_ucode_bin` em `vmlinux`. A inicialização da interface Wi-Fi é exercitada no HP.

Depois da validação virtual, use a mídia no notebook para conferir o console com tela e teclado locais e obter os IDs dos componentes. [Procedimento para o HP](INSTALACAO.md#teste-de-hardware-pelo-pendrive)

### Associação Wi-Fi em QEMU

Após `make image BOARD=live`, compile `mac80211_hwsim` a partir da mesma árvore Linux e com o compilador do build. Os comandos abaixo usam a saída padrão com Linux 6.12.117 dentro do contêiner de build.

```sh
linux="$PWD/out/live/build/build/linux-6.12.117"
make -C "$linux" M=drivers/net/wireless/virtual ARCH=x86 \
    CROSS_COMPILE="$PWD/out/live/build/host/bin/x86_64-buildroot-linux-musl-" \
    CONFIG_MAC80211_HWSIM=m modules
make test-live-wifi HWSIM="$linux/drivers/net/wireless/virtual/mac80211_hwsim.ko"
```

O executor monta uma camada de initramfs descartável com dois rádios e inicia a VM sem interfaces QEMU ligadas ao host. A conta comum cria um ponto de acesso WPA2 em um rádio, associa o segundo com `iwctl` e confirma o SSID com `iw`. O módulo fica fora da mídia distribuída. O teste de endereçamento e DoH usa um adaptador Ethernet distinto, com `make test-dns BOARD=live` e, em um host com IPv6, `make test-dns BOARD=live DNS_IPV6_ONLY=1`.

## Instalação de disco inteiro

Use `make check-env BOARD=installer` para conferir o cache. As entradas de build para saídas novas são `make image BOARD=pc OUT=out/pc` e `make image BOARD=installer OUT=out/installer`. Com os dois builds disponíveis, `make installer-iso PC_OUT=out/pc OUT=out/installer` usa o Limine, o xorriso e Mtools do build da mídia, além de `cpio` e `mkfs.vfat` do contêiner. O executável Limine do disco vem do build PC.

`make test-installer OUT=out/installer` cria dois arquivos NVMe descartáveis e inicia a ISO como CD em QEMU/OVMF. O teste digita `instalar core`, escolhe o disco pelo número, verifica a recusa de uma confirmação errada antes de gravar, fornece senhas descartáveis, confere a GPT completa e reinicia a VM sem a mídia por A e por B. O SHA-256 de todo o disco vizinho é comparado antes e depois. `TEST_SECTOR_SIZE=4096` usa um NVMe 4Kn e requer uma versão de `sfdisk` com `--sector-size` no host de teste.

Com a rede desligada na VM, o teste também exercita `instalar pacote noctalia` e `atualizar` na conta comum, envia a senha de root e verifica a tentativa de abrir o canal assinado. Depois da falha esperada na etapa de sistema, a etapa de aplicativos de `atualizar` cria o perfil com a propriedade da conta comum. Os testes de Shell verificam a escolha do canal em cada perfil e os códigos de saída das duas etapas.

Para o teste em duas etapas, use `make test-installer OUT=out/installer PC_DESKTOP_BUNDLE=/caminho/melkor-desktop.raucb`. O executor usa `mkfs.vfat` e `mcopy` para preparar um segundo arquivo de mídia descartável. Ele confere que a base iniciou sem greeter, executa `melkor-finalizar` como root e verifica o login gráfico com a senha criada no instalador. Use a opção `PC_DESKTOP_LOGIN=1` ao testar diretamente uma ISO completa.

Para a variante Ventoy, use `python3 tests/installer_vm.py ISO --log-dir DIRETÓRIO --ventoy-drive PENDRIVE_VIRTUAL` no contêiner. O arquivo regular do pendrive virtual precisa conter apenas `melkor-installer.iso` na partição de dados FAT. O executor usa `mtype` para comparar o SHA-256 desse arquivo ao da ISO informada e abre o pendrive virtual somente para leitura. `--ventoy-mode grub2` seleciona GRUB2.

## Protótipo de disco PC

Com `make env BOARD=pc` concluído, use `make image BOARD=pc` e `make pc-disk` para gerar um arquivo regular com GPT e 16 GiB lógicos. O gerador exige Go no host, além de `sfdisk`, `mke2fs`, `mkfs.vfat`, `mtools` e `unsquashfs`. Os testes unitários exercitam os limites do particionamento, a validação do SquashFS e a preservação de arquivos preexistentes. `make test-pc-disk` usa uma cópia de trabalho com QEMU e OVMF. Ele confirma boot UEFI pelos dois slots no mesmo NVMe virtual, o conteúdo do home e a ativação do swap de 4 GiB. Para testar Weston com `make test-pc-desktop`, gere o core do laboratório com `MELKOR_PC_MINIMAL=0` e use outra cópia do disco.

Para testar o RAUC nesse disco, use o procedimento de credenciais descartáveis descrito para o M1 e troque o alvo de build para `BOARD=pc`. Execute `make pc-disk` com o mesmo `OUT`, `make bundle-pc` com o certificado desse laboratório e `make test-update BOARD=pc` com o mesmo certificado, a chave e o arquivo da senha de root. A diferença de identificador RAUC entre PC e M1 também é um caso de rejeição.

## Perfil de aplicativos do PC

### Imagens e perfis Nix

Execute `make verify-image-nix BOARD=pc OUT=out/pc-nix-verificar` em um host x86-64 com Nix 2.18 ou posterior, GNU Make e espaço para dois builds. Confira os manifestos produzidos em `OUT-primeiro` e `OUT-segundo`. As compilações usam saídas distintas e compartilham apenas insumos fixados, incluindo a árvore do runtime Nix. O teste compara as imagens antes da assinatura. A ISO final e o bundle assinado passam pelos respectivos testes de instalação e atualização.

Com uma imagem Desktop construída por `make image-nix BOARD=pc` e um disco virtual preparado por `make pc-disk` com as credenciais descartáveis do laboratório, execute:

```sh
make test-pc-desktop OUT=out/pc-desktop PC_DESKTOP_APPS=1 PC_DESKTOP_LOGIN=1 \
  PC_NIX_APPS=1 ROOT_PASSWORD_FILE=/caminho/senha-descartavel
```

O executor precisa de QEMU, OVMF e acesso HTTPS à origem fixada de Nixpkgs e ao cache de binários. No slot A, a conta comum instala Nushell e Firefox ESR, abre uma página em modo headless e remove e restaura o Nushell usando o histórico do perfil. No slot B, com a rede desligada, o aplicativo e o documento continuam acessíveis. Por fim, o executor torna o caminho do store indisponível no disco virtual, volta ao slot A e exige login gráfico, Umbriel, Noctalia, Luciole e o console de recuperação. As três fases conservam o mesmo disco virtual e o mesmo estado UEFI.

Na implementação inicial, os testes Go direcionados e os testes dos scripts passaram localmente. `make test` encontrou o bloqueio de sockets TCP locais deste ambiente nos testes HTTPS existentes. `make image-nix` encontrou a ausência de Nix no `PATH`. A comparação das imagens e os três boots da candidata ainda precisam ser executados.

Prepare as camadas em um host com Podman rootless, Python 3.11+ e curl. O cache guarda APKs, DEBs e arquivos dos fornecedores com SHA-256 fixado em `apps/desktop/`. A rede é usada para obter as entradas e as imagens OCI no primeiro build. Os contêineres de montagem e compilação rodam sem rede.

```sh
make pc-desktop-layer pc-chromium-layer pc-session-layer
make image BOARD=pc OUT=out/pc-apps \
  MELKOR_PC_DESKTOP_LAYER="$PWD/out/pc-desktop.layer.tar.gz" \
  MELKOR_PC_CHROMIUM_LAYER="$PWD/out/pc-chromium.layer.tar.gz" \
  MELKOR_PC_SESSION_LAYER="$PWD/out/pc-session.layer.tar.gz"
make pc-disk OUT=out/pc-apps
make test-pc-desktop OUT=out/pc-apps PC_DESKTOP_APPS=1 PC_DESKTOP_CHROMIUM=1 \
  PC_DESKTOP_LOGIN=1 PC_DESKTOP_AUDIO=1
```

O executor usa QMP para confirmar a troca para o console de recuperação e testar a tela de login. Ele verifica a recusa de uma senha incorreta, entra como `melkor` e confere o UID da sessão e o socket de Noctalia. O teste unitário da imagem confere a regra PAM que restringe o login gráfico à conta `melkor`. Ao encerrar Umbriel, ele aguarda o retorno da tela de login. A execução com a ISO usa `make test-installer OUT=out/installer TEST_VM_MEMORY=8192 PC_DESKTOP_LOGIN=1`. Ela valida o login gráfico com uma senha aleatória de 128 bytes provisionada pelo próprio instalador e inicia os dois slots sem a mídia. O caso gráfico usa disco virtual com setor lógico de 512 bytes.

O executor aciona o terminal e executa a expressão `[1 2 3] | math sum` com Nushell. O GIO confirma as associações HTTP e HTTPS e o Firefox renderiza uma página local. Nos navegadores Chromium a prova exige um processo de renderização com filtro seccomp. Com `PC_DESKTOP_AUDIO=1`, o QEMU fornece uma placa HDA e grava a saída em WAV. O teste verifica que o Pulse rejeita a criação de um fluxo de captura e o carregamento de módulos, que cada navegador cria um fluxo de reprodução e que o WAV contém amostras de áudio. Os perfis descartáveis pulam as telas de boas-vindas dos navegadores para tocar o tom. O Blanc recebe a página por HTTP no loopback da VM, pois seu encaminhamento de URLs aceita HTTP e HTTPS. Os logs seriais e as capturas ficam em `OUT/desktop-tests/` ou na pasta `desktop/` do teste do instalador.

O runtime usa os APKs do Cage 0.3.0-r0 e do greetd 0.10.3-r11 do Alpine 3.24. O SDK descartável compila o cliente Wayland do Noctalia Greeter 1.7.1 com os APKs fixados no lock. O patch do Melkor declara os cabeçalhos gerados dos protocolos Wayland como dependências explícitas do cliente. A camada de sessão distribui o cliente do greeter e seus ativos. O patchelf do Buildroot ajusta os interpretadores do greeter, do Cage, do greetd e do auxiliar `unix_chkpwd` do Linux-PAM. Somente root pode executar o auxiliar no sistema instalado. [Noctalia Greeter 1.7.1](https://github.com/noctalia-dev/noctalia-greeter/releases/tag/v1.7.1)

A camada de sessão também compila o Luciole 0.1.0, fixado no commit `bae75c541ce1d863438d013f1f157b0db85e87df`. O SDK usa o APK de `wayland-protocols` 1.49 para obter os XMLs na compilação. O aplicativo usa libarchive, libacl e LZ4 do runtime Alpine. Em modo gráfico com aplicativos, o executor verifica a associação `inode/directory`, aciona `Super+E`, confere o UID e verifica a ativação dos serviços `FileManager1` e `FileChooser` pelo D-Bus. O último teste consulta o backend do Luciole. O frontend dos portais e o GVfs exigem integração própria. [Empacotamento do Luciole](https://github.com/noctalia-dev/luciole/blob/bae75c541ce1d863438d013f1f157b0db85e87df/PACKAGING.md)


## Download HTTPS de atualizações do PC

Use um build `BOARD=pc` com o certificado público descartável em `MELKOR_RAUC_KEYRING`. Gere o disco virtual no mesmo `OUT` passando `PC_CREDENTIALS` com os hashes da senha descartável de root e da conta comum. O teste requer Python 3.11+, QEMU, OVMF, OpenSSL e `mke2fs`.

```sh
make test-update-https OUT=out/pc-https CERT="$lab/cert.pem" KEY="$lab/key.pem" \
    ROOT_PASSWORD_FILE="$lab/senha-root"
```

O executor abre um servidor TLS em loopback e usa uma cópia do disco com rede virtual. O caso de assinatura adulterada usa o SHA-256 do arquivo adulterado para verificar a rejeição pelo RAUC mesmo após validar o download. O teste confere que certificado TLS desconhecido, SHA-256 divergente e assinatura RAUC inválida preservam a seleção de boot do Limine e o slot inativo. O bundle válido promove B. O segundo boot confirma B e lê o documento salvo em A. Os logs seriais ficam em `OUT/https-tests/`.

## Canal de atualizações do PC

Prepare dois builds PC no mesmo ambiente de laboratório, com `MELKOR_CORE_REVISION=1` e `MELKOR_CORE_REVISION=2`, `MELKOR_RAUC_KEYRING` apontando para o certificado descartável e `MELKOR_CHANNEL_PUBLIC_KEY` apontando para a chave pública do canal. Gere o par descartável com `openssl genpkey -algorithm ED25519` e exporte a pública em PEM com `openssl pkey -pubout`. Prepare o disco virtual com credenciais no diretório do build da revisão 1.

```sh
make test-channel-pc OUT=out/pc-1 CERT="$lab/cert.pem" KEY="$lab/key.pem" \
    ROOT_PASSWORD_FILE="$lab/senha-root" CHANNEL_KEY="$lab/channel.key" \
    CHANNEL_CANDIDATE="$PWD/out/pc-2/build/images/rootfs.squashfs"
```

O executor verifica a configuração de fábrica, seleciona um servidor alternativo, recusa a assinatura adulterada e instala a revisão 2 com `melkor-core-update`. Após reiniciar em B, a troca de canal permanece, a revisão instalada é reconhecida como atual e o reset restaura o endereço de fábrica. Os testes Go rejeitam também manifestos expirados, revisões anteriores, URLs HTTP e respostas maiores que o limite.

Os builds oficiais recebem os arquivos públicos versionados em `core/board/pc/keys/` por `MELKOR_RAUC_KEYRING` e `MELKOR_CHANNEL_PUBLIC_KEY`. Compare os PEM dentro do SquashFS com esses arquivos antes de gerar a ISO. Use as chaves e os certificados de laboratório nos testes automatizados de atualização, que também usam o certificado de teste para servir HTTPS.

A edição de console usa `make image BOARD=pc OUT=out/pc-minimal` com a revisão e as chaves da release. Monte a mídia com `make installer-iso PC_OUT=out/pc-minimal OUT=out/installer` e execute `make test-installer OUT=out/installer`. O alvo mínimo mantém a geometria do PC, as contas, o armazenamento de Wi-Fi e a compatibilidade RAUC. Gere o bundle de desktop com `make bundle-pc` sobre o build completo.

### Canal do desktop

No Netlify, importe o repositório `wkoch/Melkor`, selecione `main` como branch de produção após a integração da configuração, deixe o comando de build vazio e use `publicacao` como diretório de publicação. Vincule `melkor.wkoch.com.br` nas configurações de domínio. O Netlify publica o manifesto estático quando esse arquivo entra na branch de produção.

Prepare a geração do desktop com `MELKOR_CORE_REVISION=2` para uma base de revisão 1. Gere e assine o bundle usando `make bundle-pc`. Após confirmar a distribuição do conteúdo, envie o bundle para uma release versionada de `wkoch/Melkor` e confira que o download HTTPS funciona. No ambiente de assinatura, execute:

```sh
make channel-pc CHANNEL_DESKTOP=1 OUT=out/pc-desktop VERSION=VERSAO \
  KEYRING=/caminho/rauc.pem CHANNEL_KEY=/caminho/channel.key BUNDLE_URL=URL_HTTPS_DA_RELEASE
mkdir -p publicacao/canal
cp out/pc-desktop/melkor-pc-limine-desktop.json publicacao/canal/
```

Publique somente o JSON nessa pasta. A chave de assinatura fica no ambiente de assinatura. O assinador verifica a geração dentro do bundle RAUC e exige a presença do serviço de login gráfico. O cliente exige o campo assinado `profile=desktop` para finalizar pela rede. O teste Go abre um servidor TLS local, valida o manifesto e o hash do bundle e testa o isolamento em relação ao canal de atualização da base.

Publique a ISO, seu SHA-256 e o bundle gerado por `make bundle-pc` na release versionada de `wkoch/Melkor`. Cada arquivo de uma release precisa ter menos de 2 GiB.

Em 24 de novembro de 2026, a pré-release `pc-v0.1.0-alpha.6-desktop` publicou a ISO do instalador, a ISO Live, o bundle `melkor-pc-0.1.0-alpha.6.raucb` (revisão 2, perfil desktop) e o `SHA256SUMS`. `make bundle-pc` assinou o bundle com a chave RAUC oficial, e `rauc info` confirmou `CN = Melkor PC RAUC Stable`. `make test-installer` com esse bundle passou, com login gráfico, slots A e B e disco vizinho intacto. `make channel-pc CHANNEL_DESKTOP=1` gerou `melkor-pc-limine-desktop.json` com a URL da release e o SHA-256 do bundle. A assinatura Ed25519 do manifesto foi conferida com `openssl pkeyutl -verify` e a chave pública `core/board/pc/keys/channel.pem`. O manifesto ainda não foi publicado no canal desktop. [Limites do GitHub Releases](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases#storage-and-bandwidth-quotas)

Depois de conferir o download do bundle sem autenticação, execute `make channel-pc` com o mesmo `OUT`, `VERSION` e `KEYRING`. Em `BUNDLE_URL`, passe a URL HTTPS do bundle na tag versionada. Envie somente o `melkor-pc-limine-channel.json` assinado à release `pc-stable` do mesmo repositório. Essa release precisa aceitar a substituição do manifesto nas próximas publicações. Renove-o antes da validade de 90 dias ou ajuste `CHANNEL_DAYS`. Use a chave privada do canal só no ambiente de assinatura.

### Contas locais do PC

O gerador de discos virtuais aceita `PC_CREDENTIALS` como caminho para um arquivo regular de modo `0600` com duas linhas, `root:<hash>` e `melkor:<hash>`. Cada hash usa SHA-512 crypt, como na saída de `openssl passwd -6`. O build fornece `fakeroot` para que `mke2fs` grave os metadados de propriedade na imagem. O arquivo de hashes e as senhas descartáveis ficam fora do Git.

Com um build PC pronto em `out/pc` e sem um `melkor-pc.img` nessa saída, gere um novo disco e teste as contas em QEMU.

```sh
umask 077
lab=$(mktemp -d "$PWD/out/pc-contas.XXXXXX")
openssl rand -hex 16 > "$lab/senha-root"
openssl rand -hex 16 > "$lab/senha-melkor"
{
    printf 'root:'
    openssl passwd -6 -stdin < "$lab/senha-root"
    printf 'melkor:'
    openssl passwd -6 -stdin < "$lab/senha-melkor"
} > "$lab/credenciais"
make pc-disk PC_CREDENTIALS="$lab/credenciais"
make test-pc-disk PC_ROOT_PASSWORD_FILE="$lab/senha-root" PC_USER_PASSWORD_FILE="$lab/senha-melkor"
```

O teste rejeita a senha de laboratório antiga, autentica o usuário comum e confirma a proteção do shadow e do arquivo persistente. Em seguida, autentica `su -` com a senha separada de root. O fluxo se repete após a troca de slot e verifica o documento e o swap.

## Protótipo A/B do M1

Execute `make check-m1` com a imagem já gerada, Python, `sfdisk`, `blkid`, Mtools e `unsquashfs`. A verificação inspeciona o GPT, os quatro sistemas de arquivos, a configuração do Limine, a associação entre os `PARTUUIDs` e os slots do RAUC, os kernels e o UUID usado para montar os dados. Ela lê o arquivo de disco sem criar dispositivos de bloco no host.

Execute `make test-boot BOARD=m1` com QEMU e OVMF. O teste cria uma cópia gravável do disco. Em A, faz login, grava um documento no home e sincroniza o disco. Em seguida, inicia outra VM com o mesmo disco e as mesmas variáveis UEFI, confirma que B está realçado no menu do Limine antes de iniciar e confere o conteúdo. Os logs ficam em `serial-a.log` e `serial-b.log`, junto de `result.json`. As sondas coletam cada valor antes de emitir sua linha no console. A regressão injeta uma mensagem assíncrona durante a coleta e verifica os campos completos.

A imagem de fábrica contém a mesma geração nos dois slots. Esse teste verifica a seleção manual e a persistência.

### Bundles assinados e recuperação M1

Execute os comandos a seguir com o ambiente M1 preparado e o OpenSSL disponível para gerar as credenciais. O teste precisa de Python 3.11 ou posterior, QEMU, OVMF, `mke2fs` e `sfdisk`. A chave e a senha temporárias servem exclusivamente para a imagem de laboratório. Builds de uso normal mantêm o login root bloqueado até o provisionamento pelo instalador.

```sh
make check-env BOARD=m1
umask 077
lab=$(mktemp -d "$PWD/out/rauc-lab.XXXXXX")
openssl req -x509 -newkey rsa:2048 -nodes -days 7 -subj '/CN=Melkor M1 Lab/' \
    -keyout "$lab/key.pem" -out "$lab/keyring.pem"
openssl rand -hex 16 > "$lab/root-password"
openssl passwd -6 -stdin < "$lab/root-password" > "$lab/root-hash"

MELKOR_RAUC_KEYRING="$lab/keyring.pem" MELKOR_LAB_ROOT_HASH_FILE="$lab/root-hash" \
    make image BOARD=m1 OUT=out/m1-rauc
make check-m1 OUT=out/m1-rauc
make test-boot BOARD=m1 OUT=out/m1-rauc
make bundle-m1 OUT=out/m1-rauc CERT="$lab/keyring.pem" KEY="$lab/key.pem" \
    KEYRING="$lab/keyring.pem" VERSION=1.0-test
make test-update OUT=out/m1-rauc CERT="$lab/keyring.pem" KEY="$lab/key.pem" \
    ROOT_PASSWORD_FILE="$lab/root-password"
```

O executor usa cópias graváveis do disco e das variáveis UEFI, sem interface de rede. Entrega os bundles por um segundo disco virtual somente para leitura. Verifica a recusa de um usuário comum, a exclusão mútua do atualizador, a assinatura inválida, o conteúdo corrompido e um bundle com o identificador do layout antigo. Nos casos de rejeição, compara o hash do slot inativo e o estado do backend de boot do Limine antes e depois. Depois de uma interrupção física simulada, o backend deve deixar o kernel do slot inicial disponível, marcar a candidata como indisponível para boot e aceitar nova instalação assinada.

O cenário válido instala em B, mantém o hash de A, confirma B no primeiro boot e verifica uma segunda inicialização em B. Depois seleciona A manualmente. Outro cenário instala uma candidata assinada cujo serviço de confirmação falha e verifica o retorno automático a A no próximo boot. O cenário de interrupção encerra o QEMU assim que identifica uma escrita parcial no slot B e verifica o boot em A, o hash desse slot e o documento persistente. Em seguida, o executor reaplica o bundle e confirma B. Os logs e o relatório JSON ficam em `OUT/update-tests/`.

## Perfil do Nushell

Execute `go test -race ./...` em `apps/` com Go 1.24 ou posterior e o compilador C exigido pelo detector de corridas. O teste verifica a troca de geração, a preservação da anterior após uma falha e a ausência de reconstrução quando a receita segue idêntica.

Com `make tools` concluído, use um perfil temporário para testar a receita real. A instalação requer Podman rootless e rede para preparar as fontes.

```sh
cenario=$(mktemp -d "$PWD/out/nushell-teste.XXXXXX")
export MELKOR_PERFIL="$cenario/perfil"
out/tools/melkor shell -c 'test "$((2 + 4))" -eq 6'
out/tools/melkor instalar nushell
out/tools/melkor shell --no-config-file -c '[1 2 3] | math sum'
```

Para testar a falha de atualização, copie a receita para um catálogo temporário, altere `version`, retire a etapa `fetch` e troque o comando de `build` por `["false"]`. Execute `melkor atualizar` com `MELKOR_CATALOGO` apontando para essa cópia. Confira o código de erro, o destino de `atual`, a saída de `melkor shell --version` e o resultado `6` da expressão. Repita a abertura do shell pelo Alacritty quando a sessão gráfica estiver disponível.

## Publicação e consumo de receitas

A suíte cria repositórios Git temporários e chaves SSH descartáveis. Ela cobre o teste e aceite de uma proposta, a cópia dos defaults para a geração seguinte, o push de uma branch contendo só a receita, a retomada do mesmo PR e a instalação a partir de uma tag assinada. Tags sem assinatura, com chave desconhecida, reapontadas para outra versão ou com receitas inválidas preservam o catálogo sincronizado anterior. O GitHub CLI é simulado nos testes e o Git faz o push para um repositório bare local.

Em um catálogo publicado, a CI valida todos os JSONs e roda os testes de build e execução das receitas alteradas em Podman rootless. A prova local de ponta a ponta de 20 de novembro de 2026 usou HTTPS local, um aplicativo C compilado para musl, uma proposta aceita e um segundo perfil vazio que instalou o mesmo aplicativo e seus defaults a partir de uma tag assinada. O manifesto da segunda instalação está em `out/catalogo-real.YY5Efp/perfil-novo/atual/manifest.json`.

O primeiro PR real, aberto e localizado novamente com `melkor receita publicar nushell`, alterou apenas `recipes/nushell.json`. A CI baixou e verificou o validador privado por SHA-256, compilou o CLI e passou pela compilação e pelos testes da receita Nushell 0.117.0 em Podman rootless. [PR #1](https://github.com/wkoch/Melkor-Recipes/pull/1) · [Execução no GitHub](https://github.com/wkoch/Melkor-Recipes/actions/runs/44789861496)

## Quad9 no resolvedor do sistema

Prepare a imagem com `make env BOARD=m1` e `make image BOARD=m1 OUT=out/m1-doh`. Execute `make check-m1 OUT=out/m1-doh` para verificar os DNS stamps e o resolvedor do sistema nos dois slots.

Execute `make test-dns OUT=out/m1-doh` com Python, QEMU, OVMF, `tcpdump` e acesso direto ao TCP 443 do Quad9. O executor usa rede IPv4, o login comum de laboratório e duas cópias da imagem. Confirma a rota da VM, os sockets UDP e TCP em loopback e a identidade e capacidades do processo. Na primeira VM, o TXT `proto.on.quad9.net` precisa responder `doh` pelo resolvedor padrão e pelos dois endereços de loopback. Na segunda, o monitor QMP ativa o filtro depois de uma consulta bem-sucedida. A próxima consulta deve falhar com a rota já configurada. A captura depois de ativar o filtro deve mostrar a tentativa HTTPS ao Quad9. Nenhuma captura deve conter tráfego DNS para as portas 53, 853 e 9953. [Consulta de diagnóstico do Quad9](https://docs.quad9.net/FAQs/#protocol-test-confirm-on-which-protocol-quad9-received-your-query) · [Filtros do QEMU](https://www.qemu.org/docs/master/system/invocation.html)

Para verificar o cenário sem IPv4, use `make test-dns OUT=out/m1-doh DNS_IPV6_ONLY=1` em um host com acesso IPv6 funcional ao Quad9. Os logs seriais, as capturas e o relatório ficam em `OUT/dns-tests/`.

## Provas de importação isolada

Execute `make test-packages OUT=out/importacao RPM="$rpm" RPM_SHA256="$sha256"` com Go 1.24+, Python 3.11+, Podman rootless, acesso aos repositórios oficiais e o RPM `tree` x86-64 assinado pelo Fedora. O Make compila o CLI e usa um perfil temporário via `MELKOR_PERFIL`. O teste validado usou `tree-2.3.1-2.fc45.x86_64.rpm`, com SHA-256 `eae4afd17fd2ead221eb201aa265983c3e7f418c45c978c18813c1be63b9ddaa`.

O executor gera um DEB de teste com uma dependência real e um `postinst` que exige apenas loopback. Testa a execução como usuário comum em uma raiz somente leitura, grava e reabre dados do aplicativo e verifica a preservação da geração ativa quando o checksum, a resolução de dependências ou a verificação do RPM falha. Também remove o DEB do perfil e verifica que seus dados persistem e que o RPM continua executável. Os logs e o relatório ficam em `OUT/package-tests/`.

Para garantir isolamento também nos testes manuais, mantenha o armazenamento rootless normal do Podman e mude apenas `MELKOR_PERFIL`. A importação foi exercitada no host Bazzite. A inclusão de Podman e do CLI na imagem instalada e o lançamento gráfico ainda dependem dos respectivos marcos.

## Retorno de gerações do perfil

A suíte Go cobre o retorno de um perfil de testes para uma geração com binário nativo e configuração. Também rejeita imagens OCI ausentes, executáveis ou configurações substituídos por links, manifestos inválidos e identificadores que escapam da pasta de gerações. Cada falha deve preservar o link `atual`.

`make test-packages` lista o perfil após remover o DEB, volta à geração anterior e reabre o dado gravado no aplicativo. O mesmo teste reativa a geração posterior e confirma que o DEB voltou a ficar ausente. Use os mesmos pré-requisitos do teste de importação.

Com uma cópia de um perfil que já contém Nushell, use `melkor geracoes` e guarde o identificador da geração ativa. Execute `melkor remover nushell` e confira que `melkor shell -c 'printf "%s\n" "$0"'` abre `/bin/sh`. Use `melkor voltar <geração>` e execute `melkor shell --no-config-file -c '[1 2 3] | math sum'`. O shell reativado deve retornar `6`.

## Automação

- **Por alteração.** Executar testes unitários dos componentes afetados. Para o instalador, cobrir resolução de dependências, verificação de hashes, ativação de perfis e limpeza. Mudanças na composição do core executam o boot serial.
- **Em imagem candidata.** Executar cenários A/B e testes gráficos. O executor inicial pode controlar QEMU e ler o console serial. Avaliar openQA quando houver interação de login, menus e diálogos que justifique automação visual. [Documentação do openQA](https://open.qa/docs/)
- **Antes do uso diário.** Testar instalação a partir do zero, atualização da versão anterior e documentos representativos no WordCraft e GridCraft. Medir boot, memória ociosa e tempo para abrir terminal e editor em hardware identificado. Manter separadas as medições da VM e do equipamento real.

### Candidatas do PC no GitHub Actions

O workflow `Melkor` oferece os modos `boot`, `pc`, `desktop` e `testes`. Os runners Ubuntu 24.04 constroem com Buildroot, Podman rootless para as camadas e QEMU com OVMF para os testes. Nos PRs e em `main`, o workflow compara as entradas das imagens com a base do evento. Alterações em `publicacao/` e na documentação executam a cobertura e pulam a matriz de boot. As fontes ficam no cache do Actions e os hashes continuam sendo exigidos. As camadas prontas são guardadas com chave exata após a montagem e a gravação dos hashes. A promoção da imagem continua dependendo dos testes. O cache de `ccache` é opcional.

Execute `gh workflow run m0.yml -f alvo=pc -f revisao_core=1 -f revisao_desktop=2 --ref <branch-revisada>` com `gh` autenticado. Compare a revisão proposta com a dos canais antes de assinar. O resumo de cada job do PC registra duração e menor espaço livre amostrado. As evidências incluem o CSV de espaço livre, o log de build e o console serial. O teste do instalador usa dois discos virtuais e verifica ambos os slots do destino e a integridade do vizinho. O teste do Desktop verifica a sessão e a importação do Firefox em uma cópia do disco. A rejeição de um hash, a abertura de uma página local e o retorno da camada exercitam o perfil de usuário dentro da mesma geração do core.

Em 2 de dezembro de 2026, `actionlint` passou para os workflows. Em um repositório Git descartável, o script do job de detecção pulou imagens em uma mudança de site e documentação e solicitou build quando mudou `core/` ou a base era desconhecida. `make test TEST_PYTHON=out/test-venv/bin/python KCOV=$PWD/out/host-tools/usr/bin/kcov` passou no Bazzite com Go 81,1%, Python 91,8% e Shell 97,7%. O job de cobertura da candidata registrou Go 80,5%, Python 91,8% e Shell 97,7%. [Execução no Actions](https://github.com/wkoch/Melkor/actions/runs/46827252513/job/143275255000)

Com o run concluído com sucesso, confira o SHA do commit revisado e obtenha os três artefatos que podem ser promovidos. Os artefatos da execução ficam disponíveis por sete dias. Use um diretório novo no ambiente de assinatura, com `gh`, `git` e `sha256sum`.

```sh
gh run view "$run" --json headSha,conclusion,url
gh run download "$run" --name melkor-pc-instalador-testado --name melkor-pc-live-testada \
  --name melkor-pc-desktop-testado --dir "$candidata"
for dir in melkor-pc-instalador-testado melkor-pc-live-testada melkor-pc-desktop-testado; do
    (cd "$candidata/$dir" && test "$(cat COMMIT)" = "$commit_revisado" && sha256sum -c SHA256SUMS) || exit 1
done
```

Assine o SquashFS recebido usando RAUC 1.13, `mksquashfs`, `unsquashfs` e OpenSSL do ambiente de assinatura. Em `--host-bin`, informe o diretório das ferramentas confiáveis desse ambiente. Os artefatos da CI contêm dados, manifestos e hashes. O procedimento abaixo usa Python 3.11 ou posterior e o código de assinatura revisado.

```sh
python3 scripts/bundle-m1.py "$candidata/melkor-pc-desktop-testado" --pc \
  --host-bin "$ferramentas" --cert "$cert" --key "$chave_rauc" --keyring "$chaveiro" \
  --version "$versao" --output "$bundle"
python3 scripts/channel-pc.py "$candidata/melkor-pc-desktop-testado" "$bundle" --desktop \
  --host-bin "$ferramentas" --keyring "$chaveiro" --key "$chave_canal" \
  --url "$url_https_do_bundle" --output "$manifesto"
```

Antes de promover o canal, execute `make test-installer OUT=… PC_DESKTOP_BUNDLE=…` com a ISO e o bundle assinados e teste a candidata no HP. O run do Actions valida o boot direto do Desktop e a instalação da base. O teste posterior aplica a atualização assinada sobre essa base e exercita a passagem para o Desktop.

Cada execução deve registrar commit, hash da imagem, firmware, acelerador, parâmetros relevantes da VM, prazo, resultado e caminho do log serial. Em falha gráfica, capturar a tela e preservar o disco virtual para diagnóstico. Mencionar expressamente testes pendentes quando o ambiente carecer de firmware, rede, dependências de build ou acesso a virtualização.
