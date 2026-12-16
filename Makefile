LEN ?= 12

.PHONY: password passwd
passwd: password
password:
	@perl -E '@s = ((grep !/[ilo]/i, "A".."Z", "a".."z"), 2..9); say map $$s[rand @s], 1..$(LEN)' \
	| while read line; do \
		env <&- | grep -q '^V=' && printf '%s\n' "$$line" >&2; \
		if env <&- | grep -q TMUX; then \
			printf '%s' "$$line" | tmux load-buffer - && \
			echo "copied to tmux paste buffer" >&2; \
		fi; \
		if echo "$$line" | xclip -selection clipboard 2> /dev/null; then echo "copied to clipboard (xclip)"; fi; \
		if echo "$$line" | pbcopy 2> /dev/null; then echo "copied to clipboard (pbcopy)"; fi; \
	done
