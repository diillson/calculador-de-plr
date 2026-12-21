# Contribuindo

Obrigado por querer melhorar o Calculador de PLR.

## Como propor uma mudança

1. Abra uma issue descrevendo o problema ou a ideia (para correções pequenas, pode ir direto ao PR).
2. Crie uma branch a partir de `develop`.
3. Faça a mudança com testes.
4. Rode `make testar` e `make lint`.
5. Abra o pull request para `develop`.

## Mensagens de commit

Use [Conventional Commits](https://www.conventionalcommits.org/pt-br/): a versão e o changelog são gerados a partir delas.

- `fix: ...` corrige um problema (versão de correção)
- `feat: ...` adiciona uma funcionalidade (versão menor)
- `docs:`, `test:`, `ci:`, `chore:`, `refactor:` não geram release

## Atualizando a tabela de IR da PLR

Quando sair uma nova tabela:

1. Acrescente a nova vigência no início da lista em `internal/plr/tabelas.go`, marque-a como `Atual` e ajuste `IDTabelaAtual`. Tire o `Atual` e o apelido `atual` da anterior.
2. Cite a base legal (medida provisória ou lei) no campo `BaseLegal`.
3. Acrescente casos em `internal/plr/calculo_test.go` com valores conferidos à mão.
4. Atualize as tabelas do `README.md` e a pergunta de tabela em `internal/cli/cli.go`.

O teste `TestTabelasSaoConsistentes` falha se alguma parcela a deduzir não bater com as faixas, o que pega a maioria dos erros de digitação.

## Dashboard web

`make servir` compila o núcleo para WebAssembly e sobe a página em `http://localhost:8080`. A página não deve conter regra de cálculo: tudo vem de `internal/plr` e `internal/cli`.
