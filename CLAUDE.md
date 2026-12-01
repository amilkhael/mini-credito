# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Working agreement

This is a learning project: the owner writes the code. Guide, review and explain; do not implement exercises or fix their code unless explicitly asked. Conversation is in Spanish.

Work is tracked in GitHub issues. Issues labeled `estudio` mean learning a concept and drawing it.

## Stack

Go, for now. There is no `go.mod` and there are no tests yet, so commands target files directly:

```sh
gofmt -l .               # list unformatted files (the path is required, or it waits on stdin)
gofmt -w operations.go   # format
go vet operations.go     # static checks
go run operations.go     # run
```

## Layout

A single `package main` file, `operations.go`, in the repository root. There is no further architecture yet.
