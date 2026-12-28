#!/usr/bin/bash

# Send a child message

stage=${STAGE:-"stage."}
cookie=${COOKIE:-"cookie.txt"}
parent_id=${1?"Usage: send_child_message.sh parent_id"}

sed -e "s/%STAGE%/$stage/g" \
-e "s/%PARENT_ID%/$parent_id/g" ./curl/send_child_message.curl |
curl -b "$cookie" -v -K -
