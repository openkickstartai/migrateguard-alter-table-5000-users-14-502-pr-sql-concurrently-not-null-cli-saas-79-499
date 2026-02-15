# MigrateGuard

**Stop ALTER TABLE from taking down production.** Static analysis for database migration SQL — catches lock risks, full table rewrites, and missing safety patterns before they hit prod.

One `CREATE INDEX` without `CONCURRENTLY` on a 50M row table = 14 minutes of ACCESS EXCLUSIVE lock = full site outage. MigrateGuard catches it in your PR.

## 🚀 Quick Start

```bash
# Build
go build -o migrateguard .

# Analyze a migration file
./migrateguard migrations/0042_add_index.sql

# JSON output for CI
./migrateguard --format json migrations/*.sql

# SARIF for GitHub Code Scanning
./migrateguard --format sarif migrations/*.sql > results.sarif
```

### Example Output

```
🔴 migrations/0042.sql:3 [MG001] CREATE INDEX without CONCURRENTLY blocks all writes
   Lock: ACCESS EXCLUSIVE
   Fix: Use CREATE INDEX CONCURRENTLY
```

## 🔍 Rules

| Rule | Severity | What it catches |
|------|----------|----------------|
| MG001 | 🔴 High | `CREATE INDEX` without `CONCURRENTLY` |
| MG002 | 🔴 High | `ADD COLUMN ... NOT NULL` without `DEFAULT` |
| MG003 | 🔴 High | `ALTER COLUMN TYPE` (full table rewrite) |
| MG004 | 🟡 Medium | `FOREIGN KEY` without `NOT VALID` |
| MG005 | 🔴 High | `SET NOT NULL` (full table scan) |
| MG006 | 🟡 Medium | `DROP COLUMN` (ACCESS EXCLUSIVE lock) |

## 💰 Pricing

| Feature | Free (OSS) | Pro $79/mo | Enterprise $499/mo |
|---------|-----------|-----------|-------------------|
| 6 core lock-risk rules | ✅ | ✅ | ✅ |
| CLI + JSON + SARIF output | ✅ | ✅ | ✅ |
| GitHub Action / GitLab CI | ✅ | ✅ | ✅ |
| Table size-aware risk scoring | ❌ | ✅ | ✅ |
| Auto-connect to pg_stat for row counts | ❌ | ✅ | ✅ |
| Lock duration estimation (ms) | ❌ | ✅ | ✅ |
| PR comment bot (GitHub/GitLab) | ❌ | ✅ | ✅ |
| Migration history dashboard | ❌ | ❌ | ✅ |
| Approval workflow & audit trail | ❌ | ❌ | ✅ |
| SSO / SAML | ❌ | ❌ | ✅ |
| Slack/PagerDuty integration | ❌ | ❌ | ✅ |
| SOC2/PCI-DSS compliance reports | ❌ | ❌ | ✅ |

## 📊 Why Pay?

**One production lock incident costs $5K–$500K** (downtime, SRE hours, customer churn). MigrateGuard Pro at $79/mo is insurance that pays for itself after preventing a single incident.

- **Free**: Catch the obvious mistakes in CI. Better than nothing.
- **Pro**: Know *how long* the lock will last based on actual table sizes. Get PR comments your team actually reads.
- **Enterprise**: Full audit trail for SOC2/PCI-DSS. Approval workflows so junior devs can't ship dangerous migrations without DBA review.

## CI Integration

```yaml
# .github/workflows/migration-check.yml
- run: |
    go install github.com/migrateguard/migrateguard@latest
    migrateguard --format sarif migrations/*.sql > migrateguard.sarif
- uses: github/codeql-action/upload-sarif@v3
  with:
    sarif_file: migrateguard.sarif
```

## License

BSL 1.1 — Free for teams < 10 devs. Commercial license required for larger teams.
