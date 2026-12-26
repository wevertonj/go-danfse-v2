#!/usr/bin/env bash
set -euo pipefail

readonly GOVULNCHECK="golang.org/x/vuln/cmd/govulncheck@v1.11.0"
readonly VERSION_PATTERN='^v0\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
# Paths Go reads: sources and module files outside the directories it skips (names that
# start with . or _), whatever is under the input directories, and nested repositories,
# which git lists only as "name/".
readonly GO_INPUT_PATTERN='^([^._/][^/]*/)*((testdata|fonts|assets|vendor)(/.*)?|[^._/][^/]*\.(go|s|syso)|go\.(mod|work)|[^._/][^/]*/)$'

usage() {
  cat <<'EOF'
Uso: scripts/release.sh [--dry-run] [--push] v0.x.y

Confere o repositório, roda os testes e a busca de vulnerabilidades e, só então,
cria a tag anotada da versão. Rode na raiz do repositório, na branch main.

  --dry-run  faz todas as conferências, sem criar nem enviar a tag
  --push     envia a tag criada ao origin; sem ela, a tag fica só local
  --help     mostra esta ajuda

Código de saída: 0 pronto, 1 recusado por uma conferência, 2 uso errado.
EOF
}

fail() {
  printf 'erro: %s\n' "$1" >&2
  exit 1
}

usage_error() {
  printf 'erro: %s\nVeja scripts/release.sh --help.\n' "$1" >&2
  exit 2
}

step() {
  printf '==> %s\n' "$1"
}

check_version_format() {
  local version="$1"
  if [[ "$version" =~ $VERSION_PATTERN ]]; then
    return
  fi
  if [[ "$version" =~ ^v([2-9]|[1-9][0-9]+)\. ]]; then
    fail "versão $version recusada: o caminho do módulo não termina em /v2 e, assim, o Go só aceita tags v0 e v1. Este projeto usa v0: informe v0.x.y."
  fi
  if [[ "$version" =~ ^v1\. ]]; then
    fail "versão $version recusada: este projeto ainda publica só em v0. Informe v0.x.y."
  fi
  fail "versão '$version' fora do formato v0.x.y: são três números, sem zero à esquerda e sem sufixo. Exemplo: v0.2.0."
}

check_repository_root() {
  local root
  root="$(git rev-parse --show-toplevel)" ||
    fail "esta pasta não é um repositório git utilizável (a causa está acima). Entre na raiz do repositório e rode de novo."
  if [[ ! "$root" -ef . || ! "${BASH_SOURCE[0]}" -ef scripts/release.sh ]]; then
    fail "o script precisa rodar na raiz do próprio repositório. Entre nela e rode scripts/release.sh."
  fi
}

check_branch() {
  local branch
  branch="$(git symbolic-ref --quiet HEAD)" ||
    fail "o HEAD não está em nenhuma branch. Rode git switch main."
  if [[ "$branch" != refs/heads/main ]]; then
    fail "a branch atual é ${branch#refs/heads/}, e a versão sai só da main. Rode git switch main."
  fi
}

check_clean_tree() {
  local changes
  # core.fsmonitor=false: a faulty monitor could hide a change.
  changes="$(git -c core.fsmonitor=false status --porcelain --untracked-files=all)" ||
    fail "o git não conseguiu ler o estado da árvore (a causa está acima)."
  if [[ -n "$changes" ]]; then
    fail "a árvore não está limpa (?? marca arquivo não rastreado). Faça commit ou retire estes arquivos:"$'\n'"$changes"
  fi

  # git status says nothing about files marked assume-unchanged (lowercase tag in
  # ls-files -v) or skip-worktree (S), even when their content differs from the commit.
  local listing marked
  listing="$(git ls-files -v)" ||
    fail "o git não conseguiu listar os arquivos versionados (a causa está acima), e sem isso não dá para saber se há alteração escondida."
  marked="$(sed -n 's/^[[:lower:]S] //p' <<<"$listing")"
  if [[ -n "$marked" ]]; then
    # Two commands: given both options at once, git applies only the first kind.
    fail "o git não avisa se estes arquivos mudaram, porque estão marcados com assume-unchanged ou skip-worktree. Em cada um, rode git update-index --no-assume-unchanged <arquivo> e depois git update-index --no-skip-worktree <arquivo>, em dois comandos; se a marca vem do sparse-checkout, rode git sparse-checkout disable:"$'\n'"$marked"
  fi
}

# git status hides ignored files, but Go would still compile, embed or read them.
check_no_ignored_inputs() {
  local ignored inputs
  # -z: without it git quotes unusual names, and the pattern would miss them.
  ignored="$(git ls-files -z --others --ignored --exclude-standard | tr '\0' '\n')" ||
    fail "o git não conseguiu listar os arquivos ignorados (a causa está acima)."
  inputs="$(grep -E "$GO_INPUT_PATTERN" <<<"$ignored" || true)"
  if [[ -n "$inputs" ]]; then
    fail "o git ignora arquivos que o Go usaria nas conferências, e eles não estão no commit. Inclua-os com git add --force ou tire-os do repositório:"$'\n'"$inputs"
  fi
}

# Leaves the names of the remote refs in remote_refs, so that no later check mistakes a
# network failure for a missing tag.
read_remote() {
  local listing
  git remote get-url origin >/dev/null 2>&1 ||
    fail "o repositório não tem o remoto origin. Cadastre-o com git remote add origin <endereço>."
  listing="$(git ls-remote --refs origin refs/heads/main 'refs/tags/*')" ||
    fail "não consegui consultar o origin (a causa está acima), e sem ele não dá para saber se a tag já existe. Confira a rede e o acesso ao remoto e rode de novo."
  remote_refs="$(cut -f2 <<<"$listing")"
}

check_tag_is_free_here() {
  local version="$1"
  if git show-ref --verify --quiet "refs/tags/$version"; then
    fail "a tag $version já existe neste repositório. Se ela ainda não foi enviada, envie-a com git push --no-follow-tags origin refs/tags/$version ou apague-a com git tag -d $version; se já foi, escolha a próxima versão."
  fi
}

check_tag_is_free_on_origin() {
  local version="$1"
  if grep -Fxq "refs/tags/$version" <<<"$remote_refs"; then
    fail "a tag $version já existe no origin. Versão publicada não se refaz: escolha a próxima."
  fi
}

is_ancestor() {
  local status=0
  git merge-base --is-ancestor "$1" "$2" || status=$?
  if ((status > 1)); then
    fail "o git não conseguiu comparar a main com a origin/main (a causa está acima). Confira o repositório com git fsck e rode de novo."
  fi
  return "$status"
}

check_main_matches_origin() {
  if ! grep -Fxq refs/heads/main <<<"$remote_refs"; then
    fail "o origin não tem a branch main. Envie-a com git push --no-follow-tags origin main."
  fi
  # --no-tags: the fetch must not create tags here.
  git fetch --quiet --no-tags origin +refs/heads/main:refs/remotes/origin/main ||
    fail "o git fetch da main do origin falhou (a causa está acima). Confira a rede e o acesso ao remoto e rode de novo."

  local head remote
  head="$(git rev-parse --verify refs/heads/main)"
  remote="$(git rev-parse --verify refs/remotes/origin/main)"
  if [[ "$head" == "$remote" ]]; then
    return
  fi
  if is_ancestor "$head" "$remote"; then
    fail "a main está atrás da origin/main. Rode git pull --ff-only origin main."
  fi
  if is_ancestor "$remote" "$head"; then
    fail "a main tem commits que não estão na origin/main. Envie-os com git push --no-follow-tags origin main."
  fi
  fail "a main e a origin/main divergiram. Junte as duas antes de publicar."
}

check_version_is_newest() {
  local version="$1" local_tags tags latest newest
  local_tags="$(git for-each-ref --format='%(refname:strip=2)' refs/tags)"
  tags="$(printf '%s\n' "$local_tags" "${remote_refs//refs\/tags\//}" |
    grep -E "$VERSION_PATTERN" || true)"
  if [[ -z "$tags" ]]; then
    return
  fi
  latest="$(sort -V <<<"$tags" | tail -n 1)"
  newest="$(printf '%s\n' "$latest" "$version" | sort -V | tail -n 1)"
  if [[ "$newest" != "$version" ]]; then
    fail "a versão $version é menor que a última tag, $latest. Escolha uma versão maior que ela."
  fi
}

check_tools() {
  local tool
  for tool in go gofmt; do
    command -v "$tool" >/dev/null ||
      fail "não achei o comando $tool. Instale o Go e ponha a pasta bin dele no PATH."
  done
  command -v pdftotext >/dev/null ||
    fail "não achei o comando pdftotext, que os testes usam para ler o PDF. Instale o pacote poppler-utils."
}

# The environment and go env -w must not change what is checked. Every value is non-empty
# because Go falls back to go env -w when a variable is empty.
pin_go_environment() {
  export GOWORK=off
  export GOFLAGS=-mod=readonly
  # govulncheck is not in go.sum: only the checksum database vouches for it.
  export GOSUMDB=sum.golang.org
  export GONOSUMDB=none
  GOARCH="$(go env GOHOSTARCH)" ||
    fail "o go env falhou (a causa está acima). Confira a instalação do Go."
  export GOARCH
}

check_identity() {
  git var GIT_COMMITTER_IDENT >/dev/null ||
    fail "o git não sabe quem assina a tag. Configure user.name e user.email com git config."
}

run_vulnerability_scan() {
  local output
  if output="$(go run "$GOVULNCHECK" ./... 2>&1)"; then
    printf '%s\n' "$output"
    return
  fi
  printf '%s\n' "$output" >&2
  # go run always exits with 1 and prints the status of the program it ran;
  # govulncheck uses 3 for "vulnerabilities found".
  if grep -Fxq 'exit status 3' <<<"$output"; then
    fail "o govulncheck achou vulnerabilidade que o código alcança (lista acima). Atualize a dependência ou o Go indicado e rode de novo."
  fi
  fail "o govulncheck não terminou (a causa está acima), e sem ele a versão não sai. Se foi a rede, confira o acesso e rode de novo; se foi checksum mismatch, o GOPROXY entregou um módulo diferente do oficial: troque-o."
}

run_code_checks() {
  local unformatted

  step "go mod download"
  go mod download ||
    fail "o go mod download não baixou as dependências (a causa está acima). Se foi a rede, confira o acesso ao GOPROXY e rode de novo; se foi checksum mismatch, o módulo baixado não é o do go.sum: não publique antes de descobrir por quê."

  step "go mod verify"
  go mod verify ||
    fail "o go mod verify falhou (a causa está acima). Se um módulo foi alterado no cache, rode go clean -modcache e tente de novo."

  step "gofmt -l ."
  unformatted="$(gofmt -l .)" ||
    fail "o gofmt não conseguiu ler o código (a causa está acima). Corrija o arquivo apontado."
  if [[ -n "$unformatted" ]]; then
    fail "há arquivos fora do gofmt. Rode gofmt -w neles:"$'\n'"$unformatted"
  fi

  step "go vet ./..."
  go vet ./... || fail "o go vet apontou problema (acima). Corrija-o e rode de novo."

  step "go test -count=1 ./..."
  go test -count=1 ./... || fail "os testes falharam (acima). Corrija-os e rode de novo."

  step "govulncheck ./..."
  run_vulnerability_scan
}

create_tag() {
  local version="$1" commit="$2"
  git tag --annotate --message "$version" "$version" "$commit" ||
    fail "o git não criou a tag $version (a causa está acima). Nada foi enviado."
  printf 'Tag %s criada no commit %s.\n' "$version" "$commit"
}

push_tag() {
  local version="$1"
  # --no-follow-tags: push.followTags would send other tags along.
  git push --no-follow-tags origin "refs/tags/$version:refs/tags/$version" ||
    fail "o envio da tag $version falhou (a causa está acima), e a tag ficou só neste repositório. Para tentar de novo: git push --no-follow-tags origin refs/tags/$version. Para desfazer: git tag -d $version."
  printf 'Tag %s enviada ao origin.\n' "$version"
}

main() {
  local dry_run=false push=false version="" arg commit

  for arg in "$@"; do
    case "$arg" in
      --help)
        usage
        exit 0
        ;;
      --dry-run) dry_run=true ;;
      --push) push=true ;;
      -*) usage_error "argumento desconhecido: $arg." ;;
      *)
        if [[ -n "$version" ]]; then
          usage_error "informe uma versão só; vieram $version e $arg."
        fi
        [[ -n "$arg" ]] || usage_error "a versão veio vazia."
        version="$arg"
        ;;
    esac
  done
  [[ -n "$version" ]] || usage_error "falta a versão, no formato v0.x.y."

  check_version_format "$version"
  command -v git >/dev/null || fail "não achei o comando git. Instale-o e rode de novo."
  check_repository_root
  check_branch
  check_clean_tree
  check_no_ignored_inputs
  check_tag_is_free_here "$version"
  check_tools
  pin_go_environment
  check_identity
  step "Consulta ao origin"
  read_remote
  check_tag_is_free_on_origin "$version"
  check_main_matches_origin
  check_version_is_newest "$version"

  commit="$(git rev-parse --verify HEAD)"
  run_code_checks

  # The checks above take minutes: what was tested must still be what is tagged.
  check_branch
  check_clean_tree
  check_no_ignored_inputs
  if [[ "$(git rev-parse --verify HEAD)" != "$commit" ]]; then
    fail "a main mudou durante as conferências. Rode de novo para testar o commit atual."
  fi

  if "$dry_run"; then
    printf 'Simulação: tudo certo. Criaria a tag %s no commit %s' "$version" "$commit"
    if "$push"; then
      printf ' e a enviaria ao origin.\n'
    else
      printf ', só neste repositório.\n'
    fi
    return
  fi

  create_tag "$version" "$commit"
  if "$push"; then
    push_tag "$version"
  else
    printf 'Ela está só neste repositório. Para enviar: git push --no-follow-tags origin refs/tags/%s\n' "$version"
  fi
}

remote_refs=""
main "$@"
