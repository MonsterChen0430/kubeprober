#!/bin/bash

#set -o errexit

mods=($@)

echo ${mods[@]}

cd "$(dirname "${BASH_SOURCE[0]}")"

if [ ${#mods[@]} != 0 ]; then
    if [ ! -f "${mods[0]}"/main ]; then
      echo "warning: no main file under path /checkers/$app"
      exit 1
    else
      chmod +x "${mods[0]}"/main
    fi
      echo "start to run ${mods[0]}"
  kubectl probe shell /checkers/${mods[0]}/main ${@:2}
  exit 0
fi
for app in $(find * -maxdepth 0 -type d)
do
  if [ ! -f "$app"/main ]; then
    echo "warning: no main file under path /checkers/$app"
    exit 1
  else
    chmod +x "$app"/main
  fi
  echo "start to run $app"
  kubectl probe shell  /checkers/$app/main
done
