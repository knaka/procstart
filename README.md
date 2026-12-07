# procstart

Prints a value that identifies when the process with the given PID started, so that a reused PID gives another value.

A PID alone does not identify a process for long: once the process exits, the OS can give its PID to another one. The pair of the PID and the value from `procstart` tells them apart, for example to name a temporary directory or a lock that belongs to one process.

It needs no shell, no ps(1) on Windows, no PowerShell and no wmic, and it does not depend on the locale.

## Install

```console
$ go install github.com/knaka/procstart@latest
```

## Usage

```console
$ procstart <pid>
```

For example, for the current shell:

```console
$ procstart $$
1796605576906375
$ echo "$$-$(procstart $$)"
47062-1796605576906375
```

`procstart` prints the value and a line feed, and exits with 0. If there is no process with the PID, or the value cannot be got, it prints an error to stderr and exits with 1.

## The value

The value is an unsigned integer that stays the same while the process runs. Its unit depends on the OS, so compare values only on the same machine, and do not read them as a time across OSes.

| OS | Source | Unit |
|---|---|---|
| Windows | `GetProcessTimes` (creation time) | 100 ns since 1601-01-01 UTC (FILETIME) |
| Linux | the 22nd field (`starttime`) of `/proc/<pid>/stat` | clock ticks since boot |
| macOS | `p_starttime` of `kinfo_proc` from sysctl(3) `kern.proc.pid.<pid>` | microseconds since the Unix epoch |
| Others, such as FreeBSD | `ps -o lstart= -p <pid>` in the C locale | seconds since the Unix epoch |

On Windows, `procstart` opens the process with `PROCESS_QUERY_LIMITED_INFORMATION`, so it works for most processes of other users, too.

## License

[Apache License 2.0](LICENSE)
