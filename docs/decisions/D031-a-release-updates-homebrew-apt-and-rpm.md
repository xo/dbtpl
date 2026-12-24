# D031. A release updates Homebrew, apt and rpm

Status: Decided.

The maintainers decided on 2026-12-19 that dbtpl publishes its releases as
the other xo apps do, with the workflows of usql and zuzu as the pattern.

## What a release has

The Release workflow already builds one archive for each platform, named
`dbtpl-VER-OS-ARCH.tar.bz2`, or `.zip` for Windows. Each holds the binary
and `LICENSE`. For 64 bit Linux it also builds `dbtpl_static-VER-linux-ARCH`,
whose binary depends on no library. The other workflows read these archives
by name.

## Homebrew

`dbtpl` has a formula in the tap `xo/homebrew-xo`, which replaces the formula
of `xo`. The tap maps `xo` to `dbtpl`, so that `brew upgrade` moves an
installed `xo` to `dbtpl`. The formula builds dbtpl from the source archive
of a tag, with the build tag and the version flags of the Release workflow.

`.github/workflows/homebrew.yml` runs every 12 hours, at minute 7. When the
latest published release is newer than the formula, it writes the url and
the sha256 of the new source archive into the formula, and pushes it to the
tap. It needs the secret `HOMEBREW_TOKEN`, a token that can push to the tap.

## apt and rpm

`.github/apt/nfpm.yaml` and `.github/rpm/nfpm.yaml` make a deb and an rpm
package from the static archive. The package installs the binary as
`/usr/bin/dbtpl`, and depends on nothing. The other Linux binary needs glibc
2.43 or later, which many systems do not have.

`.github/workflows/apt.yml` and `rpm.yml` publish the packages to
`https://apt.xoxo.sh` and `https://rpm.xoxo.sh/`. Each runs every 12 hours,
apt at minute 47 and rpm at minute 57. A run that finds the repository
current changes nothing.

Those two addresses are one repository for every program of xo. The two
workflows are copies of the ones of zuzu at 38d1684, which share the
repository:

- On apt, dbtpl owns the folder `pool/main/d/dbtpl`, and a run writes and
  deletes files there only. It reads the packages of the other programs from
  the bucket, and writes the index of the whole pool.
- On rpm, a run writes and deletes only the files whose names start with
  `dbtpl-` and a digit. It writes `dbtpl.repo`, and the key as `dbtpl.asc`.

The first copies, from an earlier version of zuzu, assumed a bucket for each
program, and each run deleted the packages of every other program. They
never ran.

The workflows read these secrets: `R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`,
`R2_SECRET_ACCESS_KEY` and `R2_BUCKET` for apt, `R2_RPM_ACCESS_KEY_ID`,
`R2_RPM_SECRET_ACCESS_KEY` and `R2_RPM_BUCKET` for rpm, and
`APT_GPG_PRIVATE_KEY` and `APT_GPG_PASSPHRASE` for both.

## What ran

nFPM v2.49.0 built a deb and an rpm from the static archive of v1.4.1, with
these two configurations. Each holds `/usr/bin/dbtpl` and the license. The
rpm was not signed, because the key is a secret of the repository. The
static binary of v1.4.1 reports `dbtpl 1.4.1`, as the workflows check, and
reads DuckDB. actionlint finds no problem in the three workflows.

The three workflows first ran on GitHub on 2026-12-19, and passed. They
passed again on 2026-12-24. On 2026-12-25 the formula in the tap named
v1.4.1, and `apt.xoxo.sh` and `rpm.xoxo.sh` each held v1.3.1, v1.4.0 and
v1.4.1, for 64 bit x86 and 64 bit arm.
