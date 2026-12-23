# Contributing to Console

Run these commands from the repository root with Go 1.26 or newer. The library, documentation and runnable examples are separate Go modules. Run the checks in each module you change.

## Check a change

```sh
go test -race ./...
go -C docs test -race ./...
go -C examples test ./...
go vet ./...
go -C docs vet ./...
go -C examples vet ./...
```

The [test workflow](../.github/workflows/test.yml) also checks formatting, module files, generated documentation and library coverage.

## Update the README

Edit the introductory guide and the runnable examples table in [README.md](../README.md). The [README generator](readme/main.go) owns the section between the `api:embed` markers.

- For an API example, edit the declaration's GoDoc `Example:` block. Register new package declarations in `apiGroupManifest`. Equivalent package and instance methods share a single example.
- For a recipe, edit the standard Go example in [example_test.go](../example_test.go). Keep expected output directly below each call and update the final Go output assertion. Register new recipe IDs in `readmeExampleSections`.
- For a runnable command, update its [example directory](../examples) and test the output there.

Regenerate the README and inspect the diff.

```sh
go generate .
git diff -- README.md
```

If terminal output changed, [record the affected previews](preview/README.md) after generation. Run the checks above and confirm a second generation leaves the README unchanged.

## Publish a release

Run all checks, review the public API and choose the next semantic version. Run `go generate .` and confirm the working tree is clean, including the module files. Replace `vX.Y.Z` with the release version.

```sh
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

Check the tag's [GitHub Actions run](https://github.com/goforj/console/actions) and verify that the Go module proxy serves the new version.
