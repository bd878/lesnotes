#!/usr/bin/bash
set -eu

stage=${STAGE:-"stage."}
if (( $# != 2 )); then
	echo "Usage: $0 token id" >&2
	exit 1
fi

json=$(jq -cn --arg token "$1" --argjson id "$2" \
	'{token: $token, req: {id: $id}}')

sed "s/%STAGE%/$stage/g" ./curl/resolve_path_json.curl |
curl -K - --data-binary "$json"
