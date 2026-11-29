# stardew-saves · desktop

[![Quality gate status](https://sonarcloud.io/api/project_badges/measure?project=sd-saves_sd-saves-desktop&metric=alert_status&token=70e8e34b608c4e1096a55a65f7c6286bf818ab2e)](https://sonarcloud.io/summary/new_code?id=sd-saves_sd-saves-desktop)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=sd-saves_sd-saves-desktop&metric=coverage&token=70e8e34b608c4e1096a55a65f7c6286bf818ab2e)](https://sonarcloud.io/summary/new_code?id=sd-saves_sd-saves-desktop)
[![Reliability Rating](https://sonarcloud.io/api/project_badges/measure?project=sd-saves_sd-saves-desktop&metric=reliability_rating&token=70e8e34b608c4e1096a55a65f7c6286bf818ab2e)](https://sonarcloud.io/summary/new_code?id=sd-saves_sd-saves-desktop)

Sincronização dos seus saves de Stardew Valley com o Google Drive.

> **Projeto de fã, não oficial.** Sem vínculo, patrocínio ou endosso da ConcernedApe LLC.
> Stardew Valley® é marca registrada da ConcernedApe LLC.

> **Status:** em desenvolvimento. Login OAuth com o Google funcionando; sincronização de saves, pipelines e testes ainda por fazer.

## Projetos relacionados

| Projeto | Descrição | Stack |
|---|---|---|
| **desktop** (este) | Aplicação desktop | Go |
| [android](https://github.com/<org>/android) | Aplicativo Android | Kotlin |

## Requisitos

- Go 1.24 ou superior
- Linux com `xdg-open` (usado para abrir o navegador no login)
- Um projeto no Google Cloud com a Google Drive API habilitada
## Configuração do Google Cloud

1. Acesse o [Google Cloud Console](https://console.cloud.google.com/) e crie (ou selecione) um projeto.
2. Em **APIs e serviços → Biblioteca**, habilite a **Google Drive API**.
3. Em **APIs e serviços → Tela de consentimento OAuth**, configure o app e adicione sua conta como **usuário de teste**.
4. Em **APIs e serviços → Credenciais**, crie um **ID do cliente OAuth** do tipo **App para computador (Desktop app)**.
5. Baixe o JSON gerado e salve como `credentials.json` na pasta de configuração do app:
```bash
mkdir -p ~/.config/stardew-saves
mv ~/Downloads/client_secret_*.json ~/.config/stardew-saves/credentials.json
```

> **Atenção:** enquanto o app estiver com status **Testing** na tela de consentimento, o Google expira os refresh tokens em 7 dias, exigindo novo login. Para uso contínuo, publique o app (status **In production**).

## Como rodar

```bash
git clone git@github.com:<org>/desktop.git
cd desktop
make setup   # configura os git hooks
go mod tidy
go run .
```

Na primeira execução, o navegador abre para você autorizar o acesso ao Drive. Depois disso, o token fica salvo e as próximas execuções não pedem login.

## Como funciona a autenticação

- O login usa o fluxo OAuth 2.0 para apps instalados: um servidor temporário sobe em `127.0.0.1` numa porta aleatória para receber o callback do Google.
- O fluxo usa `state` aleatório (proteção contra CSRF) e **PKCE**.
- O token é renovado automaticamente quando expira, e a versão renovada é salva em disco.
- O escopo usado é `drive.file`: o app só enxerga os arquivos que ele mesmo criou. **Seus outros arquivos do Drive ficam inacessíveis para o app.**
### Arquivos locais

| Arquivo | Conteúdo | Permissão |
|---|---|---|
| `~/.config/stardew-saves/credentials.json` | Credenciais do cliente OAuth | — |
| `~/.config/stardew-saves/token.json` | Access token e refresh token | `0600` |

Para **trocar de conta** ou forçar novo login, apague o token:

```bash
rm ~/.config/stardew-saves/token.json
```

## Estrutura

```
.
├── main.go
└── internal/
    └── drive/
        ├── auth.go    # config, carga/salvamento do token e client autenticado
        └── login.go   # fluxo de login no navegador (callback, state, PKCE)
```

## Roadmap

- [x] Login OAuth com o Google
- [ ] Localizar a pasta de saves do jogo (`~/.config/StardewValley/Saves` no Linux)
- [ ] Enviar saves para o Drive
- [ ] Baixar saves do Drive
- [ ] Novo login automático quando o refresh token for revogado (`invalid_grant`)
- [ ] Testes automatizados
- [ ] Pipeline de CI
- [ ] Suporte a Windows
- [ ] Internacionalização (i18n)
- [ ] Pipeline de release com binários para download
## Aviso legal

Este é um projeto independente, gratuito e de código aberto, feito por fãs. Não é afiliado, patrocinado nem endossado pela ConcernedApe LLC.

Stardew Valley® e ConcernedApe™ são marcas da ConcernedApe LLC. Este projeto não usa logotipos, arte, sprites ou outros recursos do jogo; o nome do jogo é usado apenas para indicar compatibilidade.

Os saves sincronizados pertencem a você e ficam armazenados na sua própria conta do Google Drive.
 