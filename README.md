# ifacelist

ifacelist prints network interfaces as a stable table with name, state, MTU, and addresses. It is a small Go command that uses only the standard library, so the output is easy to pipe into logs or compare between hosts.

## Quick start

Install from source:

```sh
go install github.com/anokokorin/ifacelist@latest
```

Build a local binary instead:

```sh
go build -o ifacelist .
./ifacelist --up-only
```

Show only interfaces that are up:

```sh
ifacelist --up-only
```

Example output:

```text
NAME   STATE  MTU    ADDRESSES
eth0   up     1500   192.0.2.10/24, 2001:db8::10/64
lo     up     65536  127.0.0.1/8, ::1/128
tun0   down   1400   -
```

Rows are sorted by interface name. Addresses are sorted as strings and joined with commas. Interfaces without addresses show a single dash.

## Options

| Flag | Default | Description |
| --- | --- | --- |
| `--up-only` | `false` | Hide interfaces whose operational state is down. |
| `--no-header` | `false` | Omit the header row, useful when appending to logs. |

The command exits with status 1 when the interface list cannot be read or when an unknown flag is supplied.

## Exit status

The command exits with status 0 on success. It exits with status 1 when the interface list cannot be read or a flag is rejected, and it does not write a partial table after a collection error.

## Output format

The table has four columns and a single header row:

- `NAME` is the interface name from the operating system.
- `STATE` is `up` or `down` based on the interface flag bits.
- `MTU` is the maximum transmission unit as an integer.
- `ADDRESSES` is a comma-separated list, or `-` when the interface has no address.

## How it works

The collector calls `net.Interfaces`, reads addresses for each interface, and converts the flag bits into a simple up/down state. The table writer uses `text/tabwriter` with a fixed padding so the columns stay readable without manual spacing.

## Development

Run the tests with:

```sh
go test ./...
```

The tests cover filtering, table output, option parsing, and the error path for the interface lister. The code has no external modules and no cgo.

## Limitations

- Addresses are shown as returned by the Go standard library; interface aliases are not expanded.
- MTU values are printed as integers and are not validated.
- The table is intended for people and simple logs, not as a machine-readable format.

## License

MIT. See [LICENSE](LICENSE).
