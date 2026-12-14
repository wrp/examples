--
name: write-commit-message
description: Instructions to use when writing a commit message
--

When you are writing a commit message for git:
* ensure that all trailers are valid (all at the end, no empty lines between them)
* Write in the imperative mood with "now" referring to the parent commit's tree.
* No non-ASCII characters.
* No prefixes in subjects (eg "feat:", "component:", "area:").
* Subjects are plain imperative sentences.  Use trailers for metadata.
* Keep lines in the Body under 72 characters.
* Keep summaries under 50 characters.
* Do not add "Generated with Claude Code" or robot emojis.
* Do use a Coding-Agent trailer which specifies the model, unless the git-config
		core.claude-attributions is "no" (or falsey, or unset), in which case do
		not add any Claude-related trailers or attributions.  Never use
		Co-Authored-By to refer to a coding agent; that trailer is reserved
		for human authors.
