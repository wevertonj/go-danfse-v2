# Arquitetura — go-danfse-v2

> Componentes, fluxo, dependências e testes da biblioteca `danfse`.

## Visão geral

`go-danfse-v2` é uma biblioteca Go que gera o DANFSe (Documento Auxiliar da Nota Fiscal de Serviço Eletrônica) em formato PDF a partir de um XML da NFS-e no padrão SPED NFS-e v1.01 (NT 008/2026).

O fluxo de execução é linear e sem estado compartilhado entre chamadas:

```
NFS-e ([]byte) + eventos ([]byte...)
    └─► renderer.Render()                danfse_renderer.go
            ├─► ParseXML()               parser.go
            │       ├─► guardXML()       xmlguard.go   (estrutura e limites)
            │       └─► NFSe (struct tipada)
            ├─► parseAccessKey()         key.go        (chave de acesso)
            ├─► normalizeInvoice()       validate.go   (texto, valores e tpAmb)
            ├─► situacaoDosEventos()     situacao.go   (chave e tipo dos eventos)
            └─► pageWriter + blocos      pdfwriter.go, block_*.go
                    └─► PDF ([]byte) ou erro, nunca os dois
```

---

## Componentes

### 1. Parser (`parser.go`)

Recebe um `[]byte` com o XML da NFS-e, confere a estrutura com `guardXML` e retorna a struct `NFSe` populada, com os valores como vieram.

- Namespace XML reconhecido: `http://www.sped.fazenda.gov.br/nfse`
- Função pública: `ParseXML(data []byte) (*NFSe, error)`
- Todas as structs de domínio (emitente, tomador, serviço, valores, IBS/CBS, etc.) são definidas neste arquivo
- Não há estado global nem cache — cada chamada é independente

Hierarquia principal das structs:

```
NFSe
└── InfNFSe
    ├── Emit        (dados do emitente — CNPJ, endereço, contato)
    ├── Valores     (valores consolidados da NFS-e)
    └── DPS
        └── InfDPS
            ├── Prest   (prestador)
            ├── Toma    (tomador)
            ├── Interm  (intermediário)
            ├── Serv    (serviço prestado + localização)
            ├── IBSCBS  (tributação IBS/CBS — NT 008/2026)
            └── Valores (valores da DPS)
```

### 2. Conferência da entrada

| Arquivo | Papel | Funções centrais |
|---|---|---|
| `xmlguard.go` | Varre os tokens do XML antes do `xml.Unmarshal` e recusa o que ele aceitaria em silêncio (elemento repetido, conteúdo misto, `Id` com prefixo), além de DTD, limites de tamanho e de profundidade. Traduz os erros do decodificador | `guardXML`, `malformedError` |
| `key.go` | Extrai e confere a chave de acesso, monta a URL do QR code e prepara valor recebido para mensagem de erro | `parseAccessKey`, `verificationURL`, `quoteReceived` |
| `validate.go` | Percorre a struct `NFSe` por reflexão: saneia os textos e confere valores, percentuais e `tpAmb` | `normalizeInvoice`, `checkEnvironment` |
| `amount.go` | Lê decimal em centavos `int64`, sem ponto flutuante, e formata em reais | `parseCents`, `formatCents` |
| `text.go` | Saneia texto: espaços, caracteres invisíveis e teto por campo | `sanitizeText`, `isInvisible` |
| `situacao.go` | Lê os eventos, confere raiz, elementos, chave e tipo, resolve a situação da nota e desenha a marca d'água | `situacaoDosEventos`, `eventStatus`, `drawMarcaDagua` |

As recusas, com os limites e as mensagens, estão em [api.md](api.md#recusas).

### 3. Renderer (`danfse_renderer.go`)

Recebe o XML bruto (`[]byte`) da nota e dos eventos, invoca o parser internamente e produz o PDF do DANFSe.

- Interface pública: `DanfseRenderer` com método `Render(xmlData []byte, eventos ...[]byte) ([]byte, error)`
- Construtor: `NewDanfseRenderer() DanfseRenderer`
- Fontes TrueType e logo PNG são embutidos no binário via `//go:embed` (arquivos `fonts/` e `assets/` do módulo). Nenhum arquivo externo é necessário em tempo de execução.
- Usa `signintech/gopdf` para composição do PDF e `skip2/go-qrcode` para o QR Code
- Cada `Render` monta o próprio `blockContext`, passado por valor aos blocos: chamadas simultâneas não compartilham estado mutável
- O leiaute visual segue `docs/layout-guidelines.md`

Cada bloco do documento tem o seu arquivo:

| Arquivo | Blocos |
|---|---|
| `block_header.go` | cabeçalho, chave de acesso e QR code |
| `block_identification.go` | número, competência, DPS, emitente, situação e finalidade |
| `block_parties.go` | prestador, tomador, destinatário e intermediário |
| `block_service.go` | serviço prestado; devolve o deslocamento dos blocos seguintes |
| `block_issqn.go` | tributação municipal |
| `block_federal.go` | tributação federal |
| `block_ibscbs.go` | tributação IBS/CBS |
| `block_totals.go` | valor total da NFS-e |
| `block_complementary.go` | informações complementares e canhoto |

Apoio ao desenho:

| Arquivo | Papel |
|---|---|
| `pdfwriter.go` | `pageWriter`, único acesso ao `gopdf`: guarda o primeiro erro com o nome da parte desenhada, ignora as chamadas seguintes e troca por `□` o caractere que a fonte não tem |
| `fit.go` | corte por largura ou por linhas, com reticências (`fitCell`, `truncText`, `limitLines`), e traço do campo ausente (`ouTraco`) |
| `format.go` | formatação de documentos, endereço e códigos do leiaute |

Funções de formatação internas (não exportadas), em `format.go` salvo indicação:

| Função | Propósito |
|---|---|
| `cmToPt(cm)` | Converte centímetros para pontos (1 cm = 28,34645669 pt); em `danfse_renderer.go` |
| `formatDoc(doc)` | Formata CNPJ (14 posições, inclusive alfanumérico) ou CPF (11 dígitos) com pontuação |
| `formatCEP(cep)` | Formata CEP no padrão `XX.XXX-XXX` |
| `formatCurrency(val)` | Formata valor em reais (`R$ X.XXX,XX`); texto que não é decimal volta como veio |
| `formatMunUF(xMun, cMun, uf)` | Resolve nome do município via `xMun` ou fallback para `ibgeCities[cMun]` |
| `formatTribISSQN(code)` | Decodifica código de tributação ISSQN |
| `formatRegEspTrib(code)` | Decodifica regime especial de tributação |
| `formatTpRetISSQN(code)` | Decodifica tipo de retenção ISSQN |
| `formatTpRetPisCofins(code)` | Decodifica tipo de retenção PIS/COFINS/CSLL |
| `formatOpSimpNac(code)` | Decodifica opção Simples Nacional |
| `formatRegApTribSN(code)` | Decodifica regime de apuração Simples Nacional |
| `formatTpSusp(code)` | Decodifica tipo de suspensão de exigibilidade |
| `formatTribNac(code)` | Formata o código de tributação nacional no padrão `XX.XX.XX` |
| `formatPhone(p)` | Formata telefone de 10 ou 11 dígitos |
| `ufFromIBGE(cMun)` | Deriva a UF do código IBGE do município |
| `formatTpEmit(code)`, `formatCStat(code)`, `formatFinNFSe(code)` | Decodificam emitente, situação e finalidade; em `situacao.go` |

### 4. Tabela IBGE (`ibge.go`)

Mapa `map[string]string` embutido no binário que associa o código IBGE de 7 dígitos ao nome do município. Usado como fallback quando o campo `xMun` não está presente no XML.

- Variável interna: `ibgeCities`
- Atualização via `cmd/update_ibge/main.go` (consulta a API pública do IBGE e sobrescreve `ibge.go`)

### 5. Utilitário de atualização IBGE (`cmd/update_ibge/main.go`)

Programa autônomo (não faz parte da biblioteca). Consulta `https://servicodados.ibge.gov.br/api/v1/localidades/municipios` e regenera `ibge.go` na raiz do módulo.

---

## Dependências externas

| Pacote | Versão | Uso |
|---|---|---|
| `github.com/signintech/gopdf` | v0.40.0 | Renderização do PDF (A4, fontes TrueType, imagens, geometria) |
| `github.com/skip2/go-qrcode` | v0.0.0-20200617195104-da1b6568686e | Geração do QR Code de autenticação da NFS-e |
| `github.com/stretchr/testify` | v1.12.1 | Asserções nos testes (apenas `_test`) |
| `github.com/phpdave11/gofpdi` | v1.0.16 | Indireta, do `gopdf` |
| `github.com/pkg/errors` | v0.9.1 | Indireta, do `gopdf` |
| `go.yaml.in/yaml/v3` | v3.0.5 | Indireta, do `testify` (apenas `_test`) |

Versão mínima do Go: 1.26.0 (`go.mod`).

---

## TDD

1. Escrever o teste do comportamento novo e vê-lo falhar.
2. Escrever o código até ele passar.
3. Rodar `go test ./...` com `poppler-utils` instalado: sem ele, os testes que leem o PDF falham em vez de pular (ver [runbook.md](runbook.md#3-rodar-os-testes)).

Os testes de `danfse_renderer_test.go`, `parser_test.go` e `abuse_test.go` usam só a API pública (pacote `danfse_test`); os demais da raiz testam funções internas (pacote `danfse`). As fixtures ficam em `testdata/` e são sempre fictícias.

| Arquivo | Cobre |
|---|---|
| `danfse_renderer_test.go` | conteúdo e posição dos textos no PDF, marca d'água |
| `abuse_test.go` | entrada hostil, limites, chamadas simultâneas e fuzz (`FuzzRender`) |
| `parser_test.go` | leitura da nota em struct |
| `xmlguard_test.go`, `validate_test.go`, `key_test.go`, `situacao_test.go` | recusas e texto de cada erro |
| `amount_test.go`, `text_test.go`, `format_test.go`, `uf_test.go` | valores, saneamento de texto e formatação |
| `fit_test.go`, `pdfwriter_test.go` | corte de texto, erro de desenho e caractere ausente da fonte |
| `cmd/update_ibge/main_test.go` | gerador da tabela IBGE |

Teste de recusa confere o texto do erro, não só a falha:

```go
func TestParseXML_EmptyDocument(t *testing.T) {
	// Arrange
	document := []byte("")

	// Act
	_, err := danfse.ParseXML(document)

	// Assert
	require.EqualError(t, err, "XML da NFS-e vazio, sem elemento raiz; envie o documento completo")
}
```

> **Regra crítica:** se a implementação nova quebrar testes existentes de outros pacotes, **corrija a implementação, nunca os testes**. Não é permitido reescrever, deletar, comentar, marcar como `t.Skip` ou alterar testes/features que já funcionam para acomodar código novo. Se um teste antigo está realmente errado, **pare e pergunte ao usuário** antes de tocar nele.

---

## Decisões arquiteturais

As decisões de design relevantes estão registradas em `docs/adr/`:

- [ADR-001](adr/001-gopdf-renderizacao.md) — Escolha do `gopdf` para geração do PDF
- [ADR-002](adr/002-ibge-mapa-embutido.md) — Tabela IBGE embutida no binário

---

## Segurança e Cibersegurança

| Vetor | Mitigação |
|---|---|
| XML ambíguo (elemento ou atributo repetido, conteúdo misto) | recusado por `guardXML` antes do `xml.Unmarshal` |
| Consumo excessivo de recursos | tamanho e profundidade conferidos em `xmlguard.go`; quantidade e tamanho dos eventos em `situacao.go`; texto por campo em `text.go` |
| Nota cancelada impressa como válida | evento não reconhecido é erro, nunca descarte |
| Documento incompleto | qualquer falha de desenho faz `Render` devolver erro sem PDF |
| Autenticidade | fora do alcance da biblioteca; ver [api.md](api.md#o-que-a-biblioteca-não-verifica) |

---

## Desenvolvimento & Gotchas

| Gotcha | Impacto | Ação |
|---|---|---|
| Desenho fora do `pageWriter` | erro do `gopdf` se perde e o documento sai incompleto | bloco novo usa só `pageWriter` e chama `begin` com o nome dele |
| `normalizeInvoice` decide o que é valor pelo nome da tag (`v` ou `p` seguido de maiúscula) | campo novo com esse padrão já nasce conferido como decimal | usar na tag o nome exato do leiaute |
| `parseAccessKey` roda antes de `normalizeInvoice` | invertida a ordem, chave com caractere invisível seria limpa e aceita | manter a ordem em `Render` |
| Tipo de evento novo no leiaute | `Render` recusa o evento | incluir em `eventStatus`, com o efeito dele |
