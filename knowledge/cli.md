# HAP CLI Reference

Version: **0.1.0**

---

## Installation

### From source

```bash
git clone https://github.com/cajoy/hap.git
cd hap
go build ./cmd/hap
```

The binary is written to the current directory. Move it to a location on your
`PATH` (e.g. `/usr/local/bin/hap`) or run it directly with `./hap`.

### go install

```bash
go install github.com/cajoy/hap/cmd/hap@latest
```

Requires Go 1.22 or later.

---

## Commands

### hap init \<name\>

Create a new HAP agent project.

**Usage**

```
hap init <name>
```

**Description**

Creates a new directory with a runnable Go agent project including `hap.yaml`,
`main.go`, `go.mod`, `.env`, `.gitignore`, and `Dockerfile`.

**Example**

```
$ hap init my-agent
Created HAP agent project in my-agent/
```

---

### hap dev [dir]

Build and run your agent locally with hot reload.

**Usage**

```
hap dev [directory]
```

**Description**

Validates `hap.yaml`, loads `.env`, builds the Go agent, and runs it with
formatted event output. A file watcher restarts the agent automatically when
source files change. Agent stdout is parsed as JSONL events and pretty-printed;
stderr is forwarded as debug logs. A heartbeat monitor warns if the agent stops
sending heartbeat events.

Press `Ctrl+C` to stop.

**Flags**

None.

**Example**

```
$ hap dev
$ hap dev ./agents/my-agent
```

---

### hap build [dir]

Build an OCI container image for the agent.

**Usage**

```
hap build [directory]
hap build -d <directory>
```

**Description**

Validates `hap.yaml`, generates a multi-stage Dockerfile if one does not already
exist, and runs `docker build` to produce a tagged container image.

**Flags**

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--dir` | `-d` | `.` | Project directory |

**Example**

```
$ hap build
Building agent...
Build complete!
  Image: my-agent:0.1.0
  Size:  12MB
  Dockerfile: auto-generated (multi-stage Go build)
```

---

### hap run [dir]

Run the agent container image.

**Usage**

```
hap run [directory]
```

**Description**

Runs a Docker container from an image previously built by `hap build`. Loads
`.env` if present and passes variables to the container via `--env-file`.
Stdout is piped through event formatting; stderr is forwarded. The container
is removed automatically on exit (`--rm`). Graceful shutdown is triggered by
`SIGINT` or `SIGTERM`.

Requires Docker to be installed and available on `PATH`.

**Flags**

None.

**Example**

```
$ hap run
Running my-agent:0.1.0 in Docker...
```

---

### hap validate \<file\>

Validate a `hap.yaml` manifest.

**Usage**

```
hap validate <file>
```

**Description**

Reads the specified `hap.yaml` file, validates it against the HAP manifest
JSON Schema, and reports any errors or warnings. Warnings are printed to
stderr in yellow; errors in red. The command exits with code 1 if validation
fails.

**Example**

```
$ hap validate hap.yaml
hap.yaml: valid

$ hap validate bad.yaml
error: line 5: agent.name: required field missing
validation failed with 1 error(s)
```

---

### hap stop [dir] (v0.2)

Stop a running agent.

**Usage**

```
hap stop [directory]
```

**Description**

Stops a running agent process or container started by `hap dev` or `hap run`.

---

### hap logs [dir] (v0.2)

Stream agent event logs.

**Usage**

```
hap logs [directory]
```

**Description**

Streams the JSONL event log for a running or previously-run agent session,
with the same formatting used by `hap dev`.

---

### hap status [dir] (v0.2)

Show agent status.

**Usage**

```
hap status [directory]
```

**Description**

Displays the current status of the agent: whether it is running, its uptime,
container ID (if applicable), and last heartbeat timestamp.

---

### hap publish [dir] (v0.2)

Publish an agent image to a registry.

**Usage**

```
hap publish [directory]
```

**Description**

Pushes a container image built by `hap build` to a remote OCI registry. The
target registry is determined by the manifest configuration.

---

## Global Flags

| Flag | Description |
|------|-------------|
| `--help`, `-h` | Show help for any command |
| `--version`, `-v` | Print the CLI version and exit |

```
$ hap --version
hap version 0.1.0
```

---

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | Error (invalid input, build failure, runtime error, validation failure) |
