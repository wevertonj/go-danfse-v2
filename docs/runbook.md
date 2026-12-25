# Runbook — go-danfse-v2

> Procedimentos operacionais para manutenção e uso da biblioteca.

---

## 1. Atualizar a tabela de municípios IBGE

Execute quando o IBGE publicar novos códigos ou renomear municípios.

A partir da **raiz do repositório**:

```bash
go run ./cmd/update_ibge/main.go
```

O script consulta `https://servicodados.ibge.gov.br/api/v1/localidades/municipios`, regenera `ibge.go` na raiz do módulo e encerra. Verifique o diff antes de commitar:

```bash
git diff ibge.go
```

Após validar, commite o arquivo atualizado:

```bash
git add ibge.go
git commit -m "chore: atualizar tabela IBGE"
```

---

## 2. Trocar ou atualizar fontes TrueType

As fontes são embutidas no binário via `//go:embed` a partir dos arquivos `fonts/LiberationSans-Regular.ttf` e `fonts/LiberationSans-Bold.ttf`. Para substituí-las:

1. Substitua os arquivos `.ttf` em `fonts/`
2. Recompile a biblioteca
3. Execute os testes para confirmar que o PDF continua sendo gerado corretamente:

```bash
go test ./...
```

Caractere que a nova fonte não tiver sai como `□` no PDF, inclusive letra acentuada; a fonte precisa ter o próprio `□`, o que `pdfwriter_test.go` confere. Verifique visualmente com `examples/basic/main.go`.

---

## 3. Rodar os testes

Pré-requisito: o pacote `poppler-utils`, que traz `pdftotext` (texto e posição), `pdftohtml` (fonte, tamanho e cor), `pdfimages` (QR code) e `pdftoppm` (imagem da página). Sem ele os testes que leem o PDF **falham**, não pulam.

```bash
sudo apt install poppler-utils   # Debian e Ubuntu
pdftotext -v
pdfimages -v
```

```bash
go test ./...
```

Os testes utilizam as fixtures de `testdata/`, todas fictícias. Nenhuma rede ou serviço externo é necessário.

Para rodar com saída detalhada:

```bash
go test -v ./...
```

Para procurar entrada que derrube o `Render` (fuzz, não precisa do Poppler):

```bash
go test . -run '^$' -fuzz=FuzzRender -fuzztime=30s
```

Se o fuzz falhar, o Go grava a entrada em `testdata/fuzz/FuzzRender/`, e ela passa a rodar com `go test`. Corrija a causa e confira que o arquivo não contém dado real antes de commitar.

> **Regra crítica:** se a implementação nova quebrar testes existentes de outros pacotes, **corrija a implementação, nunca os testes**. Não é permitido reescrever, deletar, comentar, marcar como `t.Skip` ou alterar testes/features que já funcionam para acomodar código novo. Se um teste antigo está realmente errado, **pare e pergunte ao usuário** antes de tocar nele.

---

## 4. Gerar o PDF de exemplo (smoke test visual)

A partir da raiz do repositório:

```bash
go run examples/basic/main.go
```

O arquivo `preview.pdf` é gerado no diretório de trabalho. Abra-o em qualquer visualizador de PDF para conferir o leiaute visualmente.

---

## 5. Adicionar suporte a um novo campo da NFS-e

1. Identifique o campo no schema SPED NFS-e v1.01 (namespace `http://www.sped.fazenda.gov.br/nfse`)
2. Adicione o campo na struct correspondente em `model.go`, `model_dps.go`, `model_ibscbs.go` ou `model_special.go`, com a tag XML correta
3. Adicione a renderização do campo no arquivo do bloco (`block_*.go`, ver [architecture.md](architecture.md#3-renderer-danfse_renderergo)), com `fitCell`, seguindo as posições definidas em `docs/layout-guidelines.md`
4. Se o campo puder repetir no leiaute, inclua-o em `isRepeatable` (`xmlguard.go`); sem isso, a segunda ocorrência é recusada
5. Adicione ou atualize o caso de teste em `parser_test.go` ou `danfse_renderer_test.go`
6. Se a mudança alterar o fluxo de execução ou a dependência entre componentes, atualize `docs/architecture.md`

---

## 6. Publicar nova versão do módulo

```bash
git tag v2.x.y
git push origin v2.x.y
```

Não há pipeline de CI configurado neste repositório. A validação é feita localmente com `go test ./...` antes do tag.

---

## Segurança e Cibersegurança

| Vetor | Regra |
|---|---|
| Dado de cliente no repositório | XML, PDF e certificado reais nunca são commitados; fixture e entrada de fuzz são fictícias |
| Tabela IBGE adulterada ou incompleta | conferir `git diff ibge.go` antes de commitar |

---

## Desenvolvimento & Gotchas

| Gotcha | Impacto | Ação |
|---|---|---|
| `poppler-utils` ausente | testes que leem o PDF falham com `pdftotext is required` ou `(poppler-utils) is required` | instalar o pacote |
| `-fuzz` sem `-run '^$'` | a suíte inteira roda antes do fuzz | usar o comando da seção 3 |
| `examples/basic/main.go` lê `testdata/` por caminho relativo | falha fora da raiz do repositório | rodar a partir da raiz |
