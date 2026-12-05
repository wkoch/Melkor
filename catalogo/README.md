# Repositório de receitas do Melkor

O repositório `Melkor-Recipes` usa `main` para as receitas revisadas. Cada aplicativo tem um JSON em `recipes/<nome>.json`. O workflow `validar-receitas.yml` fica em `.github/workflows/` do repositório de receitas, onde é mantido. Este checkout não tem uma cópia dele. A CI usa um arquivo de fontes fixado por SHA-256 em uma pré-release do próprio catálogo. Com o token de leitura do job ela baixa somente esse arquivo, compila o CLI e testa as receitas alteradas no PR.

O primeiro catálogo pode ser inicializado com [a receita validada do Nushell](../apps/recipes/nushell.json).

A receita descreve a origem oficial, a fonte HTTPS e seu SHA-256, a versão, a toolchain, a imagem OCI por digest, os comandos de build e teste e os executáveis a instalar. O campo opcional `defaults` associa caminhos relativos a conteúdos de configuração reutilizáveis. O launcher disponibiliza esses arquivos em `XDG_CONFIG_DIRS` para aplicativos que leem essa variável. Preferências pessoais ficam em `XDG_CONFIG_HOME`, que tem prioridade para esses aplicativos. Envie ao GitHub só os defaults do aplicativo.

### Atualizar o validador da CI

Com `make test` e `make tools` concluídos no Melkor, empacote a árvore revisada de `apps/`. Publique `melkor-cli.tar.gz` em uma nova pré-release, com tag da forma `ci-validador-v0.1.0`. Registre no corpo da pré-release o commit ou a procedência da árvore de fontes. A tag e o hash do arquivo devem ser configurados nas variáveis `MELKOR_VALIDADOR_TAG` e `MELKOR_VALIDADOR_SHA256` do catálogo. [Permissões de leitura dos workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#permissions)

```sh
mkdir -p out/catalogo-validador
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner \
    -czf out/catalogo-validador/melkor-cli.tar.gz apps
sha256sum out/catalogo-validador/melkor-cli.tar.gz
```

## Publicar uma versão assinada

Depois de aprovar o PR e integrar o commit em `main`, assine uma tag com a chave de publicação SSH e envie a tag ao GitHub. Use uma chave dedicada e distribua o arquivo local de assinantes autorizados por um canal em que você confia. O arquivo tem um principal seguido da chave pública. [Tags assinadas no Git](https://git-scm.com/docs/git-tag) · [Arquivo de assinantes autorizados](https://git-scm.com/docs/git-config#Documentation/git-config.txt-gpgsshallowedSignersFile)

```sh
git -c gpg.format=ssh -c user.signingkey="$CHAVE_DE_PUBLICACAO" \
    tag -s v0.1.0 -m 'Catálogo Melkor v0.1.0' "$COMMIT_APROVADO"
git push origin refs/tags/v0.1.0
```

O [catálogo v0.1.0](https://github.com/wkoch/Melkor-Recipes/tree/v0.1.0) contém o Nushell 0.117.0. Da raiz de um checkout confiável do Melkor, execute os comandos abaixo no host com Go, Git, OpenSSH e Podman rootless. O arquivo [allowed_signers](allowed_signers) fixa a chave pública usada para verificar a tag.

```sh
make tools
out/tools/melkor catalogo sincronizar https://github.com/wkoch/Melkor-Recipes.git v0.1.0 ./catalogo/allowed_signers
out/tools/melkor instalar nushell
```

A instalação consulta a versão sincronizada no perfil. O fluxo com Podman ainda é executado no host de desenvolvimento.
