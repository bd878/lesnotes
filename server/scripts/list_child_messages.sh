#!/usr/bin/bash

# List user child messages

stage=${STAGE}
cookie=${COOKIE:-"cookie.txt"}
parent_id=${1?"Usage: list_child_messages.sh parent_id limit offset public=-1"}
limit=${2?"Usage: list_child_messages.sh parent_id limit offset public=-1"}
offset=${3?"Usage: list_child_messages.sh parent_id limit offset public=-1"}
public=${4:-"-1"}

public_filter=""

if [[ "$public" == "1" ]]; then
	public_filter="public=1"
elif [[ "$public" == "0" ]]; then
	public_filter="public=0"
fi

sed -e "s/%STAGE%/$stage/g" \
-e "s/%LIMIT%/$limit/g" \
-e "s/%PARENT_ID%/$parent_id/g" \
-e "s/%PUBLIC%/$public_filter/g" \
-e "s/%OFFSET%/$offset/g" ./curl/list_child_messages.curl |
curl -b "$cookie" -s -K -
