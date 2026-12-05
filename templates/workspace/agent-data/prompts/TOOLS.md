# Tools

User-editable.

List the tools this workspace's work uses, one entry per tool:

```text
name       the command
purpose    the capability it adds
invocation how to call it, with the arguments that matter
contract   exit codes and the output format to expect
location   tools/<path> when the tool lives in this workspace
```

Tools in `../tools/` are executable and versioned with the workspace. Add a
tool when a task repeats a command sequence; keep the command as the source of
truth.
