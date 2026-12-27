#!/usr/bin/env bash
# try-release.sh PROGRAM VERSION: one command for each of the five answers. It
# prints the JSON of each, so that two programs can be compared. takebacks only
# reads these commands and never runs them.
set -euo pipefail

program=$1
version=$2

said=$("$program" --version)
[[ "$said" == "takebacks ${version#v}" ]] || { echo "--version says: $said" >&2; exit 1; }

try() {
  local command=$1 line=$2 code=$3 got=0 text
  text=$("$program" "$command") || got=$?
  if [[ "${text%%$'\n'*}" != "$line" || "$got" != "$code" ]]; then
    echo "$command: got $got ${text%%$'\n'*}, want $code $line" >&2
    exit 1
  fi
  got=0
  "$program" --json "$command" || got=$?
  [[ "$got" == "$code" ]] || { echo "--json $command: got $got, want $code" >&2; exit 1; }
}

try 'gh repo archive octo/demo' 'YES no fixed end' 0
try 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' 'UNTIL 7 days after you run it' 0
try 'git reset --hard HEAD~3' 'IF you had no uncommitted changes' 3
try 'rm -rf build' 'NO dependable way back, only a chance to recover some of it' 4
# shellcheck disable=SC2016 # the variable is meant to stay as it is
try 'aws rds delete-db-instance --db-instance-identifier $DB' "DON'T KNOW \$DB has no quotes and could add options" 5
