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

Recebe o XML bruto de uma NFS-e, mais os documentos de evento vinculados a ela, e retorna o PDF do DANFSe, no modelo que a nota pede (ver [Escolha do modelo](#escolha-do-modelo)).

**Parâmetros:**

| Nome | Tipo | Descrição |
|---|---|---|
| `xmlData` | `[]byte` | Conteúdo completo do arquivo XML da NFS-e no padrão SPED NFS-e v1.02; os nomes e as posições anteriores aceitos estão em [architecture.md](architecture.md#nomes-e-posições-anteriores) |
| `eventos` | `...[]byte` | XMLs dos eventos registrados da nota (raiz `<evento>`), um documento por argumento. O pedido sozinho (raiz `<pedRegEvento>`) é recusado. Opcional; argumento vazio ou `nil` é erro |

**Retorno:**

| Tipo | Descrição |
|---|---|
| `[]byte` | Bytes do PDF gerado. Os primeiros 5 bytes são sempre `%PDF-` |
| `error` | Não-nil se a nota ou algum evento for recusado (ver [Recusas](#recusas)) ou se o desenho falhar. Nesse caso o `[]byte` é `nil`: nunca sai documento parcial |

O mesmo `DanfseRenderer` pode ser usado por várias goroutines ao mesmo tempo.

**Exemplo:**

```go
pdfBytes, err := renderer.Render(xmlData)
if err != nil {
    log.Fatal(err)
}
if err := os.WriteFile("danfse.pdf", pdfBytes, 0o600); err != nil {
    log.Fatal(err)
}
```

#### Escolha do modelo

O modelo sai do código de tributação nacional da nota (`infDPS/serv/cServ/cTribNac`), já sem espaços. Não há parâmetro nem opção para escolhê-lo.

| `cTribNac` | Modelo impresso |
|---|---|
| começa por `99` (operação não sujeita ao ISSQN) | DANFSe Especial v1.0, com a operação, os imóveis, os bens móveis e os condomínios |
| qualquer outro, inclusive ausente | DANFSe v2.1 (Padrão) |

O Especial não imprime o município do emitente, o ambiente gerador, a inscrição municipal nem o ISSQN. Listas longas mostram os primeiros registros e `(...)`: até 5 unidades imobiliárias, 10 bens móveis, 5 cobranças e 5 descontos, ou menos quando falta espaço na página. O leiaute dos dois está em [layout-guidelines.md](layout-guidelines.md#danfse-especial-v10).

#### Eventos e marca d'água

A NT 008/2026 v1.03.01 (item 2.5) manda carimbar `CANCELADA` ou `SUBSTITUÍDA` na diagonal do DANFSe. Essa situação **não está no XML da NFS-e**: o `cStat` de `infNFSe` descreve a emissão (`100` gerada, `102` decisão judicial/administrativa, `103` avulsa, `107` MEI) e não muda depois que a nota é gerada. Cancelamento e substituição são documentos de evento à parte — daí o parâmetro variádico.

| Evento | Elemento em `infPedReg` | Marca d'água |
|---|---|---|
| Cancelamento de NFS-e | `e101101` | `CANCELADA` |
| Cancelamento de NFS-e por Substituição | `e105102` | `SUBSTITUÍDA` |
| Cancelamento Deferido por Análise Fiscal | `e105104` | `CANCELADA` |
| Cancelamento de NFS-e por Ofício | `e305101` | `CANCELADA` |
| Solicitação de Análise Fiscal para Cancelamento | `e101103` | nenhuma |
| Cancelamento Indeferido por Análise Fiscal | `e105105` | nenhuma |
| Confirmação do prestador, do tomador, do intermediário e tácita | `e202201`, `e203202`, `e204203`, `e205204` | nenhuma |
| Rejeição do prestador, do tomador e do intermediário | `e202205`, `e203206`, `e204207` | nenhuma |
| Anulação da Rejeição | `e205208` | nenhuma |
| Bloqueio e desbloqueio por ofício | `e305102`, `e305103` | nenhuma |
| Qualquer outro tipo | | **erro**: o tipo pode ser um cancelamento que esta versão não conhece |

Com mais de um evento, `SUBSTITUÍDA` prevalece sobre `CANCELADA`. O `chNFSe` do evento é aceito com ou sem o prefixo `NFS`.

Da raiz até `infPedReg`, só são aceitos os elementos do leiaute:

| Grupo | Elementos aceitos |
|---|---|
| `evento` | `infEvento`, `Signature` |
| `infEvento` | `verAplic`, `ambGer`, `nSeqEvento`, `dhProc`, `nDFSe`, `emitRepres`, `pedRegEvento` |
| `pedRegEvento`, só dentro de `infEvento` | `infPedReg`, `Signature` |
| `infPedReg` | `tpAmb`, `verAplic`, `dhEvento`, `CNPJAutor`, `CPFAutor`, `chNFSe`, `nPedRegEvento` e um elemento de tipo de evento |

Do evento só são lidos a chave (`chNFSe`) e o tipo. Os demais elementos aceitos não têm o conteúdo conferido.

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

Desserializa o XML da NFS-e na struct tipada `NFSe`. Útil quando o consumidor precisa acessar os campos individualmente sem gerar o PDF. Confere só a estrutura do documento: chave de acesso, valores e `tpAmb` voltam como vieram no XML, mesmo que `Render` os recuse. O campo que falta e que um leiaute anterior trazia com outro nome ou em outra posição recebe o valor de lá; o campo antigo continua preenchido e um decimal antigo inválido não é repassado ([tabela](architecture.md#nomes-e-posições-anteriores)).

**Parâmetros:**

| Nome | Tipo | Descrição |
|---|---|---|
| `data` | `[]byte` | Conteúdo do XML da NFS-e |

**Retorno:**

| Tipo | Descrição |
|---|---|
| `*NFSe` | Struct populada com os campos que a biblioteca lê. Elemento que ela não conhece, ou em outro namespace, é ignorado sem erro; campo ausente volta como `""` |
| `error` | Não-nil se o XML for malformado ou recusado por estrutura ou limite (ver [Recusas](#recusas)) |

---

## Recusas

`ParseXML` aplica as recusas de estrutura. `Render` confere, nesta ordem, a estrutura da nota, o conteúdo da nota e, por fim, os eventos: primeiro a quantidade deles, depois cada um (estrutura e conteúdo de um antes de passar ao seguinte). A UF do emitente é a exceção: só é conferida durante o desenho, depois de todos os eventos, e só quando o cabeçalho mostra o município, o que não acontece com `cTribNac` começado por 99. O primeiro problema encontrado encerra a chamada, com uma mensagem por causa: o campo, o motivo e o que fazer. O erro de `Render` começa com `pdf: `. Valor recebido aparece na mensagem entre aspas simples, sem caracteres invisíveis e com no máximo 40 caracteres.

### Estrutura e limites (`ParseXML` e `Render`)

A mensagem começa pelo documento: `XML da NFS-e` ou `XML do evento N`.

| Recusado | Trecho da mensagem |
|---|---|
| Nota acima de 4 MiB ou evento acima de 256 KiB | `acima do limite de` |
| Mais de 64 níveis de elementos | `níveis de elementos, um dentro do outro` |
| Documento vazio | `vazio, sem elemento raiz; envie o documento completo` |
| Raiz diferente de `NFSe` (nota) ou de `evento` (evento) | `confira se o arquivo enviado é o documento certo` |
| Raiz `pedRegEvento` no lugar de um evento | `é só o pedido de registro (raiz pedRegEvento); falta o evento registrado` |
| Raiz sem namespace ou fora de `http://www.sped.fazenda.gov.br/nfse` | `sem namespace; declare xmlns=` ou `no namespace` |
| Segundo elemento raiz | `com um segundo elemento raiz` |
| Texto fora da raiz | `com texto antes do elemento raiz` ou `com texto depois do fim do elemento raiz` |
| DTD | `com declaração DTD (<!DOCTYPE> ou semelhante), que o leiaute não usa; remova-a` |
| Elemento repetido dentro do mesmo pai | `o leiaute aceita só um: remova o excedente` |
| Atributo repetido | `deixe só um` |
| Atributo `Id` com prefixo | `informe Id sem prefixo` |
| Prefixo declarado com namespace vazio | `declarado com namespace vazio no elemento` |
| Texto e elemento filho no mesmo elemento | `deixe só o texto ou só os elementos` |
| Encoding diferente de UTF-8 | `regrave o arquivo em UTF-8` |
| XML malformado | varia com a causa; informa a linha |

Podem repetir, por serem listas no leiaute: `xItemPed`, `refNFSe`, `gUnidImob`, `gCobranca`, `gDetCobranca`, `gDesconto`, `docAjusteBC`, `docDedRed`, `bensMoveis`, `gAjusteBCLocImoveis`. Dentro de `Signature` só se conferem a boa formação e a profundidade.

### Conteúdo da nota (só `Render`)

| Recusado | Trecho da mensagem |
|---|---|
| Chave de acesso (`Id` de `infNFSe`) ausente ou vazia | `ausente ou vazia; informe NFS seguido dos 50 caracteres da chave` |
| Chave sem o prefixo `NFS` | `sem o prefixo NFS; informe NFS, em maiúsculas` |
| Chave com tamanho diferente de 50 | `caracteres depois do prefixo NFS; informe exatamente 50` |
| Chave com letra minúscula, letra fora das posições 10 a 23 e 46 a 49 ou outro caractere | `fora do formato; use algarismos de 0 a 9` |
| Chave com espaço ou caractere invisível | `com espaço ou caractere invisível na posição` ou `com espaço ou caractere invisível antes do prefixo NFS` |
| Valor ou percentual que não é decimal (`1.234,56`, `1e5`, `NaN`) | `não é um número decimal; use só algarismos de 0 a 9` |
| Valor com espaço ou caractere invisível | `tem espaço ou caractere invisível; remova-o` |
| Mais de 15 algarismos antes do ponto | `tem mais de 15 algarismos antes do ponto; informe no máximo 15` |
| Mais de 2 casas decimais | `tem mais de 2 casas decimais; informe no máximo 2` |
| Valor negativo | `é negativo, e este campo não aceita sinal; informe o valor sem o sinal` |
| `tpAmb` ausente ou vazio | `tipo de ambiente ausente ou vazio` |
| `tpAmb` diferente de `1` e `2` | `não existe` e `informe 1 (produção) ou 2 (homologação)` |
| UF do emitente ausente ou vazia, com `cMun` que não corresponde a nenhuma UF, em nota cujo `cTribNac` não começa por 99 (conferida durante o desenho) | `não corresponde a nenhuma UF; informe a UF ou um cMun com os 7 dígitos do IBGE` |

Só se conferem os campos presentes na struct `NFSe`. Valor ou percentual ausente ou em branco não é erro: sai como `-`.

### Eventos (só `Render`)

| Recusado | Trecho da mensagem |
|---|---|
| Mais de 100 eventos | `eventos para uma só NFS-e, acima do limite de` |
| Sem o grupo `infPedReg` | `sem o grupo infPedReg` |
| Sem tipo de evento em `infPedReg` | `sem o tipo do evento` |
| Tipo desconhecido | `que esta versão da biblioteca não conhece; atualize a biblioteca` |
| Mais de um tipo no mesmo `infPedReg` | `com mais de um tipo de evento` |
| Elemento fora da lista do grupo | `onde esta versão da biblioteca não o reconhece` |
| Elemento da lista em outro namespace ou sem ele | `com o elemento` e `o esperado é` |
| `chNFSe` ausente | `sem a chave de acesso da NFS-e (chNFSe) em infPedReg` |
| `chNFSe` em branco | `com a chave de acesso da NFS-e (chNFSe) em branco` |
| `chNFSe` com espaço ou caractere invisível, inclusive em volta | `com espaço ou caractere invisível na chave de acesso (chNFSe)` |
| `chNFSe` com tamanho diferente de 50 | `caracteres; informe exatamente` |
| `chNFSe` de outra nota | `de outra NFS-e: difere da chave desta nota a partir da posição` |

### Falha de desenho (só `Render`)

Falha ao montar o PDF vira erro com o nome da parte que estava sendo desenhada: `pdf: falha ao gerar o DANFSe (cabeçalho): …`. Falha ao gerar o QR code começa com `pdf: qrcode: `. A causa original fica acessível por `errors.Unwrap`, `errors.Is` e `errors.As`.

---

## Tratamento de texto

`Render` prepara todo texto lido da nota antes de desenhar. `ParseXML` não altera o texto.

| Situação | Resultado no PDF |
|---|---|
| Quebra de linha, tabulação e espaços seguidos | um espaço só; pontas aparadas |
| Caractere de controle ou de formatação invisível (como o espaço de largura zero e as marcas de direção) e seletor de variação | removido |
| Mais de 2.000 caracteres num campo | cortado em 2.000, já com as reticências (`...`) |
| Texto maior que o espaço do campo | cortado na largura disponível, com reticências (`...`) |
| Caractere que a fonte embutida não tem | `□` |
| Campo ausente ou que fica vazio | `-` |

---

## O que a biblioteca não verifica

Quem chama é responsável por conferir, antes de `Render`:

| Não verificado | Detalhe |
|---|---|
| Assinatura digital | a de `NFSe`, a de `DPS` e a dos eventos são ignoradas, presentes ou não |
| Autorização na Sefin Nacional | nenhuma consulta de rede é feita; a biblioteca não sabe se a nota existe |
| Autenticidade e registro dos eventos | a raiz `evento` não prova o registro: a biblioteca não confere se o evento foi registrado nem se é autêntico, e carimba com base só no conteúdo do XML |
| Validade contra o XSD | campo obrigatório ausente sai como `-` e elemento desconhecido na nota é ignorado; só se recusa o que está em [Recusas](#recusas) |
| Dígito verificador da chave | só se conferem o tamanho e os caracteres de cada posição |
| Coerência dos valores | base, alíquota, tributo, retenções e total líquido são impressos como vieram, sem conferir se fecham; as somas que o XML não traz prontas (contribuições retidas, ajustes da base e total de IBS/CBS) são feitas com os valores recebidos |
| Coerência entre a chave e o conteúdo | a chave traz a inscrição do emitente e o número da nota, mas não são comparados com `emit`, `prest` nem `nNFSe` |
| Ambiente do evento | o `tpAmb` do evento não é comparado com o da nota: cancelamento de homologação com a mesma chave carimba a nota de produção |
| Nome e código do município | no local da prestação e no de incidência do ISSQN, o nome vem do campo de nome e a UF, do código; no cabeçalho, o nome vem de `xLocEmi` e a UF, do endereço do emitente; se forem de municípios diferentes, saem lado a lado |
| Namespace dos elementos da nota | só o da raiz é conferido; elemento de outro namespace é ignorado e o campo sai como ausente (tomador fora do namespace sai como não identificado) |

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
    AmbGer    string      // Quem gerou a NFS-e: "1" = Prefeitura, "2" = Sistema Nacional da NFS-e
    CStat     string      // Situação da emissão: "100" gerada, "102" decisão judicial/adm., "103" avulsa, "107" MEI
    DhProc    string      // Data/hora de processamento (ISO 8601)
    Emit      EmitNode    // Dados do emitente
    Valores   Valores     // Valores consolidados (total líquido, retenções, ISSQN)
    DPS       DPSNode     // Documento de Prestação de Serviço
}
```

O ambiente de emissão (produção ou homologação) não está em `AmbGer`, e sim em `DPS.InfDPS.TpAmb`: `1` = Produção, `2` = Homologação. Só `TpAmb` igual a `2` imprime o aviso `NFS-e SEM VALIDADE JURÍDICA`.

Para a hierarquia completa das structs, consulte [docs/architecture.md](architecture.md).

---

## Compatibilidade

| Versão Go | Suporte |
|---|---|
| 1.26+ | Sim (versão mínima exigida pelo `go.mod`) |

O módulo segue a **NT 008/2026, versão 1.03.01** (15/12/2026), e o leiaute v1.02 da NFS-e. Dos leiautes anteriores, são lidos os nomes e as posições listados em [docs/architecture.md](architecture.md#nomes-e-posições-anteriores), com teste para cada um; o que não está na lista pode não ser lido.

---

## Segurança e Cibersegurança

| Vetor | Comportamento |
|---|---|
| Falsificação de documento | o PDF não atesta autenticidade; ver [O que a biblioteca não verifica](#o-que-a-biblioteca-não-verifica) |
| Consumo excessivo de recursos | tamanho, profundidade, quantidade de eventos e texto por campo têm teto, sem opção para alterá-los |
| Entidades externas e DTD | DTD é recusada; nenhuma entidade externa é resolvida |
| Texto recebido em mensagem de erro | sem caracteres invisíveis e cortado em 40 caracteres; ainda assim pode trazer dado da nota: trate o log conforme a sua política de dados pessoais |
| Menor privilégio | a biblioteca não acessa disco nem rede |

---

## Desenvolvimento & Gotchas

| Gotcha | Impacto | Ação |
|---|---|---|
| Erro de XML malformado não embrulha mais `*xml.SyntaxError` | `errors.As` com esse tipo, que funcionava na `v0.1.0`, passa a devolver `false` | tratar qualquer erro de `ParseXML` como documento recusado; a linha está no texto |
| A biblioteca não exporta tipo nem valor de erro | não há como distinguir a causa por código | mostrar o texto ou registrá-lo em log |
| `ParseXML` sem erro não garante `Render` sem erro | chave, valor ou `tpAmb` inválido só aparece em `Render` | validar o resultado com `Render` |
| Chave de evento com espaço em volta é recusada; versões de desenvolvimento anteriores aceitavam | evento reformatado com quebra de linha em `chNFSe` passa a dar erro | enviar o XML do evento como foi recebido |
| Evento vazio (`nil`) é erro, não ausência de evento | chamada com variável não preenchida falha | montar a lista só com os eventos existentes e usar `eventos...` |
| Tipo de evento novo no leiaute nacional é erro | nota com esse evento não gera PDF | atualizar a biblioteca |
