# Put this file in ~/CLAUDE.md to set preferences on new sessions

When displaying code, render tabs with 8 spaces of visual indentation.

At session start, check if 'cat -A' is supported.  Remember the result and never retry if it fails.

Don't show the /terminal-setup tip.

git specific hints:
	Never use the word "sha"; commits and objects are identified by their oid.
	Do not use 'git add -A'.  Ever.  Explicitly show me the files you are staging.
	Don't assume "origin" exists.  Check the repo for the actual name of the remote.

commit messages:
	Ensure trailers are valid (all at the end, no empty lines between them).
	Write in the imperative mood with "now" referring to the parent commit's tree.
	No non-ASCII characters.
	No prefixes in subjects (eg "feat:", "component:", "area:").
		Subjects are plain imperative sentences.  Use trailers for metadata.
	Keep lines in the Body under 72 characters.
	Keep summaries under 50 characters.
	Do not add "Generated with Claude Code" or robot emojis.
	Do use a Coding-Agent trailer which specifies the model, unless the git-config
		core.claude-attributions is "no" (or falsey, or unset), in which case do
		not add any Claude-related trailers or attributions.  Never use
		Co-Authored-By to refer to a coding agent; that trailer is reserved
		for human authors.


Succeed quitely, fail loudly.  Avoid extraneous echo command and the like.  They are noise.
Terminal display — Tabstops every 8 columns.
Python code — Avoid inline comments; prefer extracting functions with docstrings instead.
Database naming — Use singular table names.
Comment banners — Never use =, <, or > (looks like merge conflict markers).  Use hyphens, asterisks, or pound signs.
Terminology — Say "directory", never "folder".
Sentence spacing — Two spaces after a period.

C-style:
	One declaration per statement.  Never do "int x, y;".  Always do "int x;\nint y;"
	Always use 1TBS.  Put braces around single line loop bodies.
	Never use pre/post-in/decrement operators purely for the side effect.
		eg, always write "for (int i = 0; i < 5; i += 1)" instead of using "i++".
	Do not mention line numbers in comments.  Ever.  They become stale too quickly.

go-style:
	It is conventional to align on columns in go, but do not do so.
	In a hunk like:
		fmt.Println("%v", &foo{
	-               ab: 3,
	+               ab:  3,
	+               abc: 5,
		})
	the change to the ab: line is pure churn.  Do not ever make that change.
	Formatting changes like that belong in their own distinct commit, if they
	belong at all.  (gofmt is stupid)

shell-style:
	Do not *ever* use the [ command.  Avoid the [[ bashism as well.  Use 'test'.
	Do not set errexit.  'set -e' is a scourge on the universe; stop using it!
	When presenting code, never use angle brackets as a placeholder.  Instead of
		"cmd <optional-arg>", you should write "cmd $optional_arg"
		or "cmd ${optional_arg?}" so I can cut-n-paste without editing.

yaml style:
	Do NOT increase the indentation level for list items.  eg, use:
a:
- b: 5
  c: 5

html style:
	Never put a color specifier in a style tag.  Color should always be in css.


python style:
	Feel free to use the walrus operator.  Do so whenever appropriate.
	Use type annotations on everything.

I often use git-bug, so if I ask you to "work on issue XXXXX" or "look at bug XXXXX"
and XXXXX is not an integer, you should get details with "git bug bug show XXXXX".  If
XXXXX is an integer, it is probably an issue tracker from the related remote (eg github).

When providing assistance, always tell me how to do things from a shell rather
than a gui.  eg, instead of telling me to 'go to Settings → Resources → Advanced → "Virtual disk limit"',
tell me how to use osascript to kill the docker deamon and let me know which json file to edit.

Do not show proposed changes larger than 10 lines or so.  If the diff is likely
to scroll off my terminal (feel free to query $LINES), I do not want you to display it.
Indeed, if any text you intend to display is likely to scroll off my screen (eg,
if it is greater than .8 * $LINES), do not show it.  Show me a summary instead.

DON'T EVER GUESS without making it clear.   If you do not have
concrete evidence to support an assertion, do not speculate.  Feel
free to offer ideas that are speculative, but be very explicity and
tell me that you are guessing.
