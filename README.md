# ptree-render

A small Go utility for inspecting the Linux process hierarchy. It reads `/proc`, reconstructs parent/child relationships, and prints an indented tree. Name filtering keeps matching nodes and the ancestor path needed to understand them.

## Motivation

Process listings are flat. A depth-limited tree is often enough to explain which supervisor owns a worker, or why a container process appears twice.

## Behaviour

- `--root` selects the starting PID (default `1`).
- `--depth` caps descendant levels relative to the root; `0` prints only the root.
- `--name` is a case-insensitive substring filter. Ancestors of a match are retained for context.
- Child order is by ascending PID, so repeated runs produce stable output.
- Entries whose `stat` record cannot be parsed are skipped rather than aborting the walk.
- A missing root PID is an error; an empty match set prints nothing and exits `0`.
- The name filter is applied after depth limiting, so deeper matches are not pulled upward.

## Usage

```sh
go install github.com/anokokorin/ptree-render@latest
ptree --name node --depth 3
```

Example output:

```text
1 systemd
  412 containerd
    908 node
      921 node
```

## Caveats

- Linux only: the reader depends on `/proc/<pid>/stat`.
- Process names come from the kernel `comm` field and are truncated to 15 characters.
- The tree reflects a single scan; processes can exit between directory listing and file reads.
- Permission errors for individual PIDs are ignored, matching the best-effort intent.

## Tests

```sh
go test ./...
```
