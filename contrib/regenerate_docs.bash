#!/bin/bash
supported_files=(
	flags
	slash
	keybinds
)
prefix="for our TUI, use create_file to "
suffix="use nice markdown."
prompts=(
	"$prefix update docs/helpflags.md based on ./flags.txt file. $suffix"
	"$prefix update docs/helpslash.md based on ./slashcommands.go file. $suffix"
	"$prefix update docs/helpkeybinds.md based on ./tuiloop.go file. $suffix"
)

if [[ $# -gt 0 ]]; then
	files=("${@}")
else
	files=("${supported_files[@]}")
fi

for file in "${files[@]}"; do
	if [[ ! " ${supported_files[@]} " =~ " ${file} " ]]; then
		echo "Unsupported file: $file. Supported files are: ${supported_files[@]@Q}" 1>&2
		exit 1
	fi
	echo "Generating help for $file" 1>&2
	echo Prompt: "${prompts[$file]}" 1>&2
	ORCHARD_TOOLS=../otools orchard-io --system "${prompts[$file]}" > "docs/help${file}.md.tmp" || exit 1
	mv "docs/help${file}.md.tmp" "docs/help${file}.md" || exit 2
done
