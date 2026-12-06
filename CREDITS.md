# Credits

This repository continues another project under its original licence.

| Path | Source project | Source commit | License |
|---|---|---|---|
| everything | [unnamed-things/go-multiversion](https://github.com/unnamed-things/go-multiversion), itself a fork of [shawtymarco/go-multiversion](https://github.com/shawtymarco/go-multiversion) | `271b911072b649f3d07ed1be46b4f2c2d823acdb` | MIT, kept in [`LICENSE`](LICENSE) |

The port moves the adapters from gophertunnel to the Helix protocol
([helix-bedrock/protocol](https://github.com/helix-bedrock/protocol), used through the
[unnamed-things/helix-protocol](https://github.com/unnamed-things/helix-protocol) fork),
which has its own licence. The separate modules under `tools/oracle_*` and
`tools/extract_native2225` still build against historical gophertunnel commits on purpose:
they are the wire oracles the adapters are checked against.
