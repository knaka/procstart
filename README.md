# procstart

Prints a value that identifies when the process with the given PID started, so that a reused PID gives another value.

A PID alone does not identify a process for long: once the process exits, the OS can give its PID to another one. The pair of the PID and the value from `procstart` tells them apart, for example to name a temporary directory or a lock that belongs to one process.

It needs no shell, no ps(1) on Windows, no PowerShell and no wmic, and it does not depend on the locale.

## Why

`procstart` was written to get an ID that is unique to one invocation of [mise](https://mise.jdx.dev/), the task runner. The tasks that one `mise run` starts, including the ones it runs as dependencies, can share a temporary directory to pass data to one another, if they all know a name for it that no other invocation uses.

The PID of the mise process, `{{ mise_pid }}` in its configuration, is the same for all the tasks of one invocation, and differs between invocations running at the same time. But a later invocation can get the same PID, and then take a directory left behind by an earlier one for its own. Adding the start time of the process tells them apart.

On Unix, `ps -o lstart= -p <pid>` gives the start time. On Windows, there was no good way: `wmic` is removed from recent Windows 11, PowerShell is slow to start for something run each time mise loads its configuration, and ps(1) of MSYS2 has no `-o`. Hence a small native program for every OS.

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

## Using it with mise

To give each invocation of mise an ID, `$INVOCATION_ID`, made of the PID of the mise process and its start time:

1. Install `procstart` as a tool of the project, from the binaries on the [releases](https://github.com/knaka/procstart/releases) page:

   ```toml
   [tools."http:procstart"]
   version = "0.9.1"
   url = 'https://github.com/knaka/procstart/releases/download/v{{ version }}/procstart-{{ os(macos="Darwin",linux="Linux",windows="Windows") }}-{{ arch(x64="x86_64",arm64="arm64") }}{{ os(macos=".tar.gz",linux=".tar.gz",windows=".zip") }}'
   ```

2. Set the PID of the mise process in `[env]`:

   ```toml
   [env]
   MISE_PID = "{{ mise_pid }}"
   ```

3. Save a script, such as `.mise/invocation-id.bash`, that adds the start time to it, or uses the PID alone if `procstart` is not available:

   ```bash
   if test -n "${MISE_PID-}"
   then
     if command -v procstart >/dev/null 2>&1 && start_time_c610080="$(procstart "$MISE_PID")"
     then
       export INVOCATION_ID="$MISE_PID-$start_time_c610080"
     else
       export INVOCATION_ID="$MISE_PID"
     fi
   fi
   ```

4. Source the script in `[env]` with `tools = true`, after `MISE_PID`:

   ```toml
   [env]
   MISE_PID = "{{ mise_pid }}"
   _.source = [
     { path = "{{ config_root }}/.mise/invocation-id.bash", tools = true },
   ]
   ```

Then every task of one invocation gets the same `$INVOCATION_ID`, such as `75424-1796609724314609`, and can use, for example, `"${TMPDIR:-/tmp}/invocation-$INVOCATION_ID"` as the directory it shares with the other tasks.

Why a script, and not `exec()` in `[env]`:

- `INVOCATION_ID = '{{ mise_pid }}-{{ exec(command="procstart " ~ mise_pid) }}'` runs `procstart` each time mise loads its configuration, which `mise install` also does before `procstart` is installed. The command is not found, and mise fails, so it cannot even install `procstart`.
- A script sourced with `tools = true` runs with the tools of mise on `$PATH`, and can do without `procstart` when it is not there.

`procstart` can be missing even in a project that lists it as a tool: some commands, such as `mise tasks`, load the configuration without installing the tools. The script then sets `$INVOCATION_ID` to the PID alone in place of leaving it unset, so that it is always set for the scripts sourced after it, which can rely on it. As a PID is reused, such an ID may name the directory of an earlier invocation, but only until `procstart` is installed.

mise sources the script with Bash, whatever its shebang, so on Windows, it needs a POSIX Bash, such as that of Git for Windows or MSYS2. mise looks for Bash as it does for Bash tasks, also in the usual install locations not on `$PATH`, and `$MISE_BASH_PATH` names one to use. It never uses the WSL launcher, `C:\Windows\System32\bash.exe`. mise runs the script each time it computes the environment, so keep it fast and safe to run again; `procstart` starts quickly for this. See [`env._.source`](https://mise.jdx.dev/environments/#env-source) of the mise documentation.

## License

[Apache License 2.0](LICENSE)
