package slogmask

import "regexp"

// Rule describes one string redaction rule.
type Rule struct {
	Name    string
	Pattern *regexp.Regexp
	Mask    func(string) string
}

func (r Rule) apply(s string) string {
	if r.Pattern == nil || r.Mask == nil {
		return s
	}
	return r.Pattern.ReplaceAllStringFunc(s, r.Mask)
}

func defaultRules() []Rule {
	return []Rule{
		{
			Name:    "bearer_token",
			Pattern: regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{12,}`),
			Mask: func(s string) string {
				if len(s) <= 10 {
					return "Bearer ****"
				}
				return s[:7] + keepEdge(s[7:], 4, 4)
			},
		},
		{
			Name:    "email",
			Pattern: regexp.MustCompile(`\b[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}\b`),
			Mask:    maskEmail,
		},
		{
			Name:    "cn_mobile",
			Pattern: regexp.MustCompile(`\b1[3-9]\d{9}\b`),
			Mask:    maskMobile,
		},
		{
			Name:    "cn_id_card",
			Pattern: regexp.MustCompile(`\b[1-9]\d{5}(?:18|19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])\d{3}[\dXx]\b`),
			Mask:    maskIDCard,
		},
		{
			Name:    "bank_card",
			Pattern: regexp.MustCompile(`\b(?:\d[ -]?){16,19}\b`),
			Mask:    maskBankCard,
		},
		{
			Name:    "generic_token",
			Pattern: regexp.MustCompile(`\b(?:sk|pk|ghp|github_pat|glpat|xoxb|xoxp|ak|as)[A-Za-z0-9_\-]{16,}\b`),
			Mask:    maskToken,
		},
	}
}

func maskEmail(s string) string {
	at := -1
	for i := range s {
		if s[i] == '@' {
			at = i
			break
		}
	}
	if at <= 0 {
		return "****"
	}
	return keepEdge(s[:at], 1, 1) + s[at:]
}

func maskMobile(s string) string {
	if len(s) != 11 {
		return keepEdge(s, 3, 4)
	}
	return s[:3] + "****" + s[7:]
}

func maskIDCard(s string) string {
	return keepEdge(s, 6, 4)
}

func maskBankCard(s string) string {
	digits := onlyDigits(s)
	if len(digits) < 16 || len(digits) > 19 {
		return s
	}
	return keepEdge(s, 4, 4)
}

func maskToken(s string) string {
	return keepEdge(s, 4, 4)
}

func keepEdge(s string, left, right int) string {
	rs := []rune(s)
	if len(rs) <= left+right {
		return "****"
	}
	return string(rs[:left]) + "****" + string(rs[len(rs)-right:])
}

func onlyDigits(s string) string {
	buf := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= '0' && r <= '9' {
			buf = append(buf, r)
		}
	}
	return string(buf)
}
