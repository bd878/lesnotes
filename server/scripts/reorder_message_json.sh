#!/usr/bin/bash
set -eu

stage=${STAGE:-"stage."}
if (( $# != 5 )); then
	echo "Usage: $0 token id parent next prev" >&2
	exit 1
fi

json=$(jq -cn --arg token "$1" --argjson id "$2" --argjson parent "$3" --argjson next "$4" --argjson prev "$5" \
	'{token: $token, req: {id: $id, parent: $parent, next: $next, prev: $prev}}')

sed "s/%STAGE%/$stage/g" ./curl/reorder_message_json.curl |
curl -K - --data-binary "$json"
