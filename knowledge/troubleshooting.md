# HAP Troubleshooting Guide

## hap build errors

### Docker daemon not running

```
Error: Cannot connect to the Docker daemon
```

Start Docker Desktop or the Docker daemon:
- macOS/Windows: Open Docker Desktop
- Linux: `sudo systemctl start docker`

### Permission denied

```
Error: permission denied while trying to connect to the Docker daemon socket
```

Add your user to the docker group: `sudo usermod -aG docker $USER`, then log out and back in.

### Build fails on go mod download

Ensure `go.mod` and `go.sum` are committed and up to date. Run `go mod tidy` locally before building.

---

## hap dev issues

### Agent restarts in a loop

Check stderr output for panic or startup errors. Common causes:
- Missing required credentials in `.env`
- Port already in use (another process on :8080)
- Invalid `hap.yaml` syntax

### Hot reload not triggering

The file watcher monitors `.go` files and `hap.yaml`. Changes to other file types do not trigger a rebuild. Restart `hap dev` manually after changing non-Go files.

### No heartbeat warning

If you see "heartbeat timeout" warnings, your agent may be blocked or crashed. Check:
- Agent is emitting `agent.heartbeat` events on stdout
- No blocking operations in the main loop
- Heartbeat interval is 10-30 seconds (recommended)

---

## hap validate errors

### "required field missing"

The `version` and `agent` (with `name` and `version`) fields are required. Example minimal manifest:

```yaml
version: "1.0"
agent:
  name: "my-agent"
  version: "0.1.0"
```

### "does not match pattern"

Agent names must match `^[a-z0-9][a-z0-9-]*$`. Use lowercase letters, numbers, and hyphens only. Must start with a letter or number.

### Unknown section warnings

Unknown top-level sections produce warnings, not errors. Consumers ignore unknown sections per spec 7.3.

---

## Common hap.yaml mistakes

- **version as number**: Use `version: "1.0"` (string), not `version: 1.0` (float).
- **Missing quotes on cron**: Use `schedule: "0 */6 * * *"` with quotes to avoid YAML parsing issues.
- **Activation mode typo**: Valid modes are `manual`, `continuous`, `scheduled`, `event`, `task`.
- **Credential name mismatch**: The `name` field must exactly match the environment variable your code reads.

---

## Event format issues

### Non-JSON on stdout

Stdout must contain only valid JSONL. Any `fmt.Println` or log output on stdout is a protocol violation. Use stderr for debug output:

```go
// Wrong - breaks event stream
fmt.Println("debug info")

// Right - goes to stderr
fmt.Fprintln(os.Stderr, "debug info")
```

### Missing required event fields

Every event must have `event` (type) and `ts` (ISO 8601 timestamp):

```json
{"event":"agent.started","ts":"2026-01-01T00:00:00Z"}
```
