# go_days

Go practice exercises, following the structured exercises from [cody.tech](https://cody.tech).

Each folder is one topic. Files within a folder are standalone programs (`package main`) that read their input from stdin, so run them one at a time:

```bash
go run errors/division_error.go
```

## Projects

| Folder | Topic | Files |
| --- | --- | --- |
| [errors/](errors/) | Custom error types, wrapping with `%w`, `errors.As`/`errors.Is`, sentinel errors, panic recovery | `division_error.go`, `error_chain.go`, `error_struct.go`, `recover_error.go`, `sentinel_error.go`, `username.go` |
| [maps/](maps/) | Maps, sets (`map[string]struct{}`), nil maps, structs in maps, task lists | `bookset.go`, `documents.go`, `language.go`, `pop_rock_sets.go`, `product.go`, `scores.go`, `skills.go`, `students.go`, `team_count.go`, `todo.go`, `todo2.go`, `username.go` |
| [mathutils_demo/](mathutils_demo/) | A multi-file Go module with its own `mathutils` package (add, subtract, multiply, divide) | `main.go`, `mathutils/mathutils.go` |
| [packages/](packages/) | Packages: exported vs unexported names, import aliases, `init` order, helper packages | `p1.go`, `p2.go`, `p4.go`, `p5.go`, `p6.go` |
| [product_project/](product_project/) | Inventory system built up step by step: structs, stock checks, adding items, stock updates, reports | `v1.go` – `v6.go` |
| [time/](time/) | The `time` package: formatting, parsing, durations, sorting events, deadlines, countdowns | `t1.go` – `t7.go` |

## Notes

- `mathutils_demo/` is the only folder with a `go.mod`; run it with `cd mathutils_demo && go run .`.
- Several files in the same folder declare `main`, so build them individually (`go run <file>`), not with `go build ./...`.
- `pre-log.json` / `post-log.json` files are logs from the exercise tooling.
