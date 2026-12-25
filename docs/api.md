# API Pública — go-danfse-v2

> Esta biblioteca não expõe endpoints HTTP. Este documento descreve a API Go pública do pacote `danfse`.

---

## Interface `DanfseRenderer`

```go
type DanfseRenderer interface {
    Render(xmlData []byte, eventos ...[]byte) ([]byte, error)
}
```

### `Render(xmlData []byte, eventos ...[]byte) ([]byte, error)`

Recebe o XML bruto de uma NFS-e, mais os documentos de evento vinculados a ela, e retorna o PDF do DANFSe.

**Parâmetros:**

| Nome | Tipo | Descrição |
|---|---|---|
| `xmlData` | `[]byte` | Conteúdo completo do arquivo XML da NFS-e no padrão SPED NFS-e v1.01 |
| `eventos` | `...[]byte` | XMLs de evento vinculados à nota (raiz `<evento>` ou `<pedRegEvento>`). Opcional |

**Retorno:**

| Tipo | Descrição |
|---|---|
| `[]byte` | Bytes do PDF gerado. Os primeiros 5 bytes são sempre `%PDF-` |
| `error` | Não-nil se o XML for inválido, a UF do emitente não for derivável, o QR code falhar, algum evento for ilegível ou pertencer a outra NFS-e, ou a renderização falhar |

**Exemplo:**

```go
pdfBytes, err := renderer.Render(xmlData)
if err != nil {
    log.Fatal(err)
}
os.WriteFile("danfse.pdf", pdfBytes, 0644)
```

#### Eventos e marca d'água

A NT 008/2026 v1.02 (item 2.5) manda carimbar `CANCELADA` ou `SUBSTITUÍDA` na diagonal do DANFSe. Essa situação **não está no XML da NFS-e**: o `cStat` de `infNFSe` descreve a emissão (`100` gerada, `102` decisão judicial/administrativa, `103` avulsa, `107` MEI) e não muda depois que a nota é gerada. Cancelamento e substituição são documentos de evento à parte — daí o parâmetro variádico.

| Evento | Elemento em `infPedReg` | Marca d'água |
|---|---|---|
| Cancelamento de NFS-e | `e101101` | `CANCELADA` |
| Cancelamento de NFS-e por Substituição | `e105102` | `SUBSTITUÍDA` |
| Cancelamento Deferido por Análise Fiscal | `e105104` | `CANCELADA` |
| Cancelamento de NFS-e por Ofício | `e305101` | `CANCELADA` |
| Demais eventos (manifestações, bloqueio, solicitação de análise) | — | nenhuma |

O `chSubstda` de `infDPS/subst` **não** dispara a marca d'água: ele fica na NFS-e substituta, apontando para a substituída.

```go
pdfBytes, err := renderer.Render(xmlNFSe, xmlEventoCancelamento)
```

---

## Construtor `NewDanfseRenderer`

```go
func NewDanfseRenderer() DanfseRenderer
```

Instancia um `DanfseRenderer` com as fontes TrueType e o logo NFS-e embutidos no binário via `//go:embed`. Nenhum arquivo externo é necessário.

**Exemplo mínimo:**

```go
renderer := danfse.NewDanfseRenderer()
```

---

## Função `ParseXML`

```go
func ParseXML(data []byte) (*NFSe, error)
```

Desserializa o XML da NFS-e na struct tipada `NFSe`. Útil quando o consumidor precisa acessar os campos individualmente sem gerar o PDF.

**Parâmetros:**

| Nome | Tipo | Descrição |
|---|---|---|
| `data` | `[]byte` | Conteúdo do XML da NFS-e |

**Retorno:**

| Tipo | Descrição |
|---|---|
| `*NFSe` | Struct populada com todos os campos do documento |
| `error` | Não-nil se o XML for malformado ou não corresponder ao namespace esperado |

---

## Struct `NFSe` (principais campos)

```go
type NFSe struct {
    InfNFSe InfNFSeNode
}

type InfNFSeNode struct {
    ID        string      // Identificador único da NFS-e
    NNFSe     string      // Número da NFS-e
    CLocIncid string      // Código IBGE do município de incidência
    AmbGer    string      // Ambiente gerador: "1" = Produção, "2" = Homologação
    CStat     string      // Situação da emissão: "100" gerada, "102" decisão judicial/adm., "103" avulsa, "107" MEI
    DhProc    string      // Data/hora de processamento (ISO 8601)
    Emit      EmitNode    // Dados do emitente
    Valores   Valores     // Valores consolidados (total líquido, retenções, ISSQN)
    DPS       DPSNode     // Documento de Prestação de Serviço
}
```

Para a hierarquia completa das structs, consulte [docs/architecture.md](architecture.md).

---

## Compatibilidade

| Versão Go | Suporte |
|---|---|
| 1.26+ | Sim (versão mínima exigida pelo `go.mod`) |

O módulo segue o padrão SPED NFS-e **NT 008/2026** (publicada em 05/05/2026). Leiautes de versões anteriores podem ser parcialmente compatíveis, mas não são cobertos pelos testes.
