#!/bin/sh

# Ideally, we would set config-target as the target of the symlink CLAUDE_CONFIG_DIR,
# (default is ~/.claude): ln -s ${CLAUDE_CONFIG_DIR:-$HOME/.claude} /path/to/config-target

# But, claude writes a *lot* of local settings into that directory.  It's not really a config
# directory, but a local state directory.  So instead of making the top level dir the
# link, you should add links to everything in here.

s=$(cd "$(dirname "$0")" && pwd -P)/config-target
dir=${CLAUDE_CONFIG_DIR:-$HOME/.claude}


for name in \
	CLAUDE.md \
	skills/write-commit-message\
; do
	mkdir -p "$dir/$(dirname "$name")"
	test -L "$dir/$name" && rm "$dir/$name"
	ln -s "$s/$name" "$dir/$name"
done
