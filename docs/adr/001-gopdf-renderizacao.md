# ADR-001 — Uso do `gopdf` para geração do PDF

**Data:** 2026-05-11  
**Status:** Aceito

---

## Contexto

O DANFSe exige um PDF A4 com posicionamento preciso de texto, suporte a fontes TrueType, inserção de imagem (logo PNG) e QR Code. A biblioteca precisa operar sem dependências externas de sistema (como LaTeX, Ghostscript ou wkhtmltopdf) e gerar o arquivo inteiramente em memória.

## Decisão

A biblioteca usa [`github.com/signintech/gopdf`](https://github.com/signintech/gopdf) para renderização do PDF.

Características determinantes para a escolha:

- API de posicionamento absoluto em pontos (pt), compatível com as diretrizes de leiaute da NT 008/2026
- Suporte nativo a fontes TrueType (sem conversão prévia)
- Suporte a imagens PNG embutidas
- Saída para `io.Writer` ou `[]byte`, sem escrita obrigatória em disco
- Dependência pura Go — sem CGO, sem binários externos

## Consequências

- O leiaute é construído com coordenadas absolutas (`cmToPt`); qualquer alteração de seção deve manter a coerência das posições verticais documentadas em `docs/layout-guidelines.md`.
- As fontes TrueType (`fonts/LiberationSans-Regular.ttf` e `fonts/LiberationSans-Bold.ttf`) vão embutidas no binário por `//go:embed`. Não há caminho a configurar nem arquivo que possa faltar em tempo de execução.
- Os testes leem o PDF gerado com o Poppler (`pdftotext`, `pdftohtml`, `pdfimages` e `pdftoppm`) e conferem texto, posição, fonte, tamanho, cor e o conteúdo do QR Code. A comparação com o modelo oficial da NT é feita a olho.
