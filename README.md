# ScaleDown

A TCP proxy with **scale-to-zero** service lifecycle management.
Starts a service on the first incoming connection and shuts it down after an idle timeout, keeping resources free when no clients are connected.

| Pros                                                                                                | Cons                                                                                                                                                           |
| --------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ✅ More resources available for other processes                                                     | 👎 **Cold start delay**: First request to wake a server up takes longer                                                                                        |
| ✅ Allows running many services that are infrequently used that would otherwise not fit into memory | 👎 **Under provisioning**: The system might run out of resources when multiple scaledown services are activated at the same time, causing slowdowns or crashes |

| ✅ If a app memory usage increases over time (memoryleak or in-memory caching) restarting when idle will free that memory

## Installation

```sh
go install github.com/bfanger/scaledown/cmd/scaledown@latest
```

## Usage example

```sh
scaledown -start "docker run -d --name my-app -p 4080:80 nginx:latest" -stop "docker stop my-app && docker rm my-app" -target "localhost:4080" -port 8888 -timeout 300 -v
```

Clients connect to port `8888`, which proxies to nginx at `localhost:4080` which is started on demand.

### Command line flags

| Flag       | Default      | Description                                         |
| ---------- | ------------ | --------------------------------------------------- |
| `-port`    | 8888         | Port the scaledown proxy listen on                  |
| `-target`  | _(required)_ | Address of the service (e.g. `localhost:7777`)      |
| `-timeout` | 300          | Idle timeout in seconds before stopping the service |
| `-start`   | _(required)_ | Shell command to start the service and then exists  |
| `-stop`    | _(required)_ | Shell command to stop the service                   |
| `-v`       | false        | Enable verbose logging                              |

## How It Works

1. **First connection** — The scheduler runs the `-start` command and waits for the target port to become available.
2. **Proxying** — Incoming TCP connections are proxied to the service.
3. **Idle tracking** — When there are no more active connections. The idle timer starts.
4. **Scale-down** — When no the idle timer fires, the `-stop` command runs and the service is shut down.
5. **Next connection** — The cycle repeats from step 1.

## Example use cases

- A self-hosted grafana dashboard that is used occasionally
- Single server hosting many staging environments

## Supported platforms

Works on Linux, macOS and Windows.

## License

MIT
