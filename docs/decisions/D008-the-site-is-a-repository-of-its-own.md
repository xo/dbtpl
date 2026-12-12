# D008. The site is a repository of its own

Status: Decided.

The maintainers decided on 2026-12-12 that the site for dbtpl lives in its own
repository, `dbtpl-site`, and follows the layout of the other `xo` sites,
which came from the chromedp site. It is an Astro site built with Starlight
and pnpm.

Every example on the site is a folder with a schema, the command that runs
dbtpl, and the output the command gives. A test runs each example against
SQLite and compares the output, so that the site cannot show output that the
current dbtpl does not give.
