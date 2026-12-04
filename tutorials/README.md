# Learn dies

Hands-on lessons that teach dies from the first blank to jigs and observers. Each lesson explains a topic, then gives you code to finish and tests that tell you what's still wrong, in plain words. Each lesson builds on the ones before it.

[![Open in GitHub Codespaces](https://github.com/codespaces/badge.svg)](https://codespaces.new/reconcilerio/dies?devcontainer_path=.devcontainer/tutorials/devcontainer.json)

## Start

**In a Codespace:** open the badge above. You get an editor in your browser, with Go and everything the lessons need already compiled. Then, in its terminal:

```sh
tutor
```

**On your own machine:** you need Go 1.27 or later and a clone of this repository.

```sh
cd tutorials
go run ./tutor        # or: alias tutor='go run ./tutor'
```

The first run compiles the Kubernetes types the lessons use, which takes a minute. `go run ./tutor warm` does that ahead of time.

## How a lesson works

Each lesson is a directory of [`lessons/`](lessons):

- `README.md` explains the topic, then lists your tasks.
- `exercise.go` has a function for each task, with a `TODO` to replace.
- `exercise_test.go` checks your work. You don't need to read it: `tutor test` explains each failure.

Work through the README, edit `exercise.go`, and check it:

| Command                     | Does                                                                 |
| --------------------------- | -------------------------------------------------------------------- |
| `tutor`                     | Your progress, and the lesson to do next                             |
| `tutor test`                | Checks the lesson you're on, and moves you on when it passes         |
| `tutor watch`               | Checks it again each time you save                                   |
| `tutor hint`                | Reveals a hint, one more each time                                   |
| `tutor solution`            | Shows how a finished version differs from your code                  |
| `tutor solution --apply`    | Replaces your code with the finished version, keeping yours          |
| `tutor reset`               | Starts the lesson over, keeping your code                            |

Each takes a lesson, such as `tutor test 2`, to work on one out of order. Your progress, and any code `tutor` replaces, is kept in `.progress/`, which git ignores. Each lesson's finished version is in its `solution/` directory, if you'd rather read it there. Its tests build only with `-tags solution`, so `go test ./...` runs just yours.

## Lessons

**Part 1: Basics**

1. [Blanks and reading fields](lessons/01-blanks)
2. [Stamping: immutable and mutable dies](lessons/02-stamping)
3. [Field handles and presence](lessons/03-handles)
4. [Errors](lessons/04-errors)
5. [Nested dies, roots and unions](lessons/05-nesting)
6. [List maps](lessons/06-listmaps)
7. [Atomic lists](lessons/07-lists)
8. [Maps](lessons/08-maps)
9. [Feeding and releasing](lessons/09-feeding)

**Part 2: Intent and patches**

10. [Intent](lessons/10-intent)
11. [Patches and scopes](lessons/11-patches)
12. [Copying between dies](lessons/12-copying)

**Part 3: The die client**

13. [A typed client](lessons/13-client)
14. [Server-side apply](lessons/14-apply)
15. [Status and lists](lessons/15-status)

**Part 4: Your own types**

16. [Dies for your own types](lessons/16-owntypes)
17. [Dies for another package's types](lessons/17-foreign)
18. [Validation from markers](lessons/18-markers)
19. [Validation and defaulting logic](lessons/19-logic)
20. [Conversion between versions](lessons/20-conversion)

**Part 5: Advanced**

21. [Unstructured dies](lessons/21-unstructured)
22. [Molds](lessons/22-molds)
23. [JSONPath](lessons/23-jsonpath)
24. [Observers](lessons/24-observers)
25. [Jigs](lessons/25-jigs)

**Part 6: Capstone**

26. [A reconciler](lessons/26-capstone)

## For maintainers

The lessons run in CI, as part of `make test`. `tutor verify` checks each lesson's solution passes its tests, and that its stub fails each task through the tests' feedback, as a learner starts it, rather than with a panic or a build error. `tutor sync`, which `make generate` runs, copies each lesson's tests to its solution.

A new lesson needs:
- a directory in `lessons/`, named `NN-slug`, with `lesson.json`, `README.md`, `HINTS.md`, `exercise.go` and `exercise_test.go`;
- its solution in the lesson's `solution/` directory, of the same package name. `tutor sync` writes the solution's tests, which build only with the `solution` build tag: `go test -tags solution ./lessons/.../solution/...` runs them.

A lesson whose learner generates dies sets `"generate": true` in `lesson.json`, so `tutor test` runs diegen on the learner's package first. If its stub has no markers yet, and so doesn't build, `"expectBuildError"` is a pattern every build error of the stub must match; if it has them, `tutor verify` generates its dies to test it. `go generate` in this directory, which `make generate` runs, generates the dies of [`course/`](course) and of every solution.

Its tests are subtests named `task N: …`, one for each `TODO(N)`, and use [`internal/check`](internal/check), whose failures say what should be true and how to get there.
