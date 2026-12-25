# Security Policy

## Supported Versions

| Version | Supported |
| :--- | :--- |
| `v0.3.x` (current) | ✅ Yes |
| `< v0.3.0` | ❌ No |

---

## Reporting a Vulnerability

If you discover a security vulnerability in TeamBoard (authentication bypass, privilege escalation, SSRF, XSS, SQL injection, path traversal, etc.), **please do not open a public GitHub issue**.

Instead, report it privately via:
1. **GitHub Security Advisories (preferred)**: Go to **Security → Advisories → Report a vulnerability** in this repository.
2. If you cannot use GitHub Advisories, open a brief issue requesting a private contact channel without posting exploit details or PoCs.

We aim to acknowledge reports within **48 hours** and coordinate remediation and disclosure promptly.

---

## Production Security Baseline

When deploying TeamBoard to a public Linux server, make sure you follow these safeguards:

1. **Strong Secret Key**: Under `APP_ENV=production`, configure a random `SECRET_KEY` of at least 32 bytes (`openssl rand -hex 32`).
2. **HTTPS & Secure Cookies**: Terminate TLS with Caddy or Nginx and keep `COOKIE_SECURE=true`.
3. **No Default Weak Credentials**: Initialize every fresh deployment through `/setup` with a strong administrator password.
4. **SSRF Protection**: Keep `ALLOW_PRIVATE_WEBHOOKS=false` (default) to block loopback and private-network webhook/channel targets unless operating in a strictly isolated intranet.
5. **Least Privilege Runtime**: Run under a dedicated non-root user using `deploy/teamboard.service` (`ProtectSystem=strict`, `NoNewPrivileges=true`) or the official non-root Docker image.
6. **Automated Hot Backups**: Keep `BACKUP_ENABLED=true` enabled and replicate backup snapshots off-host.

---

## Built-in Security Controls

- **Sessions & Authentication**: Opaque server-side session tokens (SHA-256 hashed at rest), `HttpOnly; SameSite=Lax` (`Secure` in production), immediate session revocation on account disable or password reset.
- **Brute-Force & Enumeration Protection**: bcrypt password hashing, constant-time dummy checks against username enumeration, and dual IP/account sliding-window login rate limiting (`429`).
- **Role & Workflow Isolation**: Dedicated Admin Console (`/admin/*`) guarded by `RequireAdmin`; server-enforced `fixed` approval chains preventing client tampering and self-approval.
- **Safe Automation, Exports & Attachments**: Declarative no-code automation engine (no server-side arbitrary code execution) with loop guard; SSRF/redirect-checked HMAC-SHA256 Webhooks; OWASP CSV formula injection sanitization; extension-allowlisted attachment uploads with strict path-traversal guards.
