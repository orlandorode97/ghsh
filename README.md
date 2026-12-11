# ghsh

A small Unix-like shell written in Go. Learning project.

## Run

```sh
go run .
```

Requires Go 1.25+.

## Features

- Runs external commands (`ls -la`, `cat file.txt`)
- Pipes (`cat file.txt | grep Hola`)
- Built-ins: `cd <dir>`, `exit`
- `Ctrl+C` / `SIGTERM` cancels the running command

```
$ghsh > ls | grep go
main.go
go.mod
```

## Limitations

- No quotes, redirects (`>`, `<`), `&&`, or env variables
- `cd` only works with a path relative to the current directory (no `cd`, `cd ..` edge cases, `~`, or absolute paths)
- Pipe output is buffered, shown only when the last command ends

## Project layout

- `main.go` – REPL loop, `cd`/`exit`, pipe execution
