# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.2.0] - 2026-12-29

Promotes the unchanged `v1.2.0-rc.1` source. See
[`v1.2.0` release notes](docs/releases/v1.2.0.md).

## [1.2.0-rc.1] - 2026-12-29

See [`v1.2.0-rc.1` release notes](docs/releases/v1.2.0-rc.1.md).

### Changed

- Usage errors, such as an unknown command or flag, a wrong argument count, or
  a missing required flag, now print one line on stderr or, with `--json`, a
  schema-v1 failure envelope. They use `validation_failed` and exit with status
  2. Earlier they printed nothing and exited with status 1. An unknown
  subcommand, such as `unifi device bogus`, is now a usage error too. Earlier
  it printed the group's help and exited with status 0.
- Network update and delete plans now include `isolation_enabled`,
  `internet_access_enabled`, and `cellular_backup_enabled` in `before` and
  `after`.
- After `unifi login --file-fallback`, the saved fallback key is used until a
  later login saves to the native credential store. If the fallback file cannot
  be read, the CLI reports an error and does not use the native key.
- `firewall create` and `firewall update` reject an explicitly empty
  `--action`, `--ip-version`, or `--protocol`.

### Fixed

- `network update --management` keeps the isolation, internet-access, and
  cellular-backup settings that the target mode supports. It also applies
  `--vlan`, which it ignored earlier.
- `firewall create` and `firewall update` treat `--action`, `--ip-version`, and
  `--protocol` values the same in any letter case.
- `port get` rejects an empty device argument. Earlier it returned a port of
  another device.
- `port update --clear-name` and `--clear-profile` no longer report a conflict
  when the controller shows its default name or profile after the custom value
  is cleared.
- Experimental commands that use legacy endpoints report a controller rejection
  as `validation_failed` with the sanitized controller code. Earlier an HTTP 400
  lost the reason, and a rejection sent with HTTP 200 could be reported as
  accepted.

### Security

- Redaction of official HTTP 400 messages covers more spellings of credentials,
  IPv6 addresses, and quoted values.
- Release verification requires each release file to be the regular file at
  `dist/<name>`.

## [1.1.0] - 2026-10-30

Promotes the unchanged `v1.1.0-rc.1` source. See
[`v1.1.0` release notes](docs/releases/v1.1.0.md).

## [1.1.0-rc.1] - 2026-10-30

See [`v1.1.0-rc.1` release notes](docs/releases/v1.1.0-rc.1.md).

### Added

- Experimental `client fixed-ip set --network <id|exact-name>` selects the
  reservation network when the legacy user record has no stored network ID.
  The selection must resolve to one network, must match a stored network ID,
  and must contain a connected client's current IPv4 address. Apply re-reads
  the reservation and the network.
- Experimental `firewall create --source-subnet <cidr>` sends one canonical
  IPv4 subnet (`/8` through `/32`) as the official `SUBNET` source match. It
  is mutually exclusive with `--source-ip` and keeps the exact-filter bundle
  rules, high-impact gates, one non-retried POST, and exact read-back.
- Experimental `network update --mdns-forwarding=true|false` sets the official
  `mdnsForwardingEnabled` field on gateway-managed networks and verifies that
  no other writable field changed.

- Experimental WLAN access-point selection with repeatable `--broadcasting-ap`
  UUIDs and an `--all-aps` reset. Updates retain routine risk classification,
  planning, `--experimental`, `--yes`, target-drift checks, and verification.

- Experimental modern firewall-policy create flags for one exact source IPv4
  address, one exact destination IPv4 address, and one exact TCP destination
  port. The all-or-none filter bundle uses the official integration API and
  preserves the existing high-impact apply gates.
- Experimental `client fixed-ip list` and `client fixed-ip get` inventory for
  enabled reservations and individual known-client state.
- Named non-secret controller profiles with deterministic list/show/select
  commands, explicit selection precedence, and atomic marker updates.
- Local-only `unifi doctor` readiness diagnostics for effective config, TLS
  mode, and credential-source presence.

### Changed

- `network list` now reads each official network detail with at most four
  concurrent requests, so list rows include subnet, DHCP, domain, and mDNS
  state. The human table adds an `MDNS` column, `network get` adds
  `mdns_forwarding_enabled`, and schema-v1 network data adds the optional
  `mdns_forwarding_enabled` boolean.

- The minimum Go toolchain is 1.27.3. It includes the October 2026
  standard-library security fixes, including GO-2026-6809 in `crypto/x509`. CI
  and release builds use the version declared in `go.mod`. The isolated repair
  validator uses the same patched toolchain in its immutable container image.
  Go 1.27 requires macOS 13 Ventura or later, so macOS release binaries no
  longer run on macOS 12 Monterey.

- Firewall create now verifies the returned immutable policy ID by reading
  that exact policy and comparing the complete security scope. Schema-v1
  firewall data exposes optional typed source and destination filter objects.
  No live firewall mutation was performed; sacrificial-controller
  qualification remains absent.
- Experimental fixed-IP set/clear can target a known offline client when its
  stored user record provides the immutable ID, valid MAC, and network ID.
  Writes keep the existing plan, drift, validation, one-attempt, verification,
  and no-reconnect contracts.
- Schema-v1 now defines profile, effective-config, and doctor diagnostic data,
  including partial doctor data on local readiness failures.

### Fixed

- Unit tests no longer inherit operator controller settings such as
  `UNIFI_HOST`, `UNIFI_INSECURE`, or `UNIFI_IT`. Earlier, the documented
  `UNIFI_IT=1 ./scripts/smoke.sh` live run failed in its unit-test stage
  before it reached the controller. Test-only switches such as `UNIFI_RACE`
  and `UNIFI_NATIVE_KEYRING_IT` are unchanged.
- Firewall create and protocol update now send the official uppercase
  named-protocol discriminator (`TCP`, `UDP`, `ICMP`, or `ICMPV6`). Earlier
  builds sent lowercase names, which are not keys in the official 10.4.57 or
  10.6.109 mapping. A live 10.6.109 exact-filter create rejected that request
  with `api.request.unknown-type-id` before creation. CLI input and output
  stay lowercase. Synthetic fixtures now use the official wire casing.
- For the official `api.request.unknown-type-id` error only, a quoted
  single-case schema token in the message stays visible, so the rejected
  discriminator can be diagnosed. All other redaction is unchanged.
- Official integration HTTP 400 responses now return `validation_failed` and
  can include only bounded, sanitized controller `code` and `message` fields.
  Raw bodies, request metadata, controller IDs, addresses, and credentials
  remain excluded. This change did not alter the exact-filter firewall request.
  The later named-protocol casing fix above corrects that request.

## [1.0.0] - 2026-08-18

Promotes the unchanged `v1.0.0-rc.4` source. See
[`v1.0.0` release notes](docs/releases/v1.0.0.md).

## [1.0.0-rc.4] - 2026-08-17

### Fixed

- The checked-in stable release notes now identify RC.4 as the exact qualified
  source candidate. RC.3 still named the superseded RC.2 candidate.

RC.4 changes documentation only. It changes no executable, controller API,
command surface, schema, compatibility, or mutation behavior from RC.3.

See [`v1.0.0-rc.4` release notes](docs/releases/v1.0.0-rc.4.md).

## [1.0.0-rc.3] - 2026-08-17

### Fixed

- Tagged source installs now use the recovered main-module version for both
  `unifi --version` and `unifi version --json`. RC.2 reported `dev` only from
  the short root flag even though its JSON build information was correct.

Apart from this build-information output fix, RC.3 changes no controller API,
command surface, schema, compatibility, or mutation behavior from RC.2.

See [`v1.0.0-rc.3` release notes](docs/releases/v1.0.0-rc.3.md).

## [1.0.0-rc.2] - 2026-08-17

### Added

- Stable official reads for switching LAGs, MC-LAG domains, switch stacks,
  RADIUS profiles, and traffic matching lists.
- Stable official CRUD for all seven DNS policy types.
- Typed Gateway, Switch, and Unmanaged network management, explicit DHCP
  server/relay configuration, and complete WPA3 and enterprise WiFi security.
- Experimental custom firewall-zone and traffic-list CRUD plus relative policy
  moves with complete-order drift protection.
- Experimental high-impact `client fixed-ip set` and `client fixed-ip clear`
  commands for currently connected clients. The legacy local write path uses
  plan/apply gates, subnet and conflict validation, immutable target checks,
  one non-retried write, and controller-state verification. It does not renew
  the DHCP lease or reconnect the client.
- Checked-in JSON Schema 2020-12, full internal coverage floors, fuzz targets,
  release-host performance budgets, documentation contracts, and native
  keyring qualification on all supported operating systems.

### Security

- Configuration rejects unknown YAML fields and trailing documents.
- A stale saved-key 401 can no longer delete persisted or rotated credentials.
- Release publication derives stable/prerelease metadata from the tag, requires
  protected-main ancestry, and limits write authority to the protected release
  job.

### Changed

- The compatibility floor and fixture target are UniFi Network 10.4.57.
- Go is pinned to 1.26.6, pflag to 1.0.10, Syft to 1.51.0, and the schema test
  validator to jsonschema/v6 6.0.3.
- Non-DNS writes remain experimental because no disposable sacrificial
  controller has qualified them.

### Fixed

- SRV policy names now use the official base-domain form and reject duplicated
  `_service._protocol` prefixes before contacting the controller.
- The final candidate passed the guarded read-only suite and all seven disabled
  DNS policy lifecycles on UniFi Network 10.5.67 with exact cleanup.

See [`v1.0.0-rc.2` release notes](docs/releases/v1.0.0-rc.2.md).

## [1.0.0-rc.1] - 2026-08-07

### Added

- Official local UniFi Network 10.3.58 integration client with strict
  pagination, exact site UUID/`internalReference`/display-name resolution, and
  per-invocation site caching.
- Schema-v1 JSON envelopes and linker-populated `unifi version`,
  `version --json`, and root `--version` interfaces.
- Custom controller CA support through `ca_cert` and `UNIFI_CA_CERT`.
- Modern firewall zones, policies, and atomic complete-order replacement.
- Explicit mutation risk classes and experimental opt-in.

### Changed

- Stable site, device, client, network, WiFi, port, firewall, DNS, resolver,
  and derived-health reads use the official local integration API.
- Network and WiFi CRUD plus supported device lifecycle actions use official
  endpoints. Creates capture returned IDs and verify controller-observed state;
  operations on pre-existing targets bind and revalidate immutable identities
  and snapshots before apply.
- Network writes use `--management gateway|switch|unmanaged`; the legacy
  `--purpose` write vocabulary is removed.
- All non-DNS writes are experimental for this RC. Unsupported official create
  variants fail closed instead of inventing controller-required fields.
- API-key persistence is native-keyring first, with an explicit protected-file
  fallback for headless systems.

### Security

- TLS verification is the default; custom CA and insecure mode conflict.
- Controller origins are structurally constructed from validated bare
  host/port values, and automatic redirects are rejected.
- Every write is plan-first, requires `--yes`, and respects dry-run precedence.
  Operations on pre-existing targets revalidate immutable identities and
  snapshots before one apply attempt. Creates validate input, write once
  without retry, capture returned IDs, and verify controller-observed state.
- High-impact and destructive writes require `--force` while `safe_mode` is
  enabled. API keys and WLAN passphrases remain out of argv and output.

### Stable release contract

- Compatibility floor: UniFi Network 10.3.58.
- Stable writes: official local DNS A-record create/update/delete only.
- Experimental official writes: Network/WiFi CRUD, supported device lifecycle,
  and modern firewall policy mutations.
- Experimental legacy compatibility writes: device rename/locate/upgrade,
  client actions, switch-port update, and resolver set.
- `data` is always present in schema-v1 JSON; `error` and `plan` are emitted
  only when applicable. Upstream raw payload output is not part of v1.

Fresh live compatibility and release-artifact verification remain delivery
gates; see [the compatibility document](docs/compatibility.md) and
[`v1.0.0-rc.1` release notes](docs/releases/v1.0.0-rc.1.md).
