# Quiz Night · Student starter

Quiz Night is a classroom trivia game. You’ll build up its rules in one Go file. Start by printing a question, then grade answers and keep each team’s score.

## Set up

1. Install [Go](https://go.dev/doc/install) 1.23 or newer and [VS Code](https://code.visualstudio.com/).
2. Open this folder in VS Code. Choose **Terminal → New Terminal**.
3. Type `go version`. Reopen VS Code if you just installed Go and the command is missing.
4. Run your first program.

```sh
go run examples/01-introduction/03-first-go-program.go
```

The program prints the planet question and its four choices. Save before each run. Run one file at a time by passing its exact path to `go run`. You can also [open the first program in Go Playground](https://go.dev/play/p/exkYLHE3aHC). The slide deck has a prefilled link for each lesson. Use your local terminal when the code asks you to type an answer.

## Practice

Use [Student practice](practice.md) for all 45 tasks and expected outputs. Each task links to a prefilled Playground starter and its local `.go` file. The numbered folders match the order of the topic index.

| Topic | Example folder |
| --- | --- |
| 1. Introduction to Go | [01-introduction](examples/01-introduction/) |
| 2. Basic syntax | [02-syntax](examples/02-syntax/) |
| 3. Control flow | [03-control](examples/03-control/) |
| 4. Functions | [04-functions](examples/04-functions/) |
| 5. Arrays and slices | [05-slices](examples/05-slices/) |
| 6. Maps | [06-maps](examples/06-maps/) |

## Build Quiz Night as a class

Edit [project/main.go](project/main.go) throughout the session.

```sh
go run project/main.go
```

Print one question. Then read and grade an answer, write a reusable grading function, add a second question, and keep a score for each team. At the final checkpoint, try **C**, **B**, **A**, **A** in that order. The sample scores are Night Owls 20 and Brain Trust 10. Keep your project file for Part Two.
