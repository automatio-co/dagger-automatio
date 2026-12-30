#!/usr/bin/env bash
# Calls every function with a made-up key. The answer "does not know this API
# key" comes from the real API, so the program was installed, its flags are
# right and the key reached it.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export AUTOMATIO_API_KEY=aut_FAKE_madeUp

expect() {
  local want="$1" said
  shift
  said="$(dagger --progress report -m . api call --api-key env://AUTOMATIO_API_KEY "$@" 2>&1 || true)"
  if [[ "$said" == *"$want"* ]]; then echo "ok   $1 $2: $want"; else
    echo "FAIL $*"
    echo "$said"
    exit 1
  fi
}

unknown="does not know this API key"
expect "$unknown" search --query "hello world"
expect "$unknown" search --query "--not-a-flag"
expect "$unknown" read --url https://example.com
expect "$unknown" screenshot --url https://example.com --device mobile --full-page size
expect "$unknown" run --goal "Say hello" --input ./README.md --wait-minutes 1 --model some/model
expect "the goal is empty" run --goal " "
expect "wait-minutes must be 1 or more" run --goal "Say hello" --wait-minutes 0
expect "automatio 1.1.0" container with-exec --args automatio,--version stdout
expect "automatio 1.0.0" --version 1.0.0 container with-exec --args automatio,--version stdout
echo "all good"
