#!/usr/bin/bash
set -eu

stage=${STAGE:-"stage."}
if (( $# != 2 && $# != 5 )); then
	echo "Usage: $0 token parent_id [anchor before after]" >&2
	exit 1
fi

json=$(jq -cn --arg token "$1" --argjson id "$2" --argjson anchor "${3:-0}" \
	--argjson before "${4:-0}" --argjson after "${5:-24}" \
	'{token: $token, req: {root: $id, leaves: [{id: $id, anchor: $anchor, before: $before, after: $after}]}}')

sed "s/%STAGE%/$stage/g" ./curl/read_tree_json.curl |
curl -K - --data-binary "$json"
