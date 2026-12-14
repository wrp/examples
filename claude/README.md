
Set config-target as the target of the symlink CLAUDE_CONFIG_DIR.
(default is ~/.claude, so I'm expecting you to run:

ln -s ${CLAUDE_CONFIG_DIR:-$HOME/.claude} /path/to/config-target
