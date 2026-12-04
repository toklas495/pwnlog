package export

import "regexp"

type rule struct {
	re   *regexp.Regexp
	repl string
}

// Redaction hides common secrets. It is best effort: it does not understand
// every format and it never touches images or other binary files.
type Redaction struct{ rules []rule }

// NewRedaction compiles the redaction rules.
func NewRedaction() *Redaction {
	mk := func(p, r string) rule { return rule{regexp.MustCompile(p), r} }
	return &Redaction{rules: []rule{
		// Authorization: x, curl -H 'Cookie: x', {"Authorization": "x"}
		mk(`(?i)(\b(?:authorization|proxy-authorization|set-cookie|cookie|x-api-key|x-auth-token|x-csrf-token)["']?[ \t]*[:=][ \t]*["']?)[^\r\n"']*`, "${1}[REDACTED]"),
		mk(`(?i)\bbearer[ \t]+[A-Za-z0-9._~+/=-]{8,}`, "Bearer [REDACTED]"),
		mk(`eyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]*`, "[REDACTED]"),
		mk(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`, "[REDACTED]"),
		mk(`\bgh[pousr]_[A-Za-z0-9]{30,}`, "[REDACTED]"),
		mk(`\bxox[abprs]-[A-Za-z0-9-]{10,}`, "[REDACTED]"),
		mk(`(?i)([?&;](?:access_token|api_key|apikey|token|secret|password|passwd|sessionid|session)=)[^&\s"'#<>]+`, "${1}[REDACTED]"),
	}}
}

// Redact returns s with secrets replaced by [REDACTED].
func (r *Redaction) Redact(s string) string {
	for _, ru := range r.rules {
		s = ru.re.ReplaceAllString(s, ru.repl)
	}
	return s
}
