#!/usr/bin/env bash
set -euo pipefail

usage() {
  printf 'Usage: bash scripts/seed-sandbox.sh [--apply] BANK_ACCOUNT_ID [YYYY-MM-DD]\n'
}

apply=false
case ${1:-} in
  --help|-h) usage; exit 0 ;;
  --apply) apply=true; shift ;;
esac
if (( $# < 1 || $# > 2 )) || [[ ! $1 =~ ^[1-9][0-9]*$ ]]; then
  usage >&2
  exit 2
fi

base_url=https://api.sandbox.freeagent.com/v2
configured_url=${FREEAGENT_BASE_URL:-$base_url}
if [[ ${configured_url%/} != "$base_url" ]]; then
  printf 'Refusing to seed: FREEAGENT_BASE_URL must point to %s\n' "$base_url" >&2
  exit 2
fi

account_id=$1
seed_time=$(date -u +%Y-%m-%dT%H:%M:%S)
transaction_date=${2:-${seed_time%%T*}}
if ! jq -en --arg date "$transaction_date" '
  ($date | test("^[0-9]{4}-[0-9]{2}-[0-9]{2}$")) and
  (try ($date + "T00:00:00Z" | fromdateiso8601 | strftime("%Y-%m-%d") == $date) catch false)
' >/dev/null; then
  printf 'Expected a valid transaction date in YYYY-MM-DD format.\n' >&2
  exit 2
fi

seed_id="$seed_time-$$"
account_query=$(jq -nr --arg url "$base_url/bank_accounts/$account_id" '$url | @uri')
endpoint="$base_url/bank_transactions/statement?bank_account=$account_query"
payload=$(jq -n --arg date "$transaction_date" --arg id "$seed_id" '{
  statement: [{
    dated_on: $date,
    amount: -10.80,
    description: ("Sandbox seed: software subscription " + $id),
    fitid: ("freeagent-seed-" + $id),
    transaction_type: "DEBIT"
  }]
}')

printf '%s\n' "$payload"
if [[ $apply == false ]]; then
  printf 'Preview only. Run with --apply to upload to sandbox bank account %s.\n' "$account_id" >&2
  exit 0
fi

if [[ -n ${FREEAGENT_SANDBOX_ACCESS_TOKEN:-} ]]; then
  token=$FREEAGENT_SANDBOX_ACCESS_TOKEN
else
  case $(uname -s) in
    Darwin) cache_dir=$HOME/Library/Caches ;;
    *) cache_dir=${XDG_CACHE_HOME:-$HOME/.cache} ;;
  esac
  cache_file="$cache_dir/freeagent/tokens-api.sandbox.freeagent.com.json"
  if [[ ! -r $cache_file ]] || ! token=$(jq -er '.access_token | strings | select(length > 0)' "$cache_file"); then
    printf 'No sandbox token found. Run freeagent auth login with FREEAGENT_BASE_URL=%s, or set FREEAGENT_SANDBOX_ACCESS_TOKEN.\n' "$base_url" >&2
    exit 1
  fi
fi
if [[ ! $token =~ ^[a-zA-Z0-9._~+/=-]+$ ]]; then
  printf 'The sandbox access token is not a valid bearer token.\n' >&2
  exit 1
fi

if ! response=$(printf 'Authorization: Bearer %s\n' "$token" |
  curl --disable --silent --show-error --proto '=https' --max-time 30 \
    --header @- --header 'Content-Type: application/json' \
    --data-binary "$payload" --write-out '\n%{http_code}' "$endpoint"); then
  printf 'Upload response not received. Check the sandbox before retrying.\n' >&2
  exit 1
fi
status=${response##*$'\n'}
if [[ $status != 200 ]]; then
  printf 'Sandbox upload returned HTTP %s.\n%s\n' "$status" "${response%$'\n'*}" >&2
  if [[ $status == 401 ]]; then
    printf 'Refresh your sandbox login or supply a fresh sandbox token.\n' >&2
  fi
  exit 1
fi

printf 'Statement accepted; verify the import with:\n' >&2
printf '  FREEAGENT_BASE_URL=%s freeagent bank-accounts transactions --account=%s --view=unexplained --from=%s --to=%s\n' \
  "$base_url" "$account_id" "$transaction_date" "$transaction_date" >&2
