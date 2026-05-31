# Security Policy

## Supported Versions

The latest minor version receives security fixes.

## Reporting a Vulnerability

Please do not open a public issue for a suspected sensitive-data leak.

Send a private report to the maintainer with:

- A minimal reproduction
- Expected and actual redaction output
- Go version
- Whether the leak is from string, JSON, struct, map or `log/slog`

We will prioritize rules that can cause credentials, tokens, passwords or personal identifiers to be written to logs.
