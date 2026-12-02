# Quiz Night · Student practice

Open the starter linked under each task. Save your changes and run that file with `go run` from the `student` folder. Compare the result with the expected output.

## Basic syntax

### 1 · Variables & Declarations

High priority · [Exercise starter](exercises/02-syntax/01-variables-and-declarations.go) · [Open in Go Playground](https://go.dev/play/p/6f5jvpVGO-F)

Declare an `int` called `points`, initially 10. Assign 15 to it and print it.

```text
15
```

### 2 · Short Variable Declaration

High priority · [Exercise starter](exercises/02-syntax/02-short-variable-declaration.go) · [Open in Go Playground](https://go.dev/play/p/hJkuCKGWK6T)

Use `:=` to declare `round` as 1. Use `=` to change it to 2, then print it.

```text
2
```

### 3 · Basic Types

High priority · [Exercise starter](exercises/02-syntax/03-basic-types.go) · [Open in Go Playground](https://go.dev/play/p/_mtB_KisAp-)

Declare a team name, a points value, a time of 6.5 seconds, and a `bool` for a wrong answer. Print them in that order.

```text
Brain Trust 0 6.5 false
```

### 4 · Zero Values

High priority · [Exercise starter](exercises/02-syntax/04-zero-values.go) · [Open in Go Playground](https://go.dev/play/p/0RQ_q8v8Dfe)

Declare `wrong int` and `locked bool` without setting values. Print both in that order.

```text
0 false
```

### 5 · Constants

Medium priority · [Exercise starter](exercises/02-syntax/05-constants.go) · [Open in Go Playground](https://go.dev/play/p/HdmJDcSe45D)

Give a correct answer a fixed value of 10 and a bonus a fixed value of 5. Print their sum.

```text
15
```

### 6 · iota

Medium priority · [Exercise starter](exercises/02-syntax/06-iota.go) · [Open in Go Playground](https://go.dev/play/p/UKeLWzyJT0f)

Declare `warmup`, `world`, and `wildcard` in one group that starts at 1. Print all three numeric round IDs.

```text
1 2 3
```

### 7 · Type Conversions

Medium priority · [Exercise starter](exercises/02-syntax/07-type-conversions.go) · [Open in Go Playground](https://go.dev/play/p/3cQleEN_eqm)

A team gets 2 answers out of 5 correct. Convert before dividing, multiply the fraction by 100, and print the percentage as a number.

```text
40
```

### 8 · Operators

Medium priority · [Exercise starter](exercises/02-syntax/08-operators.go) · [Open in Go Playground](https://go.dev/play/p/6lw3w0Oj9EU)

There are 9 questions. Use `/` and `%` to print how many complete 4-question groups there are and how many questions remain.

```text
2 1
```

### 9 · Input & Output

Medium priority · [Exercise starter](exercises/02-syntax/09-input-and-output.go) · [Open in Go Playground](https://go.dev/play/p/KMC3QblxW3f)

Ask for a single-word team name with `fmt.Print`. Read it into a string with `fmt.Scan` and print a greeting. Try typing `Owls`.

```text
Team name: Welcome, Owls
```

### 10 · Comments & Naming

Low priority · [Exercise starter](exercises/02-syntax/10-comments-and-naming.go) · [Open in Go Playground](https://go.dev/play/p/mr7L1w5IsFN)

Declare a two-question count with a descriptive lower-camel-case name. Add a comment explaining what the count represents, then print it.

```text
2
```

## Control flow

### 1 · If-Else

High priority · [Exercise starter](exercises/03-control/01-if-else.go) · [Open in Go Playground](https://go.dev/play/p/1CiIDGRySMO)

Set `score` to 20. Print `Qualified` if the score reaches 20, and `Keep playing` otherwise.

```text
Qualified
```

### 2 · If with Init

Medium priority · [Exercise starter](exercises/03-control/02-if-with-init.go) · [Open in Go Playground](https://go.dev/play/p/-Fzd8FQ_uDm)

Declare `bonus := 5` in the initializer of an `if`. Print `Bonus: 5` when the bonus is positive.

```text
Bonus: 5
```

### 3 · For Loop

High priority · [Exercise starter](exercises/03-control/03-for-loop.go) · [Open in Go Playground](https://go.dev/play/p/mZ9zMNdSddf)

Write a `for` loop that prints a countdown from 3 to 1. Use `count--` after each pass.

```text
3
2
1
```

### 4 · Range

High priority · [Exercise starter](exercises/03-control/04-range.go) · [Open in Go Playground](https://go.dev/play/p/B-uA7zALikU)

Use `range 4` to print `Team 1` through `Team 4` on separate lines.

```text
Team 1
Team 2
Team 3
Team 4
```

### 5 · Switch Statement

High priority · [Exercise starter](exercises/03-control/05-switch-statement.go) · [Open in Go Playground](https://go.dev/play/p/QLG8uE21scO)

Use `switch` to print `Warm-up` for round 1, `Wild card` for round 3, and `Unknown round` otherwise. Try 3.

```text
Wild card
```

### 6 · Type Switch

High priority · [Exercise starter](exercises/03-control/06-type-switch.go) · [Open in Go Playground](https://go.dev/play/p/q19rd4ll3A7)

Set `var input any = true`. Use a type switch to print `Ready: true` for a boolean and `Unexpected type` for everything else.

```text
Ready: true
```

### 7 · Break & Continue

Medium priority · [Exercise starter](exercises/03-control/07-break-and-continue.go) · [Open in Go Playground](https://go.dev/play/p/1Dfze72tO7K)

Loop through 1–5. Skip 1 with `continue` and stop before printing 5 with `break`. Print the other numbers.

```text
2
3
4
```

### 8 · Labeled Statements

Low priority · [Exercise starter](exercises/03-control/08-labeled-statements.go) · [Open in Go Playground](https://go.dev/play/p/2u6z9b7D7Y8)

Label an outer round loop and nest a two-turn loop inside it. On the first turn, print the round and turn, then use a labeled break to end both loops.

```text
1 1
```

## Functions

### 1 · Function Basics

High priority · [Exercise starter](exercises/04-functions/01-function-basics.go) · [Open in Go Playground](https://go.dev/play/p/7LzcuQj3LVP)

Write `roundLabel(name string) string` so the result starts with `Round: `. Call it for `Wild card` and print the return value.

```text
Round: Wild card
```

### 2 · Multiple Return Values

High priority · [Exercise starter](exercises/04-functions/02-multiple-return-values.go) · [Open in Go Playground](https://go.dev/play/p/mChxQoWUgJk)

Write `award(correct bool) (int, string)`. Return `10, "Correct"` for true and `0, "Miss"` for false. Print both results for false.

```text
0 Miss
```

### 3 · Named Return Values

Medium priority · [Exercise starter](exercises/04-functions/03-named-return-values.go) · [Open in Go Playground](https://go.dev/play/p/Ft8pBKd5tdY)

Write `limits() (minimum int, maximum int)`. Set `maximum` to 4, leave `minimum` at its zero value, and return both explicitly.

```text
0 4
```

### 4 · Variadic Functions

High priority · [Exercise starter](exercises/04-functions/04-variadic-functions.go) · [Open in Go Playground](https://go.dev/play/p/d_7Xyns8cCM)

Write `total(scores ...int) int` and return the sum. Print the result of calling it with 0, 10, and 10.

```text
20
```

### 5 · First-Class Functions

Medium priority · [Exercise starter](exercises/04-functions/05-first-class-functions.go) · [Open in Go Playground](https://go.dev/play/p/hRSjT_StRhT)

Write `bonus(score int) int` to add 5. Assign the function to `apply` and call `apply(10)`.

```text
15
```

### 6 · Anonymous Functions

Medium priority · [Exercise starter](exercises/04-functions/06-anonymous-functions.go) · [Open in Go Playground](https://go.dev/play/p/EJebJy3w3Vf)

Assign a function literal to `label`. It should take a team name and return it prefixed with `Captain `. Print the result for `Sam`.

```text
Captain Sam
```

### 7 · Closures

High priority · [Exercise starter](exercises/04-functions/07-closures.go) · [Open in Go Playground](https://go.dev/play/p/7BiMcosySz0)

Change the counter so one call adds ten points. Create it once and call it twice. Print the two totals on one line.

```text
10 20
```

### 8 · defer

High priority · [Exercise starter](exercises/04-functions/08-defer.go) · [Open in Go Playground](https://go.dev/play/p/-kUzcBTevAa)

Defer a print of `Good night`, then print `Final score: 20` normally. Run the program and check the order.

```text
Final score: 20
Good night
```

### 9 · init Function

Medium priority · [Exercise starter](exercises/04-functions/09-init-function.go) · [Open in Go Playground](https://go.dev/play/p/zVJoF6Nito2)

Give a single-file program an `init` that prints `Load rounds`. Print `Start game` from `main`.

```text
Load rounds
Start game
```

### 10 · Blank Identifier

Medium priority · [Exercise starter](exercises/04-functions/10-blank-identifier.go) · [Open in Go Playground](https://go.dev/play/p/XZMs4NAYxAO)

Call `grade()` and keep only its `bool` result. Print that value.

```text
true
```

## Arrays and slices

### 1 · Arrays

Medium priority · [Exercise starter](exercises/05-slices/01-arrays.go) · [Open in Go Playground](https://go.dev/play/p/KQenbtjoAxA)

Create a two-slot `[2]string` containing `Night Owls` and `Brain Trust`. Print the second team and then the array’s length.

```text
Brain Trust 2
```

### 2 · Slices Basics

High priority · [Exercise starter](exercises/05-slices/02-slices-basics.go) · [Open in Go Playground](https://go.dev/play/p/dNF4czNf8nU)

Start with `[]int{10, 20, 30, 40}`. Take a slice containing the two middle values. Print it and its length.

```text
[20 30] 2
```

### 3 · Slice Internals

High priority · [Exercise starter](exercises/05-slices/03-slice-internals.go) · [Open in Go Playground](https://go.dev/play/p/IEsP7YJzy8i)

Create a four-element array of ints with values 1–4. Slice it from index 2 up to index 3. Print the slice, its length, and its capacity.

```text
[3] 1 2
```

### 4 · Creating Slices

High priority · [Exercise starter](exercises/05-slices/04-creating-slices.go) · [Open in Go Playground](https://go.dev/play/p/jjgZZi_6BTM)

Use `make` to create a three-entry score slice with capacity 5. Set the first entry to 20 and print the slice, length, and capacity.

```text
[20 0 0] 3 5
```

### 5 · append & copy

High priority · [Exercise starter](exercises/05-slices/05-append-and-copy.go) · [Open in Go Playground](https://go.dev/play/p/r-W_TYga-PF)

Start with a slice containing 10 and 20. Append 30. Copy into a separate two-entry slice, then print that slice and the number of copied values.

```text
[10 20] 2
```

### 6 · Nil vs Empty Slices

High priority · [Exercise starter](exercises/05-slices/06-nil-vs-empty-slices.go) · [Open in Go Playground](https://go.dev/play/p/m-BUFe5fJIb)

Declare a nil `[]int` and an empty `[]int{}`. Append 10 to each and print both slices on one line.

```text
[10] [10]
```

### 7 · Slice Tricks

Medium priority · [Exercise starter](exercises/05-slices/07-slice-tricks.go) · [Open in Go Playground](https://go.dev/play/p/ZBOXRK302kh)

Start with `[]int{5, 10, 15, 20}`. Remove 15 by appending the tail to the prefix, then print the resulting slice.

```text
[5 10 20]
```

### 8 · Multidimensional Slices

Medium priority · [Exercise starter](exercises/05-slices/08-multidimensional-slices.go) · [Open in Go Playground](https://go.dev/play/p/J4rZboq5ITL)

Create `[][]int{{10}, {20, 30, 40}}`. Print the last value of row 2 and the length of row 1.

```text
40 1
```

### 9 · slices Package

Medium priority · [Exercise starter](exercises/05-slices/09-slices-package.go) · [Open in Go Playground](https://go.dev/play/p/euELblOaWLW)

Import `slices`. Sort `[]string{"Owls", "Bears", "Cats"}` and print it with the result of checking for `Foxes`.

```text
[Bears Cats Owls] false
```

### 10 · Slice Gotchas

High priority · [Exercise starter](exercises/05-slices/10-slice-gotchas.go) · [Open in Go Playground](https://go.dev/play/p/aT_DZfel5sK)

Start with `scores := []int{10, 0}` and clone it. Set the clone’s first value to 30. Print the original and the clone.

```text
[10 0] [30 0]
```

## Maps

### 1 · Map Basics

High priority · [Exercise starter](exercises/06-maps/01-map-basics.go) · [Open in Go Playground](https://go.dev/play/p/n4_G4JD1xXW)

Create a map with `Owls: 0` and `Bears: 20`. Look up Bears and print its score.

```text
20
```

### 2 · Map Operations

High priority · [Exercise starter](exercises/06-maps/02-map-operations.go) · [Open in Go Playground](https://go.dev/play/p/KIDOlJ6Pc77)

Initialize an empty map. Add `Owls: 10` and `Bears: 10`, update Bears to 30, then delete Owls. Print the remaining count and Bears’ score.

```text
1 30
```

### 3 · Comma-ok Idiom

High priority · [Exercise starter](exercises/06-maps/03-comma-ok-idiom.go) · [Open in Go Playground](https://go.dev/play/p/8sS5lkrY4sh)

Store `Bears: 0`. Print the two results of looking up Bears, then print both results of looking up Cats.

```text
0 true
0 false
```

### 4 · Iterating Maps

High priority · [Exercise starter](exercises/06-maps/04-iterating-maps.go) · [Open in Go Playground](https://go.dev/play/p/AIPMrfVnwo_L)

Put 15, 25, and 5 points in a map for three teams. Use `range` to count how many teams scored at least 15 and print the count.

```text
2
```

### 5 · Map Internals

Medium priority · [Exercise starter](exercises/06-maps/05-map-internals.go) · [Open in Go Playground](https://go.dev/play/p/pGC4RVodH93)

Store a score of 20 under `Brain Trust`. Construct the same key by joining `"Brain"` and `" Trust"`. Print the lookup’s value and presence flag.

```text
20 true
```

### 6 · Sets with Maps

High priority · [Exercise starter](exercises/06-maps/06-sets-with-maps.go) · [Open in Go Playground](https://go.dev/play/p/dqawXPM4LCh)

Create a set with `Owls` and `Bears` marked true. Delete Owls and print whether each team is in the set, Owls first.

```text
false true
```

### 7 · maps Package

Medium priority · [Exercise starter](exercises/06-maps/07-maps-package.go) · [Open in Go Playground](https://go.dev/play/p/06piuJEAslv)

Use `maps.Clone` to copy `map[string]int{"Bears": 5}`. Set the clone’s Bears score to 15. Print the original and cloned scores.

```text
5 15
```
