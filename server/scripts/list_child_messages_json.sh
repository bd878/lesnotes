#!/usr/bin/bash
set -eu

stage=${STAGE:-"stage."}
if (( $# != 5 )); then
	echo "Usage: $0 token user parent limit offset" >&2
	exit 1
fi

json=$(jq -cn --arg token "$1" --argjson user "$2" --argjson parent "$3" --argjson limit "$4" --argjson offset "$5" \
	'{token: $token, req: {user: $user, parent: $parent, limit: $limit, offset: $offset}}')

sed "s/%STAGE%/$stage/g" ./curl/list_child_messages_json.curl |
curl -K - --data-binary "$json"
