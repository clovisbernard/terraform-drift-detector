# Security Policy

## Supported versions

Security fixes are applied to the latest commit on the `main` branch.

## Reporting a vulnerability

Please do not disclose vulnerabilities in a public issue. Use GitHub's private
vulnerability reporting feature on the repository's **Security** tab.

Include the affected component, reproduction steps, potential impact, and any
suggested mitigation. You should receive an initial acknowledgement within
seven days.

## Operational security

- Run cloud scans with read-only credentials and least-privilege IAM policies.
- Never commit Terraform state, AWS credentials, API keys, or SQLite databases.
- Set `api.api_key` before exposing the REST API beyond localhost.
- Do not expose the dashboard directly to the public internet.
