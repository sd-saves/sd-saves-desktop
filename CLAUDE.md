# CLAUDE.md

## Commits

- Nunca adicionar a linha `Co-Authored-By` nas mensagens de commit.
- Nunca fazer `git push` sem ser explicitamente solicitado.

## Pull Requests

- Títulos e descrições de PR devem ser escritos em inglês.
- Nunca incluir a linha `🤖 Generated with Claude Code` nem qualquer atribuição similar nas descrições de PR.

## Branches

- Sempre fazer `git pull` na branch principal (`main`) antes de criar uma nova branch.

## Internacionalização (i18n)

- Nunca adicionar strings visíveis ao usuário hardcoded no código.
- Toda string exibida ao usuário deve usar `locale.T("message_id", ...)` do pacote `internal/locale`.
- Ao adicionar uma nova mensagem, incluir a tradução em todos os arquivos de locale (`internal/locale/locales/active.*.toml`).
