# unifi-cli

> **Unofficial project.** unifi-cli is an independent community tool and is not affiliated with, endorsed by, or sponsored by Ubiquiti Inc. UniFi is a trademark of Ubiquiti Inc.

Neither the author nor users of this project own the UniFi brand; Ubiquiti Inc. owns it.

Manage a **local** UniFi Network controller from the terminal. The v1 release
uses the official local Network integration API
for its stable surface, emits a versioned JSON contract for automation, and
plans every mutation before it can apply.

> **Local controller only.** This CLI talks directly to the on-network UniFi
> Network Application or Cloud Gateway. It does not use UniFi Site Manager,
> UniFi cloud APIs, or the remote Connector examples shown in the upstream API
> reference.

The compatibility target is UniFi Network **10.4.57 and newer**. The current
implementation is schema- and fixture-validated against the official 10.4.57
API. The `v1.0.0` candidate completed the guarded read-only suite and
disabled, exactly cleaned-up lifecycles for all seven DNS policy types on
10.5.67. The `v1.1.0` candidate passed the read-only suite on 10.6.109,
and the `v1.2.0` candidate passed it on 11.1.65. See
[Compatibility](docs/compatibility.md) for the exact status, TLS exception,
and limits.

## Install v1

Install the current stable release:

```bash
go install github.com/noahjenkins/unifi-cli/cmd/unifi@v1.2.0
unifi --version
unifi version --json
```

Release archives with checksums, CycloneDX SBOMs, and provenance are attached
to each [GitHub release](https://github.com/NoahJenkins/Unifi-CLI/releases).
To build an unreleased source checkout instead, use the Go version declared in
`go.mod`:

```bash
go build -o dist/unifi ./cmd/unifi
./dist/unifi --help
./dist/unifi version
```

Do not treat a locally built `dev` version as a published release. Release builds
populate the version, commit, and build date through linker metadata.
Tagged `go install` builds report the tag version, but their `commit` and
`build_date` remain `unknown`. Use a verified release archive when you need
authoritative full build metadata, checksums, CycloneDX SBOMs, and provenance.

## Quick start

Copy and edit the non-secret controller configuration:

```bash
mkdir -p ~/.config/unifi-cli
cp configs/config.example.yaml ~/.config/unifi-cli/config.yaml
$EDITOR ~/.config/unifi-cli/config.yaml
```

```yaml
host: controller.lan
port: 443
# ca_cert: /path/to/controller-ca.pem
insecure: false
site: default
safe_mode: true
timeout: 30s
```

Then save an API key and verify read access:

```bash
unifi login
unifi auth status --json
unifi site list
unifi system health --json
```

For more than one controller, put the same non-secret fields in
`~/.config/unifi-cli/profiles/<name>.yaml`, then select a profile:

```bash
unifi config profile list
unifi config profile show home-lab
unifi config profile select home-lab
unifi doctor --json
```

`unifi login` reads the key from a hidden prompt, validates it with the
controller, and saves it in the native credential store:

- macOS: Keychain
- Windows: Credential Manager
- Linux: Secret Service, such as GNOME Keyring or KWallet

On headless Linux without Secret Service, `unifi login --file-fallback`
explicitly opts in to a protected local-state file. The fallback is never
automatic. If the native store also holds a key for that controller, the
fallback is used because it is newer, until a login saves to the native store
and removes the fallback. `UNIFI_API_KEY` is a process-only override for CI or scripts and is
not persisted. `unifi logout` removes only the saved local key for the selected
controller; it does not call a remote logout endpoint.

API keys never belong in YAML, command arguments, logs, reports, or issue
attachments.

## Controller configuration

The default path is `~/.config/unifi-cli/config.yaml`. Named profiles are
regular, non-symlink YAML files in `~/.config/unifi-cli/profiles/`. The selected
profile name is in `~/.config/unifi-cli/current-profile`. Profile names contain
1–64 ASCII letters, digits, `.`, `_`, or `-`, and start with a letter or digit.
Protect the config and profile directories with mode `0700` and profile files
with mode `0600`; the CLI protects an updated selection marker with mode
`0600`.

Configuration selection uses this order: `--config`, `UNIFI_CONFIG`,
`--profile`, `UNIFI_PROFILE`, the selected-profile marker, then the default
config file. A config selector and a profile selector cannot be used together.
`config profile select` validates the complete profile before it atomically
updates the marker. `config profile list` reports malformed profiles without
hiding valid profiles. `config path` and `config show` report the effective
selection; all profile and config output remains non-secret.

| YAML | Environment | Contract |
|---|---|---|
| `host` | `UNIFI_HOST` | Required bare hostname, IPv4, or IPv6 address; no scheme, path, query, userinfo, brackets, whitespace, or embedded port |
| `port` | `UNIFI_PORT` | Integer `1..65535`; default `443` |
| `ca_cert` | `UNIFI_CA_CERT` | PEM file appended to system roots for verified private-CA TLS |
| `insecure` | `UNIFI_INSECURE` | Explicit boolean TLS-verification bypass; default `false` |
| `site` | `UNIFI_SITE` | Exact site UUID, exact `internalReference`, or exact display name |
| `safe_mode` | `UNIFI_SAFE_MODE` | Requires `--force` for high-impact and destructive applies; default `true` |
| `timeout` | `UNIFI_TIMEOUT` | Positive Go duration such as `30s` |

`--site` and `--timeout` override the loaded values for one invocation.
Boolean environment values are parsed strictly.

### TLS

TLS certificate verification is enabled by default. Prefer `ca_cert` or
`UNIFI_CA_CERT` for a controller signed by a private CA. `ca_cert` and
`insecure: true` conflict and fail configuration loading; the same applies to
`UNIFI_CA_CERT` with `UNIFI_INSECURE=true`.

`insecure: true` is a last-resort trusted-LAN compatibility option. Traffic is
encrypted but the controller is not authenticated, so an active network
attacker can impersonate it and capture the API key. The client also rejects
all HTTP redirects so credentials and mutation bodies cannot be forwarded to a
different origin.

### Site resolution

The configured site selector must exactly match a site UUID,
`internalReference`, or display name. Distinct matching UUIDs fail with
`ambiguous_id`; there is no fuzzy match. The resolved UUID is cached for the
remainder of that CLI invocation and is used in official API paths.

## Controller-free command discovery

Every `--help` invocation is local command metadata. It does not load
controller configuration, credentials, or send a controller request, so an
agent can inspect the CLI before a controller profile or API key exists:

```bash
# List the top-level command groups.
unifi --help

# Traverse a command group.
unifi firewall --help

# Inspect one operation and its flags.
unifi firewall create --help
```

Continue this pattern with `unifi <command> --help` and
`unifi <command> <subcommand> --help` until the required operation and flags
are identified. Help output describes the local CLI surface; it does not prove
online controller support, controller-version compatibility, permissions, or
current resource state.

The distinction between local inspection and online operations is:

| Invocation | Controller request | Purpose |
|---|---:|---|
| `unifi ... --help` | No | Traverse the compiled command tree |
| `unifi version` | No | Show local build information |
| `unifi doctor` | No | Check local configuration and credential-source readiness |
| `unifi auth status --json` | Yes | Check controller reachability and API-key validity |
| Resource reads and mutations | Yes | Inspect or change controller state |

The command table below describes the available surface; it is not a claim
that every listed operation is available on the connected controller.

## Shell completion

Completion generation uses only the CLI's compiled command metadata. It
requires no controller configuration or sign-in and sends no controller
request.

Generate and load Bash completion for the current shell:

```bash
source <(unifi completion bash)
```

To load it in future Bash sessions, write the script to your user completion
directory (with the `bash-completion` package configured for your shell):

```bash
mkdir -p ~/.local/share/bash-completion/completions
unifi completion bash > ~/.local/share/bash-completion/completions/unifi
```

Generate and load Zsh completion for the current shell:

```zsh
autoload -Uz compinit && compinit
source <(unifi completion zsh)
```

To load it in future Zsh sessions, save the script in a directory on `fpath`
before initializing completion. Add the last two lines to `.zshrc` if they are
not already present:

```zsh
mkdir -p ~/.zfunc
unifi completion zsh > ~/.zfunc/_unifi
fpath=(~/.zfunc $fpath)
autoload -Uz compinit && compinit
```

Regenerate the saved script after upgrading `unifi` so completions match the
installed command surface.

## Commands and support status

Stable controller inventory and health reads below use the official local
`/proxy/network/integration/v1` API. Fixed-IP inventory is explicitly isolated
as an experimental legacy compatibility path.
“Experimental” means a plan can be inspected normally, but applying it also
requires `--experimental`.

| Surface | Status | Commands |
|---|---|---|
| Local auth/config/version | Local | `login`, `logout`, `auth status`, `config path`, `config show`, `version` |
| Local profiles/readiness | Local | `config profile list`, `config profile show`, `config profile select`, `doctor` |
| Inventory and health reads | Stable official | `site`, `device`, `client`, `network`, `wlan`, `port`, `firewall`, `firewall zone`, `firewall traffic-list`, `dns`, `dns resolvers`, `switching lag`, `switching mc-lag`, `switching stack`, `radius profile`, and `system health` list/get operations as exposed by help |
| Local DNS policy writes | Stable official | `dns create`, `dns update`, `dns delete` for A, AAAA, CNAME, MX, TXT, SRV, and forwarded-domain policies |
| Network and WiFi writes | Experimental official | Network CRUD; WLAN CRUD, enable, and disable |
| Device lifecycle writes | Experimental official | `device restart`, `device adopt`, `device forget` |
| Firewall writes | Experimental official | Policy create/update/delete/reorder, relative policy move, custom-zone CRUD, and traffic-list CRUD |
| Legacy device/client/port/resolver operations | Experimental legacy | Device rename/locate/upgrade; client reconnect/block/unblock and fixed-IP list/get/set/clear; port update; resolver set |
| Unsupported | None | Classic firewall rulesets; switching LAG, MC-LAG, and stack writes; RADIUS profile writes |

The legacy-experimental rows are deliberately isolated compatibility paths;
they are not described as stable official API support. There are no stable
non-DNS mutations in this RC.

## Mutation safety

Every mutation validates input and emits a plan. It applies only when `--yes`
is present. `--dry-run` always wins over `--yes`. Experimental plans do not
need opt-in, but experimental applies require both `--experimental` and
`--yes`. With `safe_mode: true`, high-impact and destructive applies also
require `--force`. `--force` never implies `--yes` or `--experimental`.

Targeted operations—updates, deletes, actions, and reorder operations that
first observe existing target state—bind the plan to an immutable ID or state
identity and observed snapshot. They revalidate immediately before one apply
attempt and fail on drift.

Creates have no pre-existing target to revalidate. DNS, Network, WLAN, and
firewall creates validate their inputs locally, emit an untargeted plan, make
at most one non-retried write, require the controller to return an ID, and then
re-read controller state to verify the requested result. No mutation retries
an ambiguous write.

### Exact risk and support classification

| Risk | Support/API | Commands | Apply flags with default `safe_mode` |
|---|---|---|---|
| `routine` | Stable official | `dns create`, `dns update` | `--yes` |
| `routine` | Experimental official | `device adopt`; `network create`; `wlan create/update/enable/disable` | `--experimental --yes` |
| `routine` | Experimental legacy | `device rename/locate`; `client reconnect/block/unblock` | `--experimental --yes` |
| `high_impact` | Experimental official | `device restart`; `network update`; `firewall create/update/reorder/move`; `firewall zone create/update`; `firewall traffic-list create/update` | `--experimental --force --yes` |
| `high_impact` | Experimental legacy | `device upgrade`; `client fixed-ip set/clear`; `port update`; `dns resolvers set` | `--experimental --force --yes` |
| `destructive` | Stable official | `dns delete` | `--force --yes` |
| `destructive` | Experimental official | `device forget`; `network delete`; `wlan delete`; `firewall delete`; `firewall zone delete`; `firewall traffic-list delete` | `--experimental --force --yes` |

If `safe_mode` is explicitly disabled, `--force` is not required; all other
gates remain. Successful applies emit `audit: applied <resource> <action>` on
stderr unless `--quiet` is set.

```bash
# Plan only: no write
unifi network update LAN --name Users

# Experimental high-impact apply
unifi network update LAN --name Users --experimental --force --yes

# Explicit dry-run still wins
unifi network update LAN --name Users --experimental --force --yes --dry-run
```

## Resource contracts and limits

### DNS

Reads normalize official A, AAAA, CNAME, MX, TXT, SRV, and forwarded-domain
policies. Stable create accepts `--type a|aaaa|cname|mx|txt|srv|forward-domain`
and defaults to `a`. Type-specific flags are validated strictly; update infers
and preserves the existing type and rejects type changes. Create and update
re-read the captured ID and compare the complete expected policy. Delete
verifies the captured ID is absent and does not accept a different same-name
policy as proof of deletion.

For SRV policies, `--name` is the base domain, such as `example.test`.
`--service _sip` and `--protocol _tcp` supply the SRV owner prefixes
separately. Repeating `_sip._tcp` in `--name` is rejected before any request.

### Networks

Network writes use the official `--management gateway|switch|unmanaged`
discriminator. The removed legacy `--purpose` vocabulary (`corporate`,
`guest`, `wan`) is not accepted for official writes.

Creation needs an explicit VLAN ID in `1..4009`. `gateway`, `switch`, and
`unmanaged` have distinct official documents. Switch management requires
`--device`. Gateway DHCP uses explicit `--dhcp-mode none|server|relay` fields.
Server mode requires a complete range and lease value when the target mode
cannot preserve them; relay mode requires one or more relay addresses. The CLI
never invents a DHCP range. A management transition is accepted only when all
required target-mode fields are present. It keeps the current VLAN ID unless
`--vlan` is given. It also keeps the isolation, internet-access, and
cellular-backup settings that the target mode supports, and the plan shows all
three before and after. A setting that the current mode does not have gets the
same value as on creation. Updates preserve and send the complete writable
official document.

`network update <id|name> --mdns-forwarding=true|false` sets the official
`mdnsForwardingEnabled` field of one gateway-managed network. Switch-managed
and unmanaged networks are rejected. The plan shows the before and after
`mdns_forwarding_enabled` value. Apply sends one full-document PUT that changes
only that field, re-reads the network, and fails closed if any writable field
differs from the request. A request that would not change the field is
rejected. The CLI never sends this field through a legacy endpoint.

```bash
# Plan only
unifi network update IoT --mdns-forwarding=true

# Experimental high-impact apply
unifi network update IoT --mdns-forwarding=true --experimental --force --yes
```

`network get` and `network list` show `mdns_forwarding_enabled`. The field is
omitted from JSON, and empty in human output, when the controller uses the site
default.

### Client fixed-IP reservations

Fixed-IP reservations use the legacy local client configuration endpoint
because the official integration API does not expose this resource. Inventory
and mutations are experimental compatibility operations. Read commands do not
require the apply opt-in:

```bash
# List enabled reservations, including known offline clients
unifi client fixed-ip list

# Show enabled or disabled state for one known client
unifi client fixed-ip get Laptop

# Plan only
unifi client fixed-ip set Laptop 192.168.1.50

# Experimental high-impact apply
unifi client fixed-ip set Laptop 192.168.1.50 --experimental --force --yes

# Disable the reservation; this does not reconnect the client
unifi client fixed-ip clear Laptop --experimental --force --yes
```

`list` returns enabled reservations only. `get` also returns disabled known
client records and does not expose an inactive historical address. Set and
clear can target a known offline client when its legacy user record has an
immutable ID, a valid MAC address, and a stored network ID. An official client
UUID is translated to that legacy identity through its MAC address.

When the user record has no stored network ID, set requires an explicit
reservation network:

```bash
# Plan only
unifi client fixed-ip set Laptop 192.0.2.50 --network LAN

# Experimental high-impact apply
unifi client fixed-ip set Laptop 192.0.2.50 --network LAN --experimental --force --yes
```

`--network` accepts a legacy network ID, an official network UUID, or an exact
network name, and it must resolve to exactly one network. When the user record
already stores a network ID, `--network` is optional and must match it. When the
record has no network ID and the client is connected, the client's current
IPv4 address must be inside the selected subnet, and a reported current network
must be the selected network. The CLI does not infer the network without
`--network`. Clear does not accept `--network`.

Set requires DHCP to be enabled and a usable IPv4 address inside the stored
network's subnet. It rejects the network, broadcast, and gateway addresses,
another enabled reservation, and an address currently used by another
connected client. It does not require the address to be inside the dynamic
DHCP pool. The CLI cannot detect an offline device that uses an unrecorded
static address; that conflict remains a manual proof gap.

Set and clear verify the stored controller configuration after one write and
do not retry ambiguous writes. Set also re-reads the reservation network and
fails if its subnet or DHCP state differs from the plan. Success does not mean the client renewed its
DHCP lease or changed its active address. Use the separate experimental
`client reconnect` action when an explicit reconnect is appropriate.

### Local readiness diagnostics

`unifi doctor` reads local state only. It does not construct a controller
client or send an HTTP request. It reports version and commit fields, effective
config path and profile, host and site, TLS mode, credential source, and a
readiness boolean. Credential sources are reported only as
`environment_api_key`, `saved_api_key`, `missing`, or `keyring_unavailable`;
the key value is never emitted.

Doctor proves that local configuration is valid and that a credential source
is available. It does not prove controller reachability, API-key validity, or
permissions. Use the separate online check:

```bash
unifi auth status --json
```

When local configuration is valid but credentials or build metadata are not
ready, doctor returns a nonzero schema-v1 error and keeps the diagnostic fields
in `data` with `ready: false`. Failures that prevent configuration loading keep
`data` null.

### WiFi

Official create and update support OPEN, WPA2 Personal, WPA3 Personal, mixed
WPA2/WPA3 Personal, WPA2 Enterprise, mixed WPA2/WPA3 Enterprise, and WPA3
Enterprise STANDARD broadcasts. The typed flags cover PMF, SAE timers, fast
roaming, RADIUS profile and NAS ID, Change of Authorization, and WPA3 enterprise
security mode. Personal passphrases must be 8–63 characters and enter through
the hidden `--password` prompt or bounded `--password-stdin`, never as an
argument value or plan field. Updates preserve the complete official security
document when a field is not changed.

`wlan update` can restrict a broadcast to selected access points with repeatable
`--broadcasting-ap <ap-uuid>` flags, or restore the default controller-wide
selection with `--all-aps`, which sends an explicit null broadcasting filter
as defined by the pinned official schema. Plans include the current device or
device-tag scope and reject changes to it before applying. AP UUID selections
use lowercase IDs and reject case-equivalent duplicates; AP/device-tag identity
comparisons ignore hexadecimal letter casing. These full-document updates preserve
unrelated WLAN settings, including security and meshing-related fields, and use
the normal dry-run, experimental, and confirmation gates.

### Firewall

Firewall reads and writes use modern official zones and policies; classic
rulesets are not supported. Resolve zones with `firewall zone list/get`, then
use `--source-zone` and `--destination-zone` for policies.

Policy create also supports one bounded exact TCP/IPv4 filter bundle:

```bash
unifi firewall create \
  --name "Allow one TCP service" \
  --action allow \
  --allow-return-traffic \
  --source-zone "$SOURCE_ZONE" \
  --destination-zone "$DESTINATION_ZONE" \
  --ip-version ipv4 \
  --protocol tcp \
  --source-ip 192.0.2.10 \
  --destination-ip 198.51.100.20 \
  --destination-port 1514
```

To allow one IPv4 source subnet instead of one source address, replace
`--source-ip` with `--source-subnet`:

```bash
unifi firewall create \
  --name "Allow one subnet to one TCP service" \
  --action allow \
  --allow-return-traffic \
  --source-zone "$SOURCE_ZONE" \
  --destination-zone "$DESTINATION_ZONE" \
  --ip-version ipv4 \
  --protocol tcp \
  --source-subnet 192.0.2.0/24 \
  --destination-ip 198.51.100.20 \
  --destination-port 1514
```

The exact filter flags are create-only. One source flag (`--source-ip` or
`--source-subnet`), `--destination-ip`, and `--destination-port` must be
present together; the two source flags are mutually exclusive. Addresses must
be canonical literal IPv4 addresses. `--source-subnet` must be one canonical
IPv4 CIDR with a prefix from `/8` through `/32` and no host bits set, such as
`192.0.2.0/24`; it is sent as one official `SUBNET` match item. Destination
subnets, ranges, hostnames, matching lists, `any`, multiple values, IPv6,
whitespace, and non-canonical forms are rejected. The port must be from 1
through 65535. Exact-filter create requires `allow`, return traffic, IPv4, and
TCP. It does not add update support for traffic filters.

The first invocation emits a plan. Apply the reviewed command with
`--experimental --force --yes` when default safe mode is active. `--dry-run`
always prevents the write. Apply makes one non-retried POST, requires the
returned immutable policy ID, reads that exact ID, and verifies the complete
security scope. A missing, changed, broadened, opposite, extra, or malformed
filter fails closed. The controller ID in a verified result can be used for an
exact manual rollback with `unifi firewall delete <policy-id>` and the normal
destructive apply gates. Create does not delete automatically.

If the official integration API rejects a request with HTTP 400, the CLI emits
`validation_failed`. It can include only the bounded, sanitized `code` and
`message` fields from the documented official error envelope. Request IDs,
request paths, status metadata, unknown fields, and raw response bodies are not
rendered. IP and MAC addresses, UUIDs, URLs, credentials, quoted values, and
long token-like values in a message are replaced with `[redacted]`. One
exception applies to the official `api.request.unknown-type-id` code: a quoted
single-case schema token of at most 23 characters, such as `'tcp'` or
`"NAMED_PROTOCOL"`, stays visible. This value is the discriminator that the
CLI sent. The controller does not return the allowed values; compare the
rejected value with the official OpenAPI mapping for the reported path.

Action, IP-version, and protocol values are lowercase in CLI output and are
accepted in any letter case. An explicitly empty value is rejected. Writes
send the official uppercase discriminators: `NAMED_PROTOCOL` with `TCP`,
`UDP`, `ICMP`, or `ICMPV6`, and `PRESET` with `TCP_UDP`. For example,
`--ip-version ipv4 --protocol tcp` sends this `ipProtocolScope`:

```json
{"ipVersion":"IPV4","protocolFilter":{"type":"NAMED_PROTOCOL","protocol":{"name":"TCP"},"matchOpposite":false}}
```

`firewall reorder` requires one source/destination zone pair plus the **complete**
user-defined order split between `--before-system-ids` and
`--after-system-ids`. It rejects duplicates, omissions, no-ops, and system
policy injection, sends one atomic official ordering request, and verifies the
complete final order. It never falls back to per-rule updates.

`firewall move <policy> --before|--after <policy>` reads and binds the complete
order, requires both policies to be user-defined in the same zone pair, sends
one complete replacement, and verifies the final order. Custom-zone and traffic
matching-list CRUD preserve complete official documents and remain
experimental. Traffic lists support ports, IPv4 addresses, and IPv6 addresses.
Classic firewall rulesets and switching/RADIUS writes are unsupported.

### Action acceptance

`device restart/adopt/forget/locate/upgrade` and `client reconnect` return
`data: {"accepted": true}`. This does not claim that an asynchronous action
such as restart, locate, upgrade, or reconnect has completed. Adoption first
validates the returned ID and MAC; forget reports acceptance only after the
device is absent. Observable rename, block/unblock, port, resolver, and CRUD
mutations return verified observed state instead.

### Bounded detail reads

Unfiltered `port list`, `network list`, and `dns resolvers list` use official
overview results and at most four concurrent official detail requests. Results
remain deterministic. If any required detail request fails, the whole command fails
rather than returning partial data. `port list --device <id|mac|exact-name>`
and `port get` resolve one device and make one detail request.

## JSON and version contract

`--json` emits schema version `"1"`:

```json
{
  "schema_version": "1",
  "ok": true,
  "resource": "device",
  "action": "restart",
  "data": {"accepted": true},
  "meta": {
    "site": "default",
    "dry_run": false,
    "experimental": true
  }
}
```

Top-level `schema_version`, `ok`, `resource`, `action`, `data`, and `meta` are
always present. `data` is null on failures except for `doctor` failures after
configuration loads; those include diagnostic data with `ready: false`.
`error` is present only for failures and `plan` only for plan output. List
responses may include optional `meta.count`, but current typed resource-list
commands omit it. `meta.experimental` is present and true for every successful
experimental read and for every experimental mutation plan, gate error, and
successful apply; stable commands omit it. The v1
surface has no `--raw` flag and never embeds upstream controller payloads.
Official HTTP 400 responses use the same schema-v1 error object with code
`validation_failed`; eligible controller validation details are bounded and
sanitized as described in the firewall contract above.
A command line that cannot run, such as an unknown command, subcommand, or
flag, a wrong argument count, or a missing required flag, fails with code
`validation_failed` and exit status 2. The message never repeats a stray argument. When no single
command applies, `resource` is `unifi` or the command group, and `action` is
`usage`.
Normalized networks can include optional boolean `mdns_forwarding_enabled`;
it is absent when the controller uses the site default.
Normalized firewall policies can include optional `source_filter` and
`destination_filter` objects. These objects expose the official filter type,
opposite-match state, all typed IP and port items, and matching-list IDs. This
keeps observed subnets, ranges, extra items, and list references inspectable;
it does not make them writable. Zone-only policies omit both fields.
The executable JSON Schema 2020-12 contract is checked in at
[`schemas/schema-v1.json`](schemas/schema-v1.json). Stable golden output,
failures, plans, and experimental common envelopes validate against it in the
test suite.

Version interfaces are:

```bash
unifi --version
unifi version
unifi version --json
```

`version --json` uses the same envelope and returns exactly `version`,
`commit`, `build_date`, and `go_version` in `data`.

## Development and verification

```bash
UNIFI_RACE=1 ./scripts/smoke.sh
./scripts/check-coverage.sh
UNIFI_RELEASE_HOST=1 ./scripts/check-performance.sh
go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...
```

The default smoke run builds, checks formatting, vets, and runs all unit tests;
it does not contact a controller. The authenticated live suite is opt-in with
`UNIFI_IT=1` and is read-only. Non-DNS live mutations require a dedicated
sacrificial controller and are never run against a production-like network.
See [CONTRIBUTING.md](CONTRIBUTING.md) and the
[release checklist](docs/maintainers/release-checklist.md).

The coverage gate enforces 75% across `./internal/...` plus package floors.
The performance script records three samples everywhere and enforces the
10,000-item, 1,000-detail, and warm-help budgets only when
`UNIFI_RELEASE_HOST=1` on darwin/arm64. Native credential-store qualification
uses a unique synthetic entry and deletes it. CI runs it on macOS Keychain,
Windows Credential Manager, and Linux Secret Service.

## Security and release information

Report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).
See [CHANGELOG.md](CHANGELOG.md), [Compatibility](docs/compatibility.md), and
the [`v1.2.0` release notes](docs/releases/v1.2.0.md).

## License

This project is available under the [MIT License](LICENSE).
