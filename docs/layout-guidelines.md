# Diretrizes de Leiaute do DANFSe

> Página, coordenadas, fluxo vertical, texto e cores do PDF do DANFSe Padrão v2.1 e do DANFSe Especial v1.0 (NT 008/2026, versão 1.03.01). Implementação: `layout.go` (posições do Padrão e fluxo), `layout_special.go` (posições do Especial), `danfse_renderer.go` (página) e `block_*.go` (blocos).

## Página

| Atributo | Valor |
|---|---|
| Formato | A4 (210 × 297 mm), uma única página |
| Borda externa | `pageWidth` × `pageHeight` = 20,65 × 29,36 cm, origem `pageEdge` = (0,17; 0,17), 1 pt; a face externa do traço fica de 0,15 a 0,16 cm do fim do papel (item 2.2.2: de 0,15 a 0,20) |
| Linhas divisórias | 0,5 pt, de 0,30 (`colX1`) a 20,70 cm (`rightEdge`) |
| Conversão | `cmToPt`: 1 cm = 28,34645669 pt |

`layout.go` e `layout_special.go` têm todas as posições, em cm, e não tocam o PDF: o que depende da fonte (linhas da descrição) é medido antes e entra como número.

---

## Coordenadas

### Colunas

| Coluna | Início da coluna | Início do texto (`textX`) | Fim do texto (`textLimit`) |
|---|---|---|---|
| 1 | 0,30 (`colX1`) | 0,40 (`textInset` = 0,10) | 5,41 |
| 2 | 5,41 (`colX2`) | 5,41 | 10,51 |
| 3 | 10,51 (`colX3`) | 10,51 | 15,62 |
| 4 | 15,62 (`colX4`) | 15,62 | 20,60 (`colXEnd`) |

| Largura | Valor |
|---|---|
| `columnWidth` | 5,09 cm |
| `fullWidth` (as quatro colunas) | 20,40 cm |
| `descriptionWidth` | 20,05 cm |
| `complementaryWidth` | 20,00 cm |

Um campo que ocupa mais de uma coluna termina no `textLimit` da última, menos `colGutter` = 0,15 cm.

### Blocos e linhas

Topo de cada linha na página cheia, com a descrição do serviço em 1 linha (`standardSheet`). A altura de uma linha é a distância até o topo do que vem depois.

| Bloco (título impresso) | Topos das linhas (cm) | Conteúdo por linha (coluna) |
|---|---|---|
| Identificação, sem título | 1,48; 2,27; 2,96; 3,65 | chave de acesso (1 a 3); número, competência, emissão da NFS-e; número, série, emissão da DPS; emitente, situação, finalidade |
| PRESTADOR / FORNECEDOR | 4,34; 4,99; 5,62; 6,28 | documento, inscrição, telefone (2 a 4); nome (1 e 2), município (3), IBGE/CEP (4); endereço (1 e 2), e-mail (3 e 4); Simples Nacional (1), regime de apuração (2 e 3), regime IBS/CBS (4) |
| TOMADOR / ADQUIRENTE | 6,93; 7,57; 8,22 | como o prestador, sem regimes |
| DESTINATÁRIO DA OPERAÇÃO | 8,87; 9,52; 10,16 | como o tomador, sem inscrição |
| INTERMEDIÁRIO DA OPERAÇÃO | 10,82; 11,46; 12,11 | como o tomador |
| SERVIÇO PRESTADO | 12,75; 13,40; 13,80; 14,46 | códigos, NBS, local (2 a 4); descrição do código, sem rótulo; atividade do Simples Nacional; descrição do serviço |
| TRIBUTAÇÃO MUNICIPAL (ISSQN) | 15,10; 15,74; 16,40; 17,04 | tributação e incidência; regime especial, imunidade, suspensão, processo; benefício, cálculo do BM, ajustes, desconto incondicionado; base, alíquota, retenção, ISSQN apurado |
| TRIBUTAÇÃO FEDERAL (EXCETO CBS) | 17,69; 18,34 | IRRF, previdenciária, contribuições retidas; PIS, COFINS, descrição das retenções |
| TRIBUTAÇÃO IBS / CBS | 18,99; 19,63; 20,28; 20,93 | CST/cClassTrib e indicador/incidência; ajustes, base, reduções, alíquotas IBS; IBS municipal e estadual; total IBS e CBS |
| SIMPLES NACIONAL | 21,57; 22,22 | receita bruta (2); alíquotas e valores de IBS e CBS |
| VALOR TOTAL DA NFS-e | 22,87; 23,56 | operação, descontos (2 a 4); retenções, valor líquido, total IBS/CBS, valor líquido + IBS/CBS |
| INFORMAÇÕES COMPLEMENTARES | 24,25; 24,65 | título (20,40 cm); texto e totais dos tributos |
| Canhoto, sem título | 28,14 (`receiptTop`), altura `receiptHeight` = 0,67 | data de cientificação (1), identificação e assinatura (2), número e chave (3 e 4) |

| Dentro da linha | Distância do topo |
|---|---|
| Título de bloco e rótulo (`labelOffset`) | 0,07 cm |
| Valor (`valueOffset`) | 0,37 cm |
| Descrição do código de tributação | 0 (sem rótulo) |
| Texto das informações complementares | 0 (sem rótulo) |

As distâncias dentro da linha e o recuo `textInset` são escolha deste projeto: a tabela 2.4.5 da NT dá só o quadro de cada campo.

### Cabeçalho

| Elemento | X; Y (cm) | Tamanho (cm) |
|---|---|---|
| Fundo | 0,30; 0,30 (`headerTop`) | 20,40 × 1,16 (`headerHeight`) |
| Logo (`logoX`, `logoTop`) | 0,49; 0,44 | largura 4,00 e altura proporcional, centrada no quadro de 0,85 (`logoHeight`) |
| `DANFSe v2.1` e `Documento Auxiliar da NFS-e` | 5,41; 0,35 e 0,65 | centrados em 10,19 (`headerTitleWidth`), passo 0,30 (`headerTitleStep`) |
| `NFS-e SEM VALIDADE JURÍDICA` | 5,41; 0,95 | só com `tpAmb` = `2` (`environmentTest`) |
| Município do emitente | 15,62; 0,30 | até 2 linhas, passo 0,32 (`municipalityStep`) |
| Ambiente gerador | 15,62; 0,97 (`generatorTop`) | 1 linha |
| Tipo de ambiente | 15,62; 1,22 (`environmentTypeTop`) | 1 linha |

| Regra do cabeçalho | Valor |
|---|---|
| Município | `Município: <nome> / <UF>`, quebrado entre palavras por `municipalityLines`, com a UF sempre ao lado do fim do nome |
| Sem município | no [Especial](#danfse-especial-v10), de `cTribNac` que começa com `99` |
| UF do emitente | `UF` ou derivada de `cMun` (`ufFromIBGE`); sem as duas, `Render` falha, exceto com `cTribNac` iniciado por `99`, em que o município não é impresso e a UF não é conferida |
| Ambiente gerador (`formatAmbGer`) | `1` Sistema Próprio do Município; `2` Sefin Nacional NFS-e. Não indica homologação |
| Tipo de ambiente (`formatTpAmb`) | `1` Produção; `2` Homologação |

---

## Fluxo Vertical

`sheet.arrange` empilha as linhas de cima para baixo, cada uma com a altura da página cheia; o que sai da página não deixa espaço e o que vem abaixo sobe. A altura liberada vai primeiro à descrição do serviço e o resto às informações complementares, que ficam com tudo até o canhoto.

| Regra | Valor |
|---|---|
| Descrição do serviço | 1 a `maxDescriptionLines` = 8 linhas; cada linha além da primeira soma `lineStep` = 0,2318 cm |
| Informações complementares | `altura / lineStep` linhas, da posição do texto até o canhoto; mínimo `minComplementaryLines` = 8 |
| Página cheia | 15 linhas de informações complementares com descrição de 1 linha; 8 com descrição de 8 |
| Sem canhoto | o texto vai até 28,81 cm (28,14 + 0,67) |

---

## Supressões

### Blocos em uma linha

Bloco ausente vira uma linha de `singleLineHeight` = 0,32 × 20,40 cm, com a divisória e a frase centrada, sem título nem sombreamento (item 2.3 e notas 2 a 4 do item 2.4.5).

| Bloco ausente | Quando | Frase |
|---|---|---|
| Tomador | sem documento nem nome | `TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e` |
| Destinatário | sem documento nem nome | `DESTINATÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e` |
| Destinatário | `indDest` = `0` com tomador identificado (`recipientIsTaker`), mesmo com `dest` informado | `O DESTINATÁRIO É O PRÓPRIO TOMADOR/ADQUIRENTE DA OPERAÇÃO` |
| Intermediário | sem documento nem nome | `INTERMEDIÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e` |
| ISSQN | `tribISSQN` = `4` (`subjectToISSQN`) | `TRIBUTAÇÃO MUNICIPAL (ISSQN) - OPERAÇÃO NÃO SUJEITA AO ISSQN` |

O bloco `SIMPLES NACIONAL` sai inteiro, sem linha nem frase, só com `opSimpNac` = `1` (`outsideSimples`); código ausente ou desconhecido mantém o bloco.

### Linhas ausentes

| Linha | Sai quando |
|---|---|
| Atividade do Simples Nacional | `cAtvSN` vazio |
| ISSQN, regime especial | sem regime especial, imunidade, suspensão nem processo (`hasISSQNRegimeRow`) |
| ISSQN, benefício e ajustes | sem benefício, ajustes nem desconto incondicionado (`hasISSQNAdjustmentRow`) |
| Federal, PIS e COFINS | competência a partir de 2027; data ilegível mantém a linha (`hasPISCOFINSRow`) |
| Simples Nacional, alíquotas e valores | os quatro vazios (`hasSimplesRateRow`) |

### Ordem do que sai sem espaço

Enquanto as informações complementares não têm o mínimo de linhas, a página cede uma coisa de cada vez:

| Ordem | O que sai |
|---|---|
| 1 | a descrição do serviço volta a 1 linha, cortada com `...` |
| 2 | a linha de endereço e e-mail do intermediário |
| 3 | a do destinatário |
| 4 | a do tomador |
| 5 | o canhoto, opcional |
| 6 | só no Especial, as [listas](#listas) perdem linhas |

Depois do último passo dado, a descrição cresce de novo, linha a linha, enquanto as informações complementares tiverem o mínimo delas.

A página do Padrão já comporta a descrição de 8 linhas com as 8 das informações complementares, e por isso esses passos não disparam nela; os do Especial disparam.

---

## DANFSe Especial v1.0

Modelo do item 3 da NT, para os novos fatos geradores do IBS e da CBS que não eram formalizados por documento fiscal. `modelOf` o escolhe quando o `cTribNac`, sem espaços, começa por `99`; todo outro código, inclusive vazio, usa o Padrão. O que esta seção não cita é igual ao Padrão.

### Blocos e linhas do Especial

Topo de cada linha na página cheia (`specialSheet`), com a descrição e cada lista em 1 linha.

| Bloco (título impresso) | Topos das linhas (cm) | Conteúdo por linha (coluna) |
|---|---|---|
| Identificação, sem título | 1,48; 2,27; 2,96; 3,65 | como o Padrão |
| FORNECEDOR | 4,34; 4,99; 5,62; 6,28 | como o prestador, sem inscrição municipal |
| ADQUIRENTE | 6,93; 7,57; 8,22 | como o tomador, sem inscrição municipal |
| DESTINATÁRIO DA OPERAÇÃO | 8,87; 9,52; 10,16 | como o Padrão |
| INTERMEDIÁRIO DA OPERAÇÃO | 10,82; 11,46; 12,11 | como o Padrão, sem inscrição municipal |
| OPERAÇÃO / FORNECIMENTO | 12,75; 13,40; 13,80; 14,46 | código nacional (2), NBS (3), local (4); descrição do código nacional (1 e 2) e da NBS (3 e 4), sem rótulo; atividade do Simples Nacional; descrição da operação |
| IMÓVEIS OBJETO DA OPERAÇÃO | 15,10; 15,75; 16,40 | município (2 e 3), vencimento original (4); copropriedade, valor total, descontos incondicionado e condicionado; lista de CIB ou endereço (1 a 3) e inscrição imobiliária (4) |
| BENS MÓVEIS OBJETO DA OPERAÇÃO | 17,05; 17,69 | só o título; lista de NCM (1), descrição (2 e 3) e quantidade (4) |
| OPERAÇÕES DE CONDOMÍNIOS | 18,34; 18,99; 19,64 | vencimento original (4); lista de cobranças e lista de descontos, cada uma com tipo (1), descrição (2 e 3) e valor (4) |
| TRIBUTAÇÃO FEDERAL (EXCETO CBS) | 20,28; 20,94 | como o Padrão |
| TRIBUTAÇÃO IBS / CBS | 21,58; 22,22; 22,87; 23,52 | como o Padrão |
| SIMPLES NACIONAL | 24,17; 24,82 | como o Padrão |
| VALOR TOTAL DA NFS-e | 25,47; 26,15 | como o Padrão, com `VALOR DA OPER. / FORNECIMENTO` e `Total das Retenções Federais` |
| INFORMAÇÕES COMPLEMENTARES | 26,84; 27,25 | título; texto e totais dos tributos |
| Canhoto, sem título | 28,14 | como o Padrão |

O bloco do ISSQN não existe neste modelo, nem a frase da ausência dele.

### Cabeçalho do Especial

| Elemento | X; Y (cm) | Corpo |
|---|---|---|
| `DANFSe Especial v1.0`, no lugar de `DANFSe v2.1` | 5,41; 0,35 | negrito, 9 pt |
| `Operação Não Sujeita ao ISSQN`, no lugar do município | 15,62; 0,30 | normal, 8 pt |
| Tipo de ambiente | 15,62; 0,90 (`specialEnvironmentTop`) | normal, 6 pt |

O município do emitente e o ambiente gerador não são impressos, e por isso a UF do emitente não é conferida.

### Listas

Um registro por linha, com passo `lineStep`, alinhado em todas as colunas da lista. Havendo mais registros do que cabem, a última linha traz `(...)` em cada coluna (notas 5 e 6 do item 3.4.1).

| Lista | Máximo de registros | Conteúdo |
|---|---|---|
| Unidades imobiliárias | `maxUnits` = 5 | `cCIB` ou, sem ele, o endereço com CEP; `inscImobFisc` |
| Bens móveis | `maxGoods` = 10 | NCM de 8 dígitos como `nnnn.nn.nn`; `xNCMBemMovel`; `qtdNCMBemMovel` |
| Cobranças do condomínio | `maxCharges` = 5 | descrição de `tpCobranca` (`formatTpCobranca`); `xTpCobranca`; `vCobranca` |
| Descontos do condomínio | `maxDiscounts` = 5 | descrição de `tpDesconto` (`formatTpDesconto`); `xTpDesconto`; `vDesconto` |

| Regra | Valor |
|---|---|
| Campo ausente no registro | `-` |
| Todos os registros vazios | a linha da lista sai |
| Imóveis, segunda linha | sai sem copropriedade, valor total nem descontos (`hasLeaseRow`) |
| Bloco sem dado algum | sai inteiro, sem linha nem frase |

### Fluxo e falta de espaço no Especial

| Regra | Valor |
|---|---|
| Informações complementares | mínimo `minComplementaryLines` = 3 linhas, que é o que cabe na página cheia |
| Quinto passo dado e ainda sem o mínimo | a lista mais longa perde uma linha por vez; no empate, perde a mais baixa na página (`shortenLongestList`) |
| Piso de cada lista | 1 registro e `(...)` |

### Valores e informações complementares do Especial

| Item | Regra |
|---|---|
| Ajustes da Base de Cálculo do IBS/CBS | sem `vISSQN` e com `vCalcAjusteBCLocImoveis` (`baseAdjustmentsSpecial`) |
| Informações complementares | só `Inf. Cont.`, `NFS-e Subst.`, `Doc. Ref.`, `Doc. Tec.`, `Núm. Ped.` e `Item Ped.`, nesta ordem, e os totais dos tributos (`specialItems`) |

---

## Ajuste de Texto

Base normativa: item 2.1 da NT — pode-se usar quantidade de caracteres diversa da sugerida, "acrescida de reticências (...)", quando o campo não suporta o texto; os tamanhos de fonte do item 2.4 são mínimos.

| Regra | Valor |
|---|---|
| Reticências | `ellipsis` = `...`, não o caractere `…` |
| Fonte | tamanho fixo, nunca encolhe |
| Critério de corte | largura medida com `MeasureTextWidth`, nunca contagem de caracteres |
| Campo de coluna | uma linha, por `fitCell`/`truncText`; sem lugar para ao menos um caractere ao lado das reticências, o valor sai vazio |
| Campo de lugar (`place`) | corta o nome e preserva UF e país; no exterior, corta também a região se preciso (`fit`) |
| Texto de várias linhas | `limitLines` quebra entre palavras e corta a última linha com `...`; `paragraph` desenha uma linha por passo `lineStep` e `countLines` conta as mesmas linhas. Só a palavra mais larga que a linha inteira é partida, por largura, a partir de onde está |
| Campo ausente | traço `-` (`traco`, via `ouTraco`), nota 14 do item 2.4.5; só espaços ou invisíveis conta como ausente |
| Célula com rótulo e valor juntos | `ouTraco` no valor antes de compor (ambiente gerador, tipo de ambiente, município, canhoto) |
| Percentuais agrupados | `joinPercents` mantém a posição de cada um, com traço no ausente; todos ausentes dão um traço só |
| Canhoto | número e chave vão até `rightEdge` menos `receiptGutter` = 0,05 cm; data e assinatura ficam em branco |

A referência de 77 caracteres do nome na tabela 2.4.5 pressupõe a fonte da NT; em Liberation Sans e caixa alta ela não cabe no campo, e o corte é sempre por largura.

---

## Informações Complementares

`composeInfo` monta o texto e, em linha própria, os totais aproximados dos tributos (nota 12 do item 2.4.5). Os itens (notas 8 a 11) são separados por ` | ` e saem nesta ordem; item vazio some, e vários valores de um item são separados por vírgula.

| Ordem | Rótulo | Origem |
|---|---|---|
| 1 | `Inf. Cont.:` | `xInfComp` |
| 2 | `NFS-e Subst.:` | `chSubstda` |
| 3 | `Doc. Ref.:` | `docRef` |
| 4 | `Inf. Obra - Cód. Obra:` | `cObra` |
| 5 | `Inf. Obra - CIB:` | `cCIB` da obra |
| 6 | `Inf. Obra - CEP:` | `CEP` da obra |
| 7 | `Inf. Obra - CEP Ext.:` | `cEndPost` da obra |
| 8 | `Inf. Imóvel - CIB:` | `cCIB` de cada unidade imobiliária |
| 9 | `Inf. Imóvel - CEP:` | `CEP` de cada unidade |
| 10 | `Insc. Imob.:` | `inscImobFisc` da obra e das unidades |
| 11 | `Cod. Evt.:` | `idAtvEvt` |
| 12 | `Doc. Tec.:` | `idDocTec` |
| 13 | `Núm. Ped.:` | `xPed` |
| 14 | `Item Ped.:` | `xItemPed` |
| 15 | `Inf. A. T. Mun.:` | `xOutInf` de `infNFSe` ou, sem ele, da DPS |

| Totais dos tributos | Sai |
|---|---|
| `vTotTrib` preenchido | `Totais Aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: … ; Estaduais: … ; Municipais: …`, em valor |
| senão `pTotTrib` | a mesma frase, em percentual |
| senão `pTotTribSN` | `Alíquota no Simples Nacional: …%` |
| nenhum | a frase dos totais com traço nas três esferas |

| Corte (`shortenItems`) | Regra |
|---|---|
| Totais | nunca cortados; reservam suas linhas primeiro |
| Primeiro a ceder | o texto do emitente (`xInfComp`), terminado em `...` |
| Sem espaço nem para as reticências dele | o item sai e o fim dos demais é cortado |
| Teto do texto | `maxTextChars` = 2.000 caracteres e as linhas que sobram |

---

## Tipografia

Liberation Sans em tudo, embutida (`fonts/LiberationSans-Regular.ttf` e `fonts/LiberationSans-Bold.ttf`, via `//go:embed`); a NT pede Arial nos rótulos e Microsoft Sans Serif nos conteúdos.

| Uso | Estilo | Tamanho (pt) |
|---|---|---|
| Títulos do cabeçalho e aviso de homologação | negrito | 9 |
| Município do emitente | normal | 8 |
| Ambiente gerador, tipo de ambiente, texto do QR code | normal | 6 |
| Título de bloco | negrito | 7 |
| Rótulo de campo | negrito | 6 |
| Rótulos da identificação (chave, números, datas, situação) | negrito | 7 |
| Conteúdo, frases de bloco ausente e textos longos | normal | 7 |
| Rótulos do canhoto | negrito | 6 |
| Número e chave do canhoto | normal | 7 |
| Marca d'água | normal | 50 ou mais |

---

## Cores e Sombreamento

| Elemento | Cor |
|---|---|
| Texto e linhas | preto |
| Sombreamento (5%) | `RGB(242, 242, 242)` |
| Aviso de homologação | `RGB(255, 0, 0)` |
| Marca d'água | `CMYK(0, 0, 0, 35)`, via `SetTextColorCMYK` |

| Área sombreada (item 2.2.3) | Extensão |
|---|---|
| Cabeçalho | 20,40 × 1,16 cm |
| Título de cada bloco | 5,09 cm na altura da linha do título |
| Título das informações complementares | 20,40 cm |
| Linha do emitente da NFS-e | coluna 1 |
| Valor líquido + IBS/CBS | coluna 4 da segunda linha dos totais |

Bloco em linha única e canhoto não têm sombreamento. A divisória é desenhada depois do fundo, no topo de cada bloco, para ficar por cima dele. O canhoto tem linhas em cima, embaixo e verticais em 0,30, 5,41, 10,51 e 20,70.

---

## Situação da NFS-e

| Célula | Campo | Descrições (`domains.go`) |
|---|---|---|
| `EMITENTE DA NFS-e` | `tpEmit` | `1` Prestador; `2` Tomador; `3` Intermediário |
| `SITUAÇÃO DA NFS-e` | `cStat` | `100` NFS-e Gerada; `102` NFS-e de Decisão Judicial ou Administrativa; `103` NFS-e Avulsa; `107` NFS-e MEI |
| `FINALIDADE` | `finNFSe` | `0` NFS-e regular; `1` NFS-e de crédito; `2` NFS-e de débito |

Código fora do domínio sai como veio. Nenhum `cStat` significa cancelada ou substituída.

---

## Marca d'Água

Base normativa: itens 2.5.1 e 2.5.2 da NT — diagonal, formato normal, no mínimo 50 pt, Arial, cinza K35.

| Parâmetro | Valor (`situacao.go`) |
|---|---|
| Texto | `CANCELADA` ou `SUBSTITUÍDA` |
| Ângulo | `marcaDaguaAngulo` = 45° |
| Corpo | largura do texto = `marcaDaguaOcupacao` = 0,75 da diagonal de 45° (20,70 cm × √2); piso `marcaDaguaMinPt` = 50 pt |
| Cor | `marcaDaguaK` = 35 |
| Ponto de rotação | centro da página (10,50; 14,85) cm |
| Posição impressa | `marcaDaguaCentroFonte` = 0,54 do corpo acima do centro, antes da rotação; o meio do texto fica cerca de 0,6 cm (`CANCELADA`) ou 0,8 cm (`SUBSTITUÍDA`, com o acento) acima e à esquerda da diagonal |
| Ordem de desenho | antes de todo o resto; campos e fundos cinza passam por cima |

A situação não vem do XML da NFS-e: chega pelos documentos de evento passados ao `Render` (ver `docs/api.md`).

---

## QR Code e Chave de Acesso

| Elemento | Valor |
|---|---|
| Chave | `Id` de `infNFSe` sem o prefixo `NFS`, conferida por `parseAccessKey`; rótulo a 0,07 e valor a 0,37 cm do topo 1,48, até a coluna 3 |
| Formato da chave | 50 caracteres; letras maiúsculas só nas posições 10 a 23 e 46 a 49; dígito verificador não conferido |
| QR code | `qrSide` = 1,52 × 1,52 cm em (`qrX`; `qrTop`) = (17,48; 1,67), sem borda, 256 px |
| URL | `https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=<chave>` (`verificationURL`) |
| Texto de autenticidade | 3 linhas em (15,80; 3,36), passo 0,20 cm (`authenticityStep`) |

---

## Preparação do Texto

Todo texto da nota passa por `sanitizeText` (`text.go`) antes de ser medido:

| Regra | Valor |
|---|---|
| Espaços, tabulações e quebras de linha | viram um espaço só; pontas aparadas |
| Caracteres de controle, de formatação e seletores de variação | removidos |
| UTF-8 inválido | `U+FFFD` |
| Teto por campo | `maxTextChars` = 2.000 caracteres, já com as reticências |
| Caractere que a fonte não tem | `missingGlyph` = `□` (`pdfwriter.go`), trocado antes de medir |

---

## Formatação de Dados

| Dado | Formato |
|---|---|
| CNPJ (inclusive alfanumérico) | `XX.XXX.XXX/XXXX-XX` |
| CPF | `XXX.XXX.XXX-XX` |
| CEP | `XX.XXX-XXX` |
| Telefone nacional de 10 ou 11 dígitos | `(XX) XXXX-XXXX` ou `(XX) XXXXX-XXXX`; endereço exterior sai sem máscara |
| Valores | `R$ 1.234,56`; negativo `-R$ 1.234,56` |
| Percentuais | `12,34%` |
| Data | `DD/MM/AAAA` |
| Data e hora | `DD/MM/AAAA hh:mm:ss`, com a hora do emitente, sem fuso |
| Código de tributação nacional / municipal | `XX.XX.XX / NNN` |
| NBS | `n.nnnn.nn.nn` |
| Código IBGE / CEP | `cMun / XX.XXX-XXX`, só com CEP informado |

Valor fora do formato esperado sai como veio.

---

## Referências

- NT 008/2026, versão 1.03.01, de 15/12/2026, da SE/CGNFS-e: Especificações Técnicas do DANFSe (itens 2.1 a 2.5 e Anexo I, do Padrão; item 3 e Anexo II, do Especial).
- `docs/api.md`: recusas e eventos.
- `docs/architecture.md`: componentes e nomes aceitos do XML.

---

## Segurança e Cibersegurança

| Vetor | Mitigação no contexto |
|---|---|
| Injeção via conteúdo do XML | o texto entra como conteúdo do PDF (`Cell`), nunca como estrutura ou ação |
| XXE e expansão de entidades | `guardXML` recusa DTD antes da leitura |
| Supressão silenciosa de dado fiscal | o corte de texto marca `...` |
| Chave adulterada na URL do QR code | `parseAccessKey` recusa chave fora do formato antes do desenho; `verificationURL` a escapa com `url.QueryEscape` |
| Dado inventado | UF do emitente ausente e não derivável aborta o `Render`, exceto com `cTribNac` iniciado por `99`, em que ela não é impressa; código fora do domínio sai como veio |
| Nota cancelada impressa como válida | evento ilegível, só com o pedido de registro, sem `chNFSe`, de outra nota ou de tipo desconhecido aborta o `Render` |
| Menor privilégio | o `Render` não lê disco nem rede: fontes e logo vêm de `go:embed` |

---

## Desenvolvimento & Gotchas

| Gotcha | Impacto | Ação |
|---|---|---|
| `Cell` não quebra nem limita texto | valor longo invade a coluna vizinha e a borda | dado variável passa por `fitCell`, `truncText` ou `limitLines` |
| `MultiCell` do `gopdf` descarta linhas excedentes sem sinal e quebra no meio da palavra | texto termina no meio da frase, palavra partida em duas linhas | texto de várias linhas passa por `paragraph`; o `pageWriter` não expõe `MultiCell` nem `SplitText` |
| Linhas contadas por outra regra que não a do desenho | linha perdida ou bloco com altura errada | contar só por `countLines`, que é o `limitLines` sem teto |
| O traço da borda avança 0,5 pt para fora do retângulo, e a página do `gopdf` tem 595 × 842 pt | margem fora da faixa da NT mesmo com `pageEdge` dentro dela | medir a margem no PDF gerado |
| `lineStep` é arredondado para cima | com valor menor, muitas linhas alcançam o canhoto | não reduzir |
| Posição escrita no bloco, fora de `layout.go` | não acompanha linhas ausentes nem a descrição elástica | tirar o topo da linha de `b.row` |
| Bloco novo ou retirado | `RenderChanged` (`export_test.go`) repete a sequência de desenho | incluir também lá, na mesma ordem do `Render` |
| `pdftotext -layout` não revela sobreposição | teste de transbordo passa em falso | usar `-bbox` e comparar `xMax`/`yMax` |
| `pdftotext` só agrupa palavras em rotações múltiplas de 90° | a marca d'água sai picotada | usar `-raw` e remover as quebras (`pdfRawText`) |
| Extrair texto não prova cobertura visual | carimbo desenhado por cima passaria no teste | conferir que a marca aparece antes do primeiro texto no `-raw` |
| `chSubstda` parece o gatilho de `SUBSTITUÍDA` | ele fica na nota substituta: carimbaria a errada | a substituição vem do evento `e105102`; o `chSubstda` vai às informações complementares |
| Repo usa Liberation Sans, a NT pede outras fontes | métricas diferentes dos limites de caracteres da NT | truncar por largura medida |
| Desenho fora do `pageWriter` | o erro se perde e o documento sai incompleto | desenhar só por ele, que guarda o primeiro erro com o nome da parte |
