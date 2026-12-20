# Naistrix

[![Go Reference](https://pkg.go.dev/badge/github.com/nais/naistrix.svg)](https://pkg.go.dev/github.com/nais/naistrix)

Naistrix is an opinionated wrapper around the [Cobra library](https://github.com/spf13/cobra), used when building CLI applications in Go.

## Installation

Use `go get` to fetch the latest version of Naistrix:

```bash
go get github.com/nais/naistrix@latest
```

## Usage

Start with the [examples](examples/) quickstart, or explore the three complete
example applications. See [Deploy](examples/deploy/) for guided input collection
and command replay.

### Application lifecycle

An `Application` is single-use: create it, register commands and flags, then call
`Run` once. A failed run still consumes the application; create a new application
to retry or execute another invocation, including in tests. Subsequent calls to
`Run` return `naistrix.ErrApplicationAlreadyRun` without executing commands.

Aliases and deprecated-command replacements are handled within the original run
and do not require another call to `Run`. Applications are not safe for concurrent
use.

### Export CLI documentation

After registering commands and flags, call `app.Documentation()` to get a
[`clidoc.Document`](clidoc/document.go). For example, to write JSON to `w`:

```go
func exportDocs(app *naistrix.Application, w io.Writer) error {
    doc, err := app.Documentation()
    if err != nil {
        return err
    }
    return json.NewEncoder(w).Encode(doc)
}
```

Set `Argument.Description` to explain a positional argument in `--help` and
generated documentation. Both use the static `Prompt` as a fallback. The
**Arguments** section follows **Usage** and lists static choices, whether
they accept any letter case, and which arguments you can repeat.

The export also includes the static prompt separately. It records
whether prompts and choices are dynamic without calling `PromptFunc` or
`ChoicesFunc`.

Treat static prompts and choices as public documentation. `Sensitive` masks
user input and redacts wizard previews, but the export still includes the
declared prompts and choices.

## Local development

### Clone the repository:

```bash
git clone git@github.com:nais/naistrix.git
cd naistrix
```

### Install tools

Naistrix uses [mise](https://mise.jdx.dev/) to handle dependencies and tasks. After installing mise run the following command to install tools:

```bash
mise install
```

The tool lockfile is [`mise/mise.lock`](mise/mise.lock). After changing tool
versions, run `mise lock` and include the updated lockfile in the change. Use
`mise lock --check` to verify it.

### Make changes

First, create a new branch for your changes:

```bash
git checkout -b my-feature-branch
```

Make the necessary changes to the codebase. When committing your changes, make sure to follow the [conventional commit specification](https://www.conventionalcommits.org/en/v1.0.0/). This helps maintain a clean and understandable project history along with a nice automated Changelog.

The repository contains a [`commit-msg`](script/semantic-commit-hook.sh) git hook that might be helpful. To enable this you can do the following from the project root:

```bash
ln -s ../../script/semantic-commit-hook.sh .git/hooks/commit-msg
```

There are also several mise tasks that you can use to validate your changes. See all available tasks by running:

```bash
mise run
```

### Create pull request

Once you have made your changes and committed them, push your branch and make a pull request against the `main` branch.

Use a Conventional Commit title for the pull request as well, for example `feat: document configuration keys`. When squash-merging, keep the final squash commit title conventional: release generation reads that title, not the individual commit messages included in its body.

## License

MIT, see [LICENSE.txt](LICENSE.txt) for details.
