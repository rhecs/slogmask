package slogmask

import "strings"

// Option customizes a Masker.
type Option func(*Masker)

// WithRule appends a custom string redaction rule.
func WithRule(rule Rule) Option {
	return func(m *Masker) {
		m.rules = append(m.rules, rule)
	}
}

// WithRules replaces the default string redaction rules.
func WithRules(rules ...Rule) Option {
	return func(m *Masker) {
		m.rules = append([]Rule(nil), rules...)
	}
}

// WithSensitiveKeys appends key names that should always be fully redacted.
func WithSensitiveKeys(keys ...string) Option {
	return func(m *Masker) {
		for _, key := range keys {
			key = strings.TrimSpace(strings.ToLower(key))
			if key != "" {
				m.sensitiveKeys[key] = struct{}{}
			}
		}
	}
}

// WithMask replaces the text used when an entire value is sensitive.
func WithMask(mask string) Option {
	return func(m *Masker) {
		if mask != "" {
			m.mask = mask
		}
	}
}
