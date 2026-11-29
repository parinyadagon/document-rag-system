# Commit message format

Use Conventional Commits.

```text
<type>(<scope>): <summary>

<body>
```

- `type` identifies the kind of change. Use `feat` for new features, `fix` for bug fixes, `refactor` for code restructuring that preserves behavior, `docs` for documentation changes, and `test` for test changes.
- `scope` is optional. Use it when naming the affected area, such as `cli` or `config`, makes the change clearer. Without a scope, write `<type>: <summary>`.
- `summary` describes the change briefly in English. Start with a verb such as `add`, `load`, or `fix`.
- `body` is optional. Include it to explain why the change was made or to record details. Leave a blank line after the summary.

## Examples

```text
feat: load config before running ask and ingest

Read configuration from the path set by --env-file, which defaults
to .env. Pass the shared config to the ask and ingest subcommands.
```

```text
fix(cli): reject empty questions
```
