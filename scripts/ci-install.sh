#!/bin/bash
# Keep unrelated vendor repositories on the hosted image out of CI installs.
set -euo pipefail
test "${GITHUB_ACTIONS:-}" = true
test "${RUNNER_ENVIRONMENT:-}" = github-hosted
source_list=/etc/apt/sources.list.d/ubuntu.sources
if ! test -s "$source_list"; then
    source_list=/etc/apt/sources.list
    test -s "$source_list"
fi
apt=(sudo apt-get -o "Dir::Etc::sourcelist=$source_list" -o Dir::Etc::sourceparts=-)
"${apt[@]}" update
"${apt[@]}" install -y "$@"
