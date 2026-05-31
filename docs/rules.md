# Redaction Rules

This document explains the built-in rule behavior and the reason behind each default.

## Field Name Rules

Values are fully redacted when the field name clearly represents a secret:

- `password`, `passwd`, `pwd`
- `token`, `access_token`, `refresh_token`, `id_token`
- `secret`, `secret_key`, `client_secret`
- `authorization`, `auth`, `cookie`
- `api_key`, `apikey`, `private_key`
- `ak`, `sk`

Short keys such as `ak` and `sk` only match exactly. This avoids false positives such as `task_id`.

## Value Format Rules

Values are partially redacted when they match a known sensitive format:

| Rule | Keeps | Example |
| --- | --- | --- |
| Mainland China mobile | first 3 + last 4 | `138****8000` |
| Email | first and last local-part chars | `a****e@example.com` |
| Chinese ID card | first 6 + last 4 | `110101****1234` |
| Bank card | first 4 + last 4 | `6222****2020` |
| Bearer token | `Bearer ` prefix + token edge | `Bearer abc****wxyz` |

## Rule Design

Rules should be conservative. A new rule should be added only when:

- The sensitive format is common enough to be useful.
- The false positive risk is explainable.
- Tests cover both redaction and non-redaction cases.
