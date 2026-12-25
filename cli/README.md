# PXF CLI

The [`pxf` shell script](../server/pxf-service/src/scripts/pxf) loads the local PXF environment and manages the JVM. It delegates cluster operations and local health checks to the Go binary `pxf-cli`.

- [`pxf cluster`](../docs/ref/pxf-cluster.md) runs commands across the Cloudberry cluster.
- [`pxf start` and `pxf status`](../docs/ref/pxf.md) use `pxf-cli host status` to check the local server without connecting to Cloudberry.

## Getting Started

Follow the [PXF development instructions](../README.md) and install [Go](https://golang.org/doc/) 1.25 or later. Run these commands from the `cli/` directory.

```bash
make build
./build/pxf-cli host status --help
make test
```

`make test` runs the Go tests under `internal/` and the Ginkgo suites in `cmd/` and `end_to_end/`. To install the binary in `$PXF_HOME/bin`, run `make install`. The top-level `make install-server` target also installs the CLI.

## Checking the local server

Use `pxf status` for routine checks. To run the same probe directly from `cli/`, specify the port PXF listens on.

```bash
./build/pxf-cli host status --port 5888
```

| Flag | Default | Purpose |
| --- | --- | --- |
| `--port` | `5888` | TCP port on `localhost`. The shell script passes `$PXF_PORT` explicitly. |
| `--attempts` | `1` | Maximum number of startup probes. The CLI waits one second between attempts. |
| `--verbose-after` | `0` | Number of failed probes before the CLI starts reporting retries. Zero reports every retry. |

The CLI sends `HEAD /` until it receives the `Server: PXF Server` header or runs out of attempts. Once it finds PXF, it sends a single `GET /actuator/health`. It exits with code `0` for an HTTP 2xx response with a top-level JSON `status` of `UP` and `1` on failure.

`pxf start` passes `--attempts 300 --verbose-after 10` to allow time for Spring Boot to start. An unsuccessful health check ends the command immediately, even if startup attempts remain.

[`cmd/host.go`](cmd/host.go) defines the Cobra flags and reports retries. [`internal/host/health.go`](internal/host/health.go) implements the HTTP probes and retry loop. Run `go test ./internal/host` to test them without a running PXF server.

## Debugging the CLI on a live system

Because it's hard to mock out a Greenplum cluster, it's useful to debug on a real live cluster. We can do this using the [`delve`](https://github.com/go-delve/delve) project.

1. Install `dlv` command, see [here](https://github.com/go-delve/delve/blob/master/Documentation/installation/linux/install.md) for more details:

```bash
go install github.com/go-delve/delve/cmd/dlv@latest
```

2. Optionally create a file with a list of commands, this could be useful to save you from re-running commands. You can actually run them with the `source` command in the `dlv` REPL:

```
config max-string-len 1000
break vendor/github.com/apache/cloudberry-go-libs/cluster/cluster.go:351
continue
print commandList
```

3. Run the `dlv` command to enter the interactive REPL:

```bash
cd ~/workspace/pxf/cli
GPHOME=/usr/local/greenplum-db dlv debug pxf-cli -- cluster restart
```

The [help page for dlv](https://github.com/go-delve/delve/tree/master/Documentation/cli) is useful.

## IDE Setup (GoLand)
* Start GoLand. Click "Open" and select the cli folder inside the pxf repo.
* Open preferences/settings and set under GO > GoPath, set Project GoPath to ~/workspace/pxf/cli/go or the equivalent.
* Under GO > Go Modules, select the enable button and leave the environment field empty.
* Check that it worked by running a test file (ex: go test pxf-cli/cmd)
