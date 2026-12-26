# ADR-003 — Permanência do `go-qrcode` para o QR Code

**Data:** 2026-12-25  
**Status:** Aceito

---

## Contexto

O DANFSe leva um QR Code com o endereço de consulta da nota. A biblioteca usa [`github.com/skip2/go-qrcode`](https://github.com/skip2/go-qrcode) desde o início. O projeto está parado: o último commit da branch principal é o `da1b656`, de 17/06/2020, e não há versão publicada, só pseudoversão. As alternativas consideradas foram:

1. Manter o `go-qrcode`
2. Trocar por outra biblioteca de QR Code
3. Copiar o código para dentro deste repositório

## Decisão

O `go-qrcode` fica, em `v0.0.0-20200617195104-da1b6568686e`, o último commit dele.

- **Entrada controlada:** o único texto codificado é o endereço fixo do portal nacional seguido da chave de acesso, que já passou por `parseAccessKey`. Nada mais do XML chega à dependência.
- **Superfície pequena:** código Go puro, sem CGO e sem dependência própria na parte que a biblioteca importa. São usadas duas chamadas, `qrcode.New` e `PNG`.
- **Formato estável:** o QR Code é norma fechada (ISO/IEC 18004), e o texto codificado tem sempre a mesma forma. A falta de versões novas não deixa o resultado defasado.
- **Licença MIT**, compatível com a deste repositório.
- **Versão travada** pela soma em `go.sum`.

A troca traria código novo sem corrigir defeito conhecido, e a cópia passaria a manutenção para cá.

## Consequências

- Não se espera correção do projeto original. O `govulncheck` roda em `scripts/release.sh` antes de cada tag, e vulnerabilidade alcançável impede a versão.
- Falha ao gerar o QR Code recusa o documento: `Render` devolve erro, nunca um DANFSe sem o código.
- No código da biblioteca, a dependência só aparece em `block_header.go`. Trocá-la muda esse arquivo, o teste `key_test.go`, o `go.mod` e o `go.sum`.

A decisão se reabre se surgir uma vulnerabilidade alcançável, se uma versão nova do Go deixar de compilar o pacote ou se a NT mudar o conteúdo do QR Code.
