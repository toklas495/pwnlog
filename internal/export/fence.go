package export

import "strings"

// fenceFor returns a backtick fence of at least 3 that is longer than any run
// of backticks in s, so s can never close its own fence.
func fenceFor(s string) string {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	n := longest + 1
	if n < 3 {
		n = 3
	}
	return strings.Repeat("`", n)
}

// block wraps s in a fenced code block. info is a fixed word such as "text".
func block(s, info string) string {
	f := fenceFor(s)
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return f + info + "\n" + s + f + "\n"
}
