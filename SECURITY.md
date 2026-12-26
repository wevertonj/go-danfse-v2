# Política de segurança

## Versões atendidas

Só a versão mais recente (`v0.x.y`) recebe correção de segurança. Atualize antes de relatar:

```bash
go get github.com/wevertonj/go-danfse-v2@latest
```

## Como relatar uma vulnerabilidade

Use o canal privado do GitHub: [Report a vulnerability](https://github.com/wevertonj/go-danfse-v2/security/advisories/new), na aba **Security** do repositório. Só quem mantém o projeto lê o relato.

Não abra issue nem pull request público antes da correção.

| Informe | Exemplo |
|---|---|
| Versão da biblioteca e do Go | `v0.1.0`, `go1.26` |
| Função chamada | `Render` ou `ParseXML` |
| O que acontece | travamento, consumo de memória, dado errado no PDF |
| Como reproduzir | o menor XML possível, com dados fictícios |

**Nunca envie XML, PDF ou certificado de cliente**, nem no canal privado: troque nomes, documentos, endereços e chaves por dados inventados.

## O que é vulnerabilidade neste projeto

| Caso | É? |
|---|---|
| XML que derruba o processo ou consome memória ou tempo sem limite | sim |
| Nota ou evento lido de um jeito que muda o que o PDF mostra: valor, parte, chave ou situação | sim |
| Falha em dependência que a biblioteca alcança | sim |
| Assinatura digital, autorização na Sefin Nacional ou registro do evento não conferidos | não: é o limite documentado em [O que a biblioteca não verifica](README.md#-o-que-a-biblioteca-não-verifica) |
| Diferença de leiaute sem efeito sobre o dado mostrado | não: abra uma issue comum |
