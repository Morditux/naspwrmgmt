# NAS

`nas` is a small Go command-line tool for remotely controlling the power state
of a QNAP NAS.

It provides two commands:

- `sleep` connects to the NAS over SSH and starts QNAP's S3 suspend script.
- `wake` sends a Wake-on-LAN magic packet to the NAS and waits for it to boot.

## Features

- QNAP deep sleep (S3 suspend-to-RAM) through SSH
- Wake-on-LAN through a UDP broadcast on port 9
- Support for custom SSH ports
- MAC addresses accepted with `:` or `-` separators
- No configuration file or stored credentials
- Single, portable Go binary

## Requirements

### Build requirements

- Go 1.25.5 or later

### NAS and network requirements

- A QNAP NAS whose firmware provides `/etc/init.d/pw_sleep.sh`
- SSH enabled on the NAS for the `sleep` command
- A NAS account allowed to run the QNAP sleep script
- Wake-on-LAN enabled on the NAS for the `wake` command
- A network that permits UDP broadcasts to `255.255.255.255:9`
- The client normally needs to be on the same broadcast domain/VLAN as the NAS

QNAP model and firmware support for S3 sleep and Wake-on-LAN varies. Confirm
that both features are supported and enabled on your device before using this
tool.

## Installation

Clone the repository and build the binary:

```bash
git clone <repository-url>
cd nas
go build -o nas .
```

Optionally, install it into your configured Go binary directory:

```bash
go install .
```

Make sure that `GOBIN`, or the `bin` directory under `GOPATH`, is included in
your `PATH`.

## Usage

```text
nas <sleep|wake> [options]
```

### Put the NAS to sleep

```bash
nas sleep -host <IP_ADDRESS> -user <USERNAME> -pass <PASSWORD> [-port 22]
```

Example:

```bash
nas sleep \
  -host 192.168.1.50 \
  -user admin \
  -pass 'your-password'
```

Using a non-default SSH port:

```bash
nas sleep \
  -host 192.168.1.50 \
  -port 2222 \
  -user admin \
  -pass 'your-password'
```

The command opens an SSH connection and starts:

```sh
/etc/init.d/pw_sleep.sh &
```

It does not wait for the remote script to finish because the NAS is expected to
interrupt the SSH connection while entering suspend mode.

#### `sleep` options

| Option | Required | Default | Description |
| --- | --- | --- | --- |
| `-host` | Yes | — | IP address or hostname of the QNAP NAS |
| `-user` | Yes | — | SSH username |
| `-pass` | Yes | — | SSH password |
| `-port` | No | `22` | SSH port |

### Wake the NAS

```bash
nas wake -mac <MAC_ADDRESS>
```

Examples:

```bash
nas wake -mac AA:BB:CC:DD:EE:FF
nas wake -mac AA-BB-CC-DD-EE-FF
nas wake -mac AABBCCDDEEFF
```

The command sends a standard Wake-on-LAN magic packet to
`255.255.255.255:9`. It then waits 60 seconds before returning to allow the NAS
to boot.

#### `wake` options

| Option | Required | Description |
| --- | --- | --- |
| `-mac` | Yes | Six-byte MAC address of the NAS |

## How it works

### Sleep sequence

1. Validate the required SSH connection options.
2. Connect to the NAS with password authentication and a 10-second timeout.
3. Open an SSH session.
4. Start the QNAP deep-sleep script in the background.
5. Report that the command was sent and close the client connection.

### Wake sequence

1. Remove `:` and `-` separators from the supplied MAC address.
2. Decode and validate the six-byte hardware address.
3. Build a magic packet containing six `0xFF` bytes followed by the MAC address
   repeated 16 times.
4. Send the packet as a UDP broadcast on port 9.
5. Wait 60 seconds for the NAS to start.

## Security considerations

The current implementation is intentionally minimal. Review these points before
using it in a sensitive environment:

- The SSH host key is accepted without verification. This makes initial setup
  simple, but it does not protect against a man-in-the-middle attack.
- The SSH password is passed as a command-line argument. Depending on the
  operating system, it may be visible in shell history or process listings.
- Password authentication is the only supported SSH authentication method.
- Wake-on-LAN packets are unauthenticated broadcasts. Any device with access to
  the broadcast network may be able to send them.

Avoid reusing privileged credentials, restrict SSH access to trusted networks,
and remove commands containing passwords from shell history where appropriate.

## Troubleshooting

### SSH connection fails

- Verify that the NAS is powered on and reachable.
- Confirm that SSH is enabled in QTS or QuTS hero.
- Check the SSH port, username, password, firewall rules, and account
  permissions.
- Confirm that the client can reach the NAS address over TCP.

### The sleep command is accepted but the NAS stays awake

- Check that the NAS model and firmware support S3 suspend.
- Verify that `/etc/init.d/pw_sleep.sh` exists on the NAS.
- Confirm that the SSH user is permitted to execute the script.
- Check for applications, storage operations, or services that prevent sleep.

### The magic packet is sent but the NAS does not wake

- Enable Wake-on-LAN in the NAS settings.
- Verify that the MAC address belongs to the correct network interface.
- Make sure the NAS remains connected to power and Ethernet while asleep.
- Run the command from the same subnet or configure directed broadcasts on the
  network.
- Check local firewall, VPN, Wi-Fi isolation, VLAN, and router broadcast rules.

## Development

Download dependencies:

```bash
go mod download
```

Run the project:

```bash
go run . <sleep|wake> [options]
```

Run the available validation commands:

```bash
go test ./...
go vet ./...
```

The project currently has no automated test files.

## Project structure

```text
.
├── main.go   # CLI parsing, SSH sleep command, and Wake-on-LAN implementation
├── go.mod    # Go module and dependency declarations
├── go.sum    # Dependency checksums
├── cdc.md    # Original French functional specification
├── LICENSE   # MIT License
└── README.md # Project documentation
```

## Limitations

- Designed specifically around QNAP's `/etc/init.d/pw_sleep.sh` script
- Uses password-based SSH only
- Does not verify SSH host keys
- Uses the fixed broadcast destination `255.255.255.255:9`
- Uses a fixed 60-second wait after sending a Wake-on-LAN packet
- Does not check whether the NAS actually entered sleep or completed its boot

## License

This project is licensed under the [MIT License](LICENSE).
