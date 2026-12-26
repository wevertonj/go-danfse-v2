# Arquitetura — go-danfse-v2

> Componentes, fluxo, dependências e testes da biblioteca `danfse`.

> Verificação: `grep -oE '[A-Za-z0-9_/-]+\.(go|md|mod|xml)\b' docs/architecture.md | sort -u | while read -r f; do [ -e "$f" ] || [ -e "docs/$f" ] || [ -e "testdata/$f" ] || echo "falta: $f"; done; go test . -run 'TestAdoptOlderNames|TestDomainDescriptions'`

## Visão geral

`go-danfse-v2` é uma biblioteca Go que gera o DANFSe (Documento Auxiliar da Nota Fiscal de Serviço Eletrônica) em formato PDF a partir de um XML da NFS-e no padrão nacional SPED (NT 008/2026). Lê os nomes do leiaute v1.02 e aceita os [nomes e posições anteriores](#nomes-e-posições-anteriores).

O fluxo de execução é linear e sem estado compartilhado entre chamadas:

```
NFS-e ([]byte) + eventos ([]byte...)
    └─► renderer.Render()                   danfse_renderer.go
            ├─► ParseXML()                  parser.go
            │       ├─► guardXML()          xmlguard.go    (1. varredura: estrutura e limites)
            │       ├─► xml.Unmarshal()     model*.go      (2. leitura em NFSe)
            │       └─► adoptOlderNames()   normalize.go   (3. normalização: nomes e posições anteriores)
            ├─► parseAccessKey()            key.go         (4. conferência: chave de acesso)
            ├─► normalizeInvoice()          validate.go    (4. conferência: texto, valores e tpAmb)
            ├─► calculate()                 calc.go        (5. cálculo: somas que o XML não traz)
            ├─► situacaoDosEventos()        situacao.go    (6. conferência: eventos)
            ├─► arrange()                   layout.go      (7. posições de cada bloco e linha)
            └─► pageWriter + blocos         pdfwriter.go, block_*.go
                    └─► PDF ([]byte) ou erro, nunca os dois
```

---

## Componentes

### 1. Leitura (`parser.go` e o modelo)

`ParseXML(data []byte) (*NFSe, error)` faz, nesta ordem, `guardXML`, `xml.Unmarshal` e `adoptOlderNames`. Os valores não são conferidos nem saneados. Sem estado global: cada chamada é independente.

| Arquivo | Papel |
|---|---|
| `parser.go` | `ParseXML` |
| `model.go` | `NFSe`, `InfNFSeNode`, `EmitNode`, `EnderNacNode`, `EnderExtNode` e `Valores` (valores calculados da nota) |
| `model_dps.go` | a DPS: `InfDPSNode`, prestador, tomador, intermediário, destinatário, serviço, `ValoresDPS` e documentos de ajuste da base |
| `model_ibscbs.go` | `IBSCBSNode` (declarado na DPS) e `NFSeIBSCBSNode` (calculado pelo sistema emissor, ao lado da DPS) |
| `model_special.go` | imóvel, bens móveis e condomínios |
| `normalize.go` | preenche o campo atual a partir do nome ou da posição anterior |
| `party.go` | visão única de prestador, tomador, destinatário e intermediário, usada no desenho: documento, endereço, telefone e complemento do prestador com o emitente quando o documento é o mesmo |

- Namespace reconhecido: `http://www.sped.fazenda.gov.br/nfse`
- Campo lido não é campo impresso: ver [Desenvolvimento & Gotchas](#desenvolvimento--gotchas)

Árvore das structs (`[]` = lista):

```
NFSe
└── InfNFSe
    ├── Emit
    ├── Valores                     valores calculados, inclusive VCalcAjusteBCISSQN
    ├── IBSCBS                      calculado pelo sistema emissor
    │   ├── CLocalidadeIncid, XLocalidadeIncid
    │   ├── Valores                 base, ajustes, receita bruta SN; UF, Mun, Fed
    │   └── TotCIBS                 VTotNF, GIBS, GCBS, GTribSN
    └── DPS
        └── InfDPS                  inclusive FinNFSe, TpNFSeDebito, TpNFSeCredito, IndDest
            ├── Subst
            ├── Prest               inclusive RegTrib
            ├── Toma
            ├── Dest                destinatário
            ├── Interm
            ├── Serv
            │   ├── LocPrest, Obra, CServ
            │   ├── ComExt          NDUIMP, NDUE
            │   ├── AtvEvento
            │   └── InfoCompl       inclusive GItemPed
            ├── IBSCBS              declarado na DPS
            │   ├── CIndOp
            │   ├── Imovel          GLocacao, GUnidImob[]
            │   ├── BensMoveis[]
            │   ├── Condominios     GCobranca[], GDesconto[]
            │   └── Valores, TotCIBS
            └── Valores
                ├── VServPrest, VDescCondIncond
                ├── Trib            TotTrib, TribMun, TribFed
                ├── VAjusteBC       Documentos.DocAjusteBC[]
                └── VDedRed         Documentos.DocDedRed[]   (anterior)
```

### Nomes e posições anteriores

Caminhos a partir de `infNFSe`. O que `adoptOlderNames` aceita:

| Anterior | Atual | Unidade copiada |
|---|---|---|
| `DPS/infDPS/IBSCBS/finNFSe` | `DPS/infDPS/finNFSe` | campo |
| `DPS/infDPS/IBSCBS/indDest` | `DPS/infDPS/indDest` | campo |
| `DPS/infDPS/IBSCBS/dest` | `DPS/infDPS/dest` | grupo |
| `DPS/infDPS/serv/comExt/nDI` | `DPS/infDPS/serv/comExt/nDUIMP` | campo |
| `DPS/infDPS/serv/comExt/nRE` | `DPS/infDPS/serv/comExt/nDUE` | campo |
| `DPS/infDPS/IBSCBS/valores/trib/gIBSCBS` (`CST`, `cClassTrib`) | `DPS/infDPS/IBSCBS/valores/trib` (`CST`, `cClassTrib`) | par |
| `DPS/infDPS/valores/vDedRed` (`pDR`, `vDR`, `documentos/docDedRed/tpDedRed`) | `DPS/infDPS/valores/vAjusteBC` (`pAjusteBCISSQN`, `vAjusteBCISSQN`, `documentos/docAjusteBC/tpAjusteBC`) | grupo; `vDR` fica de fora quando há `valores/vCalcDR` |
| `valores/vCalcDR` | `valores/vCalcAjusteBCISSQN` | campo |
| `IBSCBS/valores/vCalcReeRepRes` | `IBSCBS/valores/vCalcAjusteBCIBSCBS` | campo |
| `IBSCBS/valores/vCalcDedRedIBSCBS` | `IBSCBS/valores/vCalcAjusteBCLocImoveis` | campo |
| `DPS/infDPS/IBSCBS/cLocalidadeIncid`, `xLocalidadeIncid` | `IBSCBS/cLocalidadeIncid`, `xLocalidadeIncid` | par |
| `DPS/infDPS/IBSCBS`: `valores` (`vBC`, `vCalcReeRepRes`, alíquotas de `uf`, `mun` e `fed`) e `totCIBS` (`vTotNF`, `vIBSTot`, `vIBSUF`, `vIBSMun`, `vCBS`) | `IBSCBS`: `valores` (`vCalcReeRepRes` vai para `vCalcAjusteBCIBSCBS`) e `totCIBS` | grupo (`valores` e `totCIBS` juntos) |

| Situação | Resultado |
|---|---|
| Só o anterior | o atual recebe o valor; o anterior continua preenchido |
| Os dois, `campo` | o atual vence |
| Os dois, `grupo` ou `par` | qualquer campo (ou item de lista) no atual impede a cópia inteira, inclusive do que falta nele |
| Atual só com espaços ou caracteres invisíveis | conta como ausente |
| Decimal anterior inválido | não é copiado; `Render` o recusa pelo caminho anterior, mesmo com o atual presente |

O endereço de `dest` e `interm` escrito fora de `end` (`cMun`, `xMun`, `UF`, `CEP`) não passa por `normalize.go`: `party.go` o usa só no desenho, quando `end` não traz endereço nacional nem exterior.

### 2. Conferência da entrada

| Arquivo | Papel | Funções centrais |
|---|---|---|
| `xmlguard.go` | Varre os tokens do XML antes do `xml.Unmarshal` e recusa o que ele aceitaria em silêncio (elemento repetido, conteúdo misto, `Id` com prefixo), além de DTD, limites de tamanho e de profundidade. Traduz os erros do decodificador | `guardXML`, `malformedError` |
| `key.go` | Extrai e confere a chave de acesso, monta a URL do QR code e prepara valor recebido para mensagem de erro | `parseAccessKey`, `verificationURL`, `quoteReceived` |
| `validate.go` | Percorre a struct `NFSe` por reflexão: saneia os textos e confere valores, percentuais e `tpAmb` | `normalizeInvoice`, `checkEnvironment` |
| `amount.go` | Lê decimal em centavos `int64`, sem ponto flutuante, soma com recusa de estouro e formata em reais e em percentual | `parseCents`, `sumCents`, `formatCents`, `formatPercent` |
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
- `modelOf` escolhe uma vez, pelo `cTribNac`, entre o DANFSe Padrão e o Especial; os blocos recebem o modelo pelo `blockContext`
- O leiaute visual segue `docs/layout-guidelines.md`

Cada bloco do documento tem o seu arquivo:

| Arquivo | Blocos |
|---|---|
| `block_header.go` | cabeçalho, chave de acesso e QR code |
| `block_identification.go` | número, competência, DPS, emitente, situação e finalidade |
| `block_parties.go` | prestador, tomador, destinatário e intermediário |
| `block_service.go` | serviço prestado, só no Padrão |
| `block_issqn.go` | tributação municipal, só no Padrão |
| `block_operation.go` | operação ou fornecimento, só no Especial |
| `block_property.go` | imóveis objeto da operação, só no Especial |
| `block_goods.go` | bens móveis objeto da operação, só no Especial |
| `block_condominium.go` | cobranças e descontos de condomínio, só no Especial |
| `block_federal.go` | tributação federal |
| `block_ibscbs.go` | tributação IBS/CBS |
| `block_simples.go` | IBS e CBS no Simples Nacional |
| `block_totals.go` | valor total da NFS-e |
| `block_complementary.go` | informações complementares e canhoto |

Apoio ao desenho:

| Arquivo | Papel |
|---|---|
| `calc.go` | soma em centavos o que o XML não traz pronto: contribuições sociais retidas, PIS/COFINS próprio, ajustes da base, total de IBS e CBS e valor líquido com IBS/CBS (`calculate`); valor ausente é diferente de zero (`amount`) |
| `layout.go` | posições da página, sem PDF: blocos e linhas do modelo (`standardSheet`), o que sai quando falta dado e o que se cede quando falta espaço (`arrange`) |
| `layout_special.go` | posições do DANFSe Especial (`specialSheet`) e quantos registros cada lista mostra |
| `pdfwriter.go` | `pageWriter`, único acesso ao `gopdf`: guarda o primeiro erro com o nome da parte desenhada, ignora as chamadas seguintes e troca por `□` o caractere que a fonte não tem |
| `fit.go` | corte por largura, com reticências (`fitCell`, `truncText`), quebra entre palavras com teto de linhas e a contagem delas (`limitLines`, `countLines`), corte do nome e, no exterior, da região em campo de lugar (`place`), sem perder UF nem país, e traço do campo ausente (`ouTraco`) |
| `complementary.go` | itens das informações complementares, na ordem da NT, e linha dos totais aproximados dos tributos; o corte começa pelo texto do emitente |
| `format.go` | formatação de documentos, CEP, telefone, município e valores |
| `domains.go` | descrições dos códigos do leiaute |

Funções de formatação internas (não exportadas), em `format.go` salvo indicação:

| Função | Propósito |
|---|---|
| `cmToPt(cm)` | Converte centímetros para pontos (1 cm = 28,34645669 pt); em `danfse_renderer.go` |
| `formatDoc(doc)` | Formata CNPJ (14 posições, inclusive alfanumérico) ou CPF (11 dígitos) com pontuação |
| `formatCEP(cep)` | Formata CEP no padrão `XX.XXX-XXX` |
| `formatCurrency(val)` | Formata valor em reais (`R$ X.XXX,XX`); texto que não é decimal volta como veio |
| `formatMunUF(xMun, cMun, uf)` | Devolve o lugar (`place`): nome por `xMun` ou `ibgeCities[cMun]`, UF informada ou a do código |
| `formatTribNac(code)` | Formata o código de tributação nacional no padrão `XX.XX.XX` |
| `formatPhone(p)` | Formata telefone de 10 ou 11 dígitos |
| `ufFromIBGE(cMun)` | Deriva a UF do código IBGE do município |

Descrições de domínio, em `domains.go`. Código fora do domínio volta como veio; campo ausente volta vazio.

| Funções | Uso no PDF hoje |
|---|---|
| `formatTpEmit`, `formatCStat`, `formatFinNFSe`, `formatOpSimpNac`, `formatRegApTribSN`, `formatRegApIBSCBSSN`, `formatCAtvSN`, `formatTribISSQN`, `formatRegEspTrib`, `formatTpImunidade`, `formatTpSusp`, `formatTpBM`, `formatTpRetISSQN`, `formatTpRetPisCofins`, `formatAmbGer`, `formatTpAmb`, `formatCNaoNIF`, `formatTpCobranca`, `formatTpDesconto` | chamadas pelo desenho |
| `formatTpNFSeDebito`, `formatTpNFSeCredito` | ainda não chamadas |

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

São do pacote `danfse_test` os testes `abuse_test.go`, `block_condominium_test.go`, `block_federal_test.go`, `block_goods_test.go`, `block_header_test.go`, `block_ibscbs_test.go`, `block_identification_test.go`, `block_issqn_test.go`, `block_operation_test.go`, `block_parties_test.go`, `block_property_test.go`, `block_service_test.go`, `block_simples_test.go`, `block_totals_test.go`, `complementary_test.go`, `danfse_renderer_test.go`, `helpers_test.go`, `layout_draw_test.go`, `layout_special_draw_test.go`, `parser_test.go`, `party_test.go`, `place_test.go`, `render_special_test.go` e `render_v21_test.go`; os demais da raiz são do pacote `danfse`. `export_test.go` expõe aos externos `RenderChanged` e `ComposeInfo`. As fixtures ficam em `testdata/` e são sempre fictícias.

| Arquivo | Cobre |
|---|---|
| `danfse_renderer_test.go` | conteúdo e posição dos textos no PDF, marca d'água |
| `render_v21_test.go` | página inteira: posição de cada rótulo, margem da borda, sem sobreposição, palavra partida nem palavra fora da borda |
| `layout_test.go` | posições sem PDF: blocos e linhas ausentes, descrição elástica e falta de espaço |
| `layout_draw_test.go` | sombreamento, linhas e textos desenhados por página |
| `block_header_test.go` | cabeçalho, ambiente, município, estilos, chave e QR code |
| `block_identification_test.go`, `block_parties_test.go`, `block_service_test.go`, `block_issqn_test.go`, `block_federal_test.go`, `block_ibscbs_test.go`, `block_simples_test.go`, `block_totals_test.go` | campos e posições de cada bloco |
| `place_test.go` | corte do nome em campo de lugar |
| `complementary_test.go` | itens, totais dos tributos e cortes das informações complementares |
| `calc_test.go` | somas, ajustes, linha de PIS/COFINS e recusas do cálculo |
| `abuse_test.go` | entrada hostil, limites, chamadas simultâneas e fuzz (`FuzzRender`) |
| `parser_test.go` | leitura da nota em struct |
| `model_dps_test.go`, `model_ibscbs_test.go`, `model_special_test.go` | grupos da DPS, do IBS/CBS calculado e de imóvel, bens móveis e condomínios: leitura, listas, campo ausente ou vazio, repetição e recusa |
| `normalize_test.go` | nomes e posições anteriores |
| `party_test.go` | documentos, endereço, telefone e identificação das quatro pessoas |
| `domains_test.go` | descrições de domínio |
| `helpers_test.go`, `export_test.go` | apoio, sem casos de teste: leitura do texto do PDF e troca da descrição do serviço; acesso a funções internas |
| `xmlguard_test.go`, `validate_test.go`, `key_test.go`, `situacao_test.go` | recusas e texto de cada erro |
| `amount_test.go`, `text_test.go`, `format_test.go`, `uf_test.go` | valores, saneamento de texto e formatação |
| `fit_test.go`, `pdfwriter_test.go` | corte de texto e quebra entre palavras, erro de desenho e caractere ausente da fonte |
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
- [ADR-003](adr/003-go-qrcode.md) — Permanência do `go-qrcode` para o QR Code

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
| Campo lido não é campo impresso: imóvel, bens móveis, condomínios e outros grupos novos | o PDF sai sem eles | campo novo no modelo não implica bloco no desenho |
| `normalizeInvoice` (`validate.go`) não é a normalização de `normalize.go` | a primeira confere e saneia; a segunda só copia nomes anteriores | manter `adoptOlderNames` dentro de `ParseXML`, depois do `xml.Unmarshal` |
| `normalizeInvoice` decide o que é valor pelo nome da tag (`v` ou `p` seguido de maiúscula) | campo novo com esse padrão já nasce conferido como decimal | usar na tag o nome exato do leiaute |
| `parseAccessKey` roda antes de `normalizeInvoice` | invertida a ordem, chave com caractere invisível seria limpa e aceita | manter a ordem em `Render` |
| Tipo de evento novo no leiaute | `Render` recusa o evento | incluir em `eventStatus`, com o efeito dele |
