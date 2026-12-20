#!/bin/bash
# this script is run if .git exists, every message.
# must remain lightweight
echo "Current Project Info"
foo() (
#	date
	for infofile in "ORCHARD.md" "AGENTS.md" "README.md"; do
		[[ -e $infofile ]] && head --verbose --lines 121 "$infofile" && break
	done
	echo "==> 'Tree ./' <=="
	tree --gitignore -f -i | head -n 90
)
foo
echo
echo end of project info
echo ---
echo
