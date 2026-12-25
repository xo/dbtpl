# D035. The release workflow publishes the release

Status: Decided.

The maintainers decided on 2026-12-26 that a pushed version tag publishes the
release. Before, the workflow ended with a draft, and a maintainer published it
on GitHub.

## The notes

The tag is annotated, and its message holds the notes. The first paragraph is
the title, as in `dbtpl v1.4.6`, and the text after it is the notes. A tag with
only a title gets the notes that GitHub writes. Make the tag from a file, and
keep the lines that start with `#`:

```sh
git tag -a --cleanup=whitespace -F notes.md vX.Y.Z
```

A tag with a hyphen, such as `v1.5.0-rc1`, makes a prerelease.

## What starts after a release

A release that a workflow publishes with its own token starts no other
workflow. The Homebrew, apt and rpm workflows run on a schedule and find the
release (D031). The Release workflow calls the workflow that announces the
release.

Nothing is published when a build fails, because the release job needs every
build.
