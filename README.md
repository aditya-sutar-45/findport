# findport

`findport` is a small interactive command-line tool for finding TCP processes listening on a port and optionally terminating one. It uses `lsof` to discover listeners, then presents the matching processes in a terminal interface with a confirmation step before killing the selected process.

## Requirements

- Go **1.26.5** or newer (as specified by `go.mod`)
- [`lsof`](https://github.com/lsof-org/lsof) available on your `PATH`
- A terminal that supports the Bubble Tea TUI

## Build

Clone the repository and build the executable:

```sh
git clone https://github.com/aditya-sutar-45/findport.git
cd findport
make build
```

This creates `./findport`. You can also build directly with Go:

```sh
go build -o ./findport ./cmd/findport
```

## Usage

Pass the port number as the only argument:

```sh
./findport 8080
```

If one or more TCP listeners are found, use **Up/Down** to select a process and press **Enter** to open the confirmation prompt. Choose **Yes** with the arrow keys and press **Enter** to terminate the selected process. Choosing **No**, or quitting with **q**, **Esc**, or **Ctrl+C**, leaves it running. If there are no listeners, the tool reports that and exits.

The tool validates that the port is an integer from 1 through 65535. Terminating a process may require sufficient permissions; it uses the current user's permissions and reports errors if it cannot kill the process.

## Development

Run the test suite:

```sh
go test ./...
```

Build the binary:

```sh
make build
```

Remove the generated binary:

```sh
make clean
```

`scripts/duplicate-listeners.sh` is a helper for creating two local TCP listeners (default port `8000`) for manual testing. It requires Bash and Python 3; stop it with **Ctrl+C** to clean up the listeners.

## How it works

The application invokes `lsof` with TCP listening-state and numeric-address options, parses the returned process IDs, command names, and user IDs, and displays them using [Bubble Tea](https://github.com/charmbracelet/bubbletea). Process termination happens only after selecting a listener and affirming the confirmation prompt.
