# go-danfse-v2

[![Go Reference](https://pkg.go.dev/badge/github.com/wevertonj/go-danfse-v2.svg)](https://pkg.go.dev/github.com/wevertonj/go-danfse-v2)
[![License](https://img.shields.io/badge/License-BSD_3--Clause-blue.svg)](https://opensource.org/licenses/BSD-3-Clause)

Gerador em Go para o Documento Auxiliar da Nota Fiscal de Serviço Eletrônica (DANFSe) no padrão nacional: **DANFSe v2.1** e **DANFSe Especial v1.0**.

O layout segue a **Nota Técnica nº 008, versão 1.03.01**, e a leitura do XML segue o leiaute v1.02 da NFS-e.

## ⚠️ Status do Projeto

* Como o layout é recente, o mapeamento de coordenadas foi validado contra os PDFs de exemplo oficiais da Receita Federal. **Ainda não foi comparado contra documentos reais gerados em produção.**
* A extração das coordenadas base foi realizada com auxílio de IA e revisada manualmente. A renderização utiliza desenho absoluto.

## 💡 Motivação

A API oficial que gerava o PDF da NFS-e foi suspensa em **3 de agosto de 2026** (NT 008, item 1). Desde então, o DANFSe é gerado pelo software de quem emite a nota.

Este pacote efetua a montagem visual da nota sem depender de motores baseados em HTML, gerando o arquivo com coordenadas usando `gopdf`.

## ✨ Características

* **Sem CGO/Binários externos:** Geração via `gopdf`, dispensando instalação de `wkhtmltopdf` ou ferramentas baseadas no Chrome/Puppeteer.
* **Containers menores:** Adequado para imagens Docker baseadas em *scratch* ou ambientes serverless.
* **Layout aderente à norma:** Segue as margens, as espessuras, os tamanhos de letra e as posições da NT 008. A fonte é a Liberation Sans, no lugar da Arial e da Microsoft Sans Serif que a NT pede.
* **Stateless:** A entrada (XML) e a saída (PDF) são manipuladas em `[]byte`.

## 📦 Instalação

```bash
go get github.com/wevertonj/go-danfse-v2
```

## 🚀 Como Usar

Exemplo de uso básico:

```go
package main

import (
	"log"
	"os"

	"github.com/wevertonj/go-danfse-v2"
)

func main() {
	renderer := danfse.NewDanfseRenderer()

	xmlData, err := os.ReadFile("nota_fiscal.xml")
	if err != nil {
		log.Fatalf("Falha ao ler XML: %v", err)
	}

	pdfBytes, err := renderer.Render(xmlData)
	if err != nil {
		log.Fatalf("Erro ao gerar DANFSe: %v", err)
	}

	if err := os.WriteFile("danfse.pdf", pdfBytes, 0o600); err != nil {
		log.Fatalf("Falha ao gravar o PDF: %v", err)
	}
}
```

### Notas canceladas ou substituídas

O cancelamento e a substituição não estão no XML da NFS-e — são documentos de evento à parte. Passe-os ao `Render` para que o DANFSe receba a marca d'água `CANCELADA` ou `SUBSTITUÍDA` exigida pelo item 2.5 da NT:

```go
pdfBytes, err := renderer.Render(xmlData, xmlEventoCancelamento)
```

`Render` devolve erro, e nenhum documento, quando um evento é de outra nota, está em branco, é de um tipo que a biblioteca não conhece ou é só o pedido de registro (raiz `pedRegEvento`). A lista de tipos está em [docs/api.md](docs/api.md#eventos-e-marca-dágua).

## 🔒 O que a biblioteca não verifica

O PDF gerado não prova que a nota é autêntica. Antes de chamar `Render`, quem integra confere:

| Não verificado | Consequência |
|---|---|
| Assinatura digital da NFS-e e dos eventos | XML alterado depois de assinado é desenhado normalmente |
| Existência e autorização da nota na Sefin Nacional | XML que nunca foi autorizado gera um DANFSe |
| Autenticidade e registro dos eventos | O pedido sozinho (raiz `pedRegEvento`) é recusado, mas a marca d'água sai com base só no conteúdo do `evento` recebido, sem conferir se ele foi registrado |
| Validade contra o XSD | Só são recusados os casos listados em [docs/api.md](docs/api.md#recusas) |
| Dígito verificador da chave de acesso | Só o formato da chave é conferido |
| Coerência dos valores | Base, alíquota, retenções e total são impressos como vieram, sem conferir se fecham; as somas que o XML não traz prontas usam os valores recebidos |
| Coerência entre os campos | Número ou prestador diferentes dos que estão na chave de acesso, evento de homologação numa nota de produção e nome de município que não é o do código saem impressos sem erro |
| Namespace dos elementos da nota | Só o da raiz é conferido; elemento de outro namespace é ignorado e o campo sai como ausente |

## 🚧 Limites e recusas

Documento fora destes limites é recusado com um erro que informa o limite:

| Entrada | Limite |
|---|---|
| XML da NFS-e | 4 MiB |
| XML de cada evento | 256 KiB |
| Eventos por chamada | 100 |
| Elementos um dentro do outro | 64 níveis |

* `ParseXML` confere a estrutura do XML: limites, raiz e namespace, DTD, elemento ou atributo repetido e texto misturado a elementos. Os valores voltam como vieram; o campo que falta recebe o valor do nome ou da posição de um leiaute anterior, o antigo continua preenchido e um decimal antigo inválido não é repassado ([tabela](docs/architecture.md#nomes-e-posições-anteriores)).
* `Render` confere a estrutura e também a chave de acesso, os valores, o tipo de ambiente (`tpAmb`) e os eventos.
* Texto com mais de 2.000 caracteres, ou maior que o espaço do campo, sai cortado com reticências (`...`). Caractere que a fonte embutida não tem sai como `□`.

A lista completa, com as mensagens, está em [docs/api.md](docs/api.md#recusas).

## 🔌 Integração

A biblioteca não interage com o sistema de arquivos após sua distribuição, pois as fontes de texto (Liberation Sans) e a logo obrigatória oficial são embutidos no binário (`//go:embed`).

1. Instancie o `DanfseRenderer` na inicialização do serviço.
2. Confira a origem e a assinatura do XML e forneça o `[]byte` dele ao método `Render()`.
3. O payload `[]byte` do PDF gerado pode ser trafegado diretamente para APIs de email, storages de nuvem (S3) ou repassado ao cliente HTTP, dispensando alocação em disco.

## 🛠️ Testes

Os testes exigem o pacote `poppler-utils` (`pdftotext`, `pdftohtml`, `pdfimages` e `pdftoppm`); sem ele, falham. Usando os mocks embarcados no projeto:

```bash
go test ./...
go run examples/basic/main.go
```

## 📄 Licença

Este projeto é distribuído sob a licença BSD 3-Clause. Veja o arquivo `LICENSE` para mais detalhes.

Dois recursos de terceiros vão embutidos no binário de quem usa a biblioteca:

| Recurso | Origem | Condição de uso |
|---|---|---|
| `fonts/LiberationSans-*.ttf` | [Liberation Fonts 2.1.5](https://github.com/liberationfonts/liberation-fonts/releases/tag/2.1.5), os arquivos do pacote `fonts-liberation` 2.1.5-3 do Debian e do Ubuntu | SIL Open Font License 1.1, em [`fonts/LICENSE`](fonts/LICENSE); inclua esse aviso ao distribuir o seu programa |
| `assets/logo-nfse.png` | [Logos da NFS-e](https://www.gov.br/nfse/pt-br/biblioteca/documentacao-tecnica/logos-da-nfs-e), no portal nacional: a versão horizontal, sem alteração, que o item 2.4.3 da NT 008 manda usar no cabeçalho | marca oficial da NFS-e, fora da licença deste projeto; serve só para identificar o DANFSe |

## 🛡️ Segurança

Para relatar uma vulnerabilidade, siga [SECURITY.md](SECURITY.md).
