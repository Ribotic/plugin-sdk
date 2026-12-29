# How ribotic starts a plugin

This is protocol 1.

`ribotic greet say World` starts the program of the plugin `greet` with the arguments
`say World`.

- **Check.** Each time, `ribotic` first checks the signature of the manifest and the
  SHA-256 of the program.
- **Arguments.** The plugin gets everything after its name, unchanged. That includes
  `--help` and `--version`: the plugin answers those itself.
- **Input and output.** The plugin has the terminal: standard input, output and error are
  those of `ribotic`.
- **Environment and directory.** The plugin has those of the user, and two more variables:

  | Variable | Value |
  | --- | --- |
  | `RIBOTIC_PROTOCOL` | `1` |
  | `RIBOTIC_VERSION` | the version of `ribotic`, such as `1.2.0` |

- **Exit code.** The exit code of the plugin is that of `ribotic`. 125 means that the
  plugin did not start, so do not use it yourself.
- **Signals.** On Linux and macOS the plugin takes the place of the process of `ribotic`.
  On Windows `ribotic` waits for it.

`ribotic help greet` shows the commands from the manifest and does not start the plugin.

A plugin runs with the rights of the user. The signature says who made it, not what it
does.

## manifest.json

`ribotic-plugin pack` writes this file from `plugin.json` and the programs.

| Member | Meaning |
| --- | --- |
| `schema`, `protocol` | `1`. An older `ribotic` refuses a higher number and asks for an update |
| `name` | small letters, digits and single hyphens; it is also the command |
| `version` | such as `1.2.0` or `1.2.0-rc.1` |
| `summary` | one line for `ribotic help` |
| `min_host` | the oldest `ribotic` that can start this plugin; may be absent |
| `commands` | a `name` and `summary` for each command, for `ribotic help greet`; may be absent |
| `blocked` | older versions that must not run any more, such as `["1.1.0"]`; may be absent |
| `programs` | `os`, `arch`, `file`, `size` and `sha256` for each platform |

A member that is not in this table makes the manifest invalid.
