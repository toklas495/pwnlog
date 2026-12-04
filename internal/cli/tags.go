package cli

import "strings"

const spaceChars = " \t\r\n"

// parseTrailingTags strips a run of #word tokens at the very end of text.
// A # anywhere else (URL fragments, payloads) is left alone, and the rest of
// the text keeps its original whitespace and newlines.
func parseTrailingTags(text string) (string, []string) {
	rest := strings.TrimRight(text, spaceChars)
	var tags []string
	for {
		i := strings.LastIndexAny(rest, spaceChars)
		tok := rest[i+1:]
		if len(tok) < 2 || tok[0] != '#' || !validTagToken(tok[1:]) {
			break
		}
		tags = append(tags, strings.ToLower(tok[1:]))
		if i < 0 {
			rest = ""
			break
		}
		rest = strings.TrimRight(rest[:i], spaceChars)
	}
	if len(tags) == 0 {
		return text, nil
	}
	for l, r := 0, len(tags)-1; l < r; l, r = l+1, r-1 {
		tags[l], tags[r] = tags[r], tags[l]
	}
	return rest, tags
}

func validTagToken(s string) bool {
	if s == "" || len(s) > 32 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

// parseTagList parses "a,b,#c" from a -t flag.
func parseTagList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		part = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(part), "#"))
		if validTagToken(part) {
			out = append(out, part)
		}
	}
	return out
}
