#!/bin/bash
supported_files=(
	flags
	slash
	keybinds
)
prefix="for our TUI, provide a new version of "
suffix="you may read any files you like, use nice markdown. do not edit filesystem, only output the markdown of the new version. ignore docs/ directory as they might be outdated/inaccurate."
declare -A prompts
prompts["flags"]="$prefix docs/helpflags.md based on ./flags.txt file. $suffix"
prompts["slash"]="$prefix docs/helpslash.md based on ./slashcommands.go file. $suffix"
prompts["keybinds"]="$prefix docs/helpkeybinds.md based on ./tuiloop.go file. $suffix"

if [[ $# -gt 0 ]]; then
	files=("${@}")
else
	files=("${supported_files[@]}")
fi

for file in "${supported_files[@]}"; do
	if [[ ! " ${files[@]} " =~ " ${file} " ]]; then
		continue
	fi
	echo "Generating help for $file" 1>&2
	echo Prompt: "${prompts[$file]}" 1>&2
	ORCHARD_TOOLS=../otools orchard-io --tool read_file_v2,edit_replace <<<"${prompts[$file]}" | tee -a /dev/tty >"docs/help${file}.md.tmp" || exit 1
	grep Error: "docs/help${file}.md.tmp" && exit 1
	mv "docs/help${file}.md.tmp" "docs/help${file}.md" || exit 2
done
