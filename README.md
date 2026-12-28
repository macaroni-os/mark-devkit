<p align="center">
  <img src="https://github.com/macaroni-os/macaroni-site/blob/master/site/static/images/logo.png">
</p>

# M.A.R.K. Development Kit

[![Build on push](https://github.com/macaroni-os/mark-devkit/actions/workflows/push.yml/badge.svg)](https://github.com/macaroni-os/mark-devkit/actions/workflows/push.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/macaroni-os/mark-devkit)](https://goreportcard.com/report/github.com/macaroni-os/mark-devkit)
[![CodeQL](https://github.com/macaroni-os/mark-devkit/actions/workflows/codeql-analysis.yml/badge.svg)](https://github.com/macaroni-os/mark-devkit/actions/workflows/codeql-analysis.yml)

The Macaroni OS M.A.R.K. Development tool.


# Kit Merge

The `kit merge` command permits to generate and update a specific kit
with the *atoms* defined in YAML files reading the ebuild from external
repository or different kits and branches.

The Github Token is read from `GITHUB_TOKEN` environment variable or from
the *authorization* section of the configuration file.

```
$> mark-devkit kit merge --help
Merge packages between kits.

Usage:
   kit merge [flags]

Aliases:
  merge, m, me

Flags:
      --concurrency int            Define the elaboration concurrency. (default 3)
      --deep int                   Define the limit of commits to fetch. (default 5)
      --github-user string         Override the default Github user used for PR.
  -h, --help                       help for merge
      --keep-workdir               Avoid to remove the working directory.
      --pr                         Push commit over specific branch and as Pull Request.
      --push                       Push commits to origin.
      --signature-email string     Specify the email of the user for the commits.
      --signature-name string      Specify the name of the user for the commits.
      --skip-pull-sources          Skip pull of sources repositories.
      --skip-reposcan-generation   Skip reposcan files generation.
      --specfile string            The specfiles of the jobs.
      --to string                  Override default work directory. (default "workdir")
      --verbose                    Show additional informations.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.
```

These the main features:

* generation and update of the profiles directory of the target kit: (categories, repo_name, thirdpartymirrors, etc.)
* generation and update of the metadata directory of the target kit
* generation and update of the eclass directory of the target kit
* automatic merge of the defined packages in the YAML file (optionally with specific conditions)
  from sources kit to the target kit. The last version ebuild is merged.
* automatic bump with a new revision of existing ebuild with changes
* generate and update static directories defined in the YAML file.
* permits to merge changes as direct commits in the target kit branch or through Github PR.

```
$> mark-devkit kit merge --help
Merge packages between kits.

Usage:
   kit merge [flags]

Aliases:
  merge, m, me

Flags:
      --concurrency int            Define the elaboration concurrency. (default 3)
      --deep int                   Define the limit of commits to fetch. (default 5)
  -h, --help                       help for merge
      --push                       Push commits to origin.
      --signature-email string     Specify the email of the user for the commits.
      --signature-name string      Specify the name of the user for the commits.
      --skip-pull-sources          Skip pull of sources repositories.
      --skip-reposcan-generation   Skip reposcan files generation.
      --specfile string            The specfiles of the jobs.
      --to string                  Override default work directory. (default "workdir")
      --verbose                    Show additional informations.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.

```

Example:

```
$> mark-devkit kit merge --config contrib/config.yml --specfile ~/dev/macaroni/kit-fixups/core-kit/merge.kit.d/core.yml \
    --concurrency 10 --verbose --signature-email "mark-bot@macaronios.org" --signature-name "MARK Bot"
```

# Kit clean

The `kit clean` command permits to purge old ebuilds.

```
$> mark-devkit kit clean --help
Clean old packages from kits.

Usage:
   kit clean [flags]

Aliases:
  clean, purge, c

Flags:
      --concurrency int            Define the elaboration concurrency. (default 3)
      --deep int                   Define the limit of commits to fetch. (default 5)
      --github-user string         Override the default Github user used for PR.
  -h, --help                       help for clean
      --keep-workdir               Avoid to remove the working directory.
      --pr                         Push commit over specific branch and as Pull Request.
      --push                       Push commits to origin.
      --signature-email string     Specify the email of the user for the commits.
      --signature-name string      Specify the name of the user for the commits.
      --skip-pull-sources          Skip pull of sources repositories.
      --skip-reposcan-generation   Skip reposcan files generation.
      --specfile string            The specfiles of the jobs.
      --to string                  Override default work directory. (default "workdir")
      --verbose                    Show additional informations.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.
```

The Github Token is read from `GITHUB_TOKEN` environment variable.

The number of ebuilds maintained depends on *default* versions defined in the YAML
as `atoms_defaults`:

```yaml
target:
  atoms_defaults:
    max_versions: 2
```

or directly as custom field *max_versions* of the defined package:

```yaml
target:
  atoms:
    - pkg: dev-util/mark-devkit
      max_versions: 2
```

and if it's been pinned a specific version:

```yaml
target:
  atoms:
    - pkg: dev-util/mark-devkit
      versions:
        - "0.8.0"
```

Example:

```
$> mark-devkit kit clean --config contrib/config.yml --specfile ~/dev/macaroni/kit-fixups/mark-kit/merge.kit.d/macaroni.yml \
    --concurrency 10 --verbose --signature-email "mark-bot@macaronios.org" --signature-name "MARK bot" --pr --push
```

# Kit distfiles-sync

The `kit distfiles-sync` permits to generate and/or sync the distfiles mirror as *flat* mode.

```
$> mark-devkit kit distfiles-sync --help
Sync distfiles for a list of kits.

Usage:
   kit distfiles-sync [flags]

Aliases:
  distfiles-sync, ds, distfiles

Flags:
      --backend string              Set the fetcher backend to use: dir|s3. (default "dir")
      --check-only-size             Just compare file size without MD5 checksum.
      --concurrency int             Define the elaboration concurrency. (default 3)
  -h, --help                        help for distfiles-sync
      --keep-workdir                Avoid to remove the working directory.
      --minio-bucket string         Set minio bucket to use or set env MINIO_BUCKET.
      --minio-endpoint string       Set minio endpoint to use or set env MINIO_URL.
      --minio-keyid string          Set minio Access Key to use or set env MINIO_ID.
      --minio-prefix string         Set the prefix path to use or set env MINIO_PREFIX. Note: The path is without initial /.
      --minio-region string         Optionally define the minio region.
      --minio-secret string         Set minio Access Key to use or set env MINIO_SECRET.
      --pkg stringArray             Sync only specified packages.
      --show-summary                Show YAML/JSON summary results
      --skip-reposcan-generation    Skip reposcan files generation.
      --specfile string             The specfiles of the jobs.
      --summary-format string       Specificy the summary format: json|yaml (default "yaml")
      --to string                   Override default work directory. (default "workdir")
      --verbose                     Show additional informations.
      --write-summary-file string   Write the sync summary to the specified file in YAML/JSON format.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.
```

It supports two backends:

* `dir`: It syncs tarballs to a filesystem directory

* `s3`: It syncs tarballs to an S3/Minio/Ceph Object Store. Considering that the S3 doesn't share
  a specific hash of the target object `mark-devkit` sets custom Metadata attributes with the
  tarball BLAKE2B and/or SHA512 hashes.

It permits to defined additional mirrors where download tarballs if the main URLs are no more valid
with different layouts: *flat* or *content-hash*.

```yaml
fallback_mirrors:
  - alias: macaroni-cdn-hash
    uri:
      - https://distfiles.macaronios.org/distfiles
      - https://distfiles-flat.macaronios.org/
    layout:
      modes:
        - type: "content-hash"
          hash: "SHA512"
          hash_mode: "8:8:8"

  - alias: macaroni-cdn-flat
    uri:
      - https://distfiles-flat.macaronios.org/distfiles
```

# Kit bump-release

The command `kit bump-release` permits to bump a revision to a specific `meta-repo`.

The `meta-repo` is used by *ego* to sync kits.

```
$> mark-devkit kit bump-release --help
Bump a new kits release.

Usage:
   kit bump-release [flags]

Aliases:
  bump-release, br, bump, release

Flags:
      --deep int                 Define the limit of commits to fetch. (default 5)
  -h, --help                     help for bump-release
      --push                     Push commits to origin.
      --signature-email string   Specify the email of the user for the commits.
      --signature-name string    Specify the name of the user for the commits.
      --specfile string          The specfiles of the jobs.
      --to string                Override default work directory. (default "workdir")
      --verbose                  Show additional informations.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.
```

The kits of the release are defined in the specfile:

```yaml
release:
  target:
    name: meta-repo
    url: https://github.com/macaroni-os/meta-repo
    branch: mark-iii
  main_kit: core-kit
  sources:
    - name: core-kit
      url: https://github.com/macaroni-os/core-kit
      branch: mark-iii
  # Optional: kits available in the release but not synced by default.
  extras:
    - name: xlibre-kit
      url: https://github.com/macaroni-os/xlibre-kit
      branch: mark-iii
  # Optional: kit profiles that could be enabled by the user.
  kit_profiles:
    xlibre:
      conflicts: [ "xorg-kit" ]
      depends: [ "core-kit" ]
  # Optional: default python profile of the release.
  default_python_profile: mark
```

The `extras` kits are written in the `kit_extras` field of `kit-info.json` and in
`kit-sha1.json`, but not in `repos.conf/`, `kit_order`, `kit_settings` and
`release_defs`: the original `ego` tool doesn't sync them. The fields `kit_profiles`
and `default_python_profile` are copied as is in `kit-info.json`
(see the `ego` command).

The metadata files are regenerated at every bump: manual changes of these files
in the `meta-repo` are lost.

# Kit bump-community

The command `kit bump-community` generates the `kits.json` file of a community
repository, with the kits that the users can add with
`mark-devkit ego kit add-extra-kit <kit> --community` (see [Communities](#communities)).
It supports the same flags of the `kit bump-release` command.

```yaml
community:
  description: "Kits of the Foo community"
  target:
    name: community-kits
    url: https://github.com/foo/community-kits
    branch: main
  # The fields of every kit are the same of the extra_kits option.
  kits:
    - name: foo-kit
      url: https://github.com/foo/foo-kit
      branch: main
    - name: bar-kit
      url: https://github.com/foo/bar-kit
      branch: mark-iii
      priority: 10
```

```
$> mark-devkit kit bump-community --specfile community.yml --push
```

The branches of the kits are checked before the bump. The `bump_date` field is
updated, with a new commit, only when the list of the kits is changed:

```json
{
  "version": 1,
  "bump_date": "2026-12-17T21:30:00Z",
  "description": "Kits of the Foo community",
  "kits": [
    { "name": "foo-kit", "url": "https://github.com/foo/foo-kit", "branch": "main" },
    { "name": "bar-kit", "url": "https://github.com/foo/bar-kit", "branch": "mark-iii", "priority": 10 }
  ]
}
```

# Kit clone

The command `kit clone` permits to clone a list of kits and optionally generate:

* a YAML file with the list of the kits and the hash of the last commit

* generate the *reposcan* JSON files through the *anise-portage-converter* tool.

```
mark-devkit kit clone --help
Clone/Sync kits locally from a YAML specs rules file.

Usage:
   kit clone [flags]

Aliases:
  clone, c, cl, sync

Flags:
      --concurrency int             Define the elaboration concurrency. (default 3)
      --deep int                    Define the limit of commits to fetch. (default 5)
      --generate-reposcan-files     Generate reposcan files of the pulled kits.
  -h, --help                        help for clone
      --kit-cache-dir string        Directory where generate reposcan files. (default "kit-cache")
      --show-summary                Show YAML summary results
  -q, --quiet                       Reduce the output: hide the git progress and the clone/pull messages.
      --single-branch               Pull only the used branch. (default true)
      --specfile string             The specfiles of the jobs.
      --to string                   Target dir where sync kits. (default "output")
      --verbose                     Show additional informations.
      --write-summary-file string   Write the sync summary to the specified file in YAML format.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.
```

# Ego

The command `ego` is the replacement of the original Funtoo `ego` tool
for the management of the meta-repo, kits and Portage profiles of the system.
It uses the same logic of the `kit clone` command to sync the kits.

The configuration is read from `/etc/mark-ego.yml` or from the legacy
`/etc/ego.conf` file (see [Configuration](#configuration)). The differences
with the original tool are described in
[Differences from the original ego](#differences-from-the-original-ego).

```
$> mark-devkit ego sync                         # sync meta-repo, kits, repos.conf and profiles
$> mark-devkit ego sync -j 4                    # sync 4 kits in parallel
$> mark-devkit ego kit status -a                # show kits status (also the disabled kits)
$> mark-devkit ego kit enable xlibre-kit        # enable an extra kit (kit_extras)
$> mark-devkit ego kit disable games-kit        # disable a kit of the release
$> mark-devkit ego kit enable --profile xlibre  # enable a kit profile (kit_profiles)
$> mark-devkit ego kit add-extra-kit my-kit https://github.com/myorg/my-kit --priority 10  # add a custom kit (extra_kits)
$> mark-devkit ego kit remove-extra-kit my-kit  # remove a custom kit (extra_kits)
$> mark-devkit ego kit add-community-url https://github.com/foo/community-kits  # add a community (communities_kits)
$> mark-devkit ego show-community --sync        # show the kits exposed by the communities
$> mark-devkit ego kit add-extra-kit foo-kit --community  # add a kit of a community (extra_kits)
$> mark-devkit ego profile show                 # show the profiles and the enabled kit profiles
$> mark-devkit ego profile flavor desktop
$> mark-devkit ego profile mix-ins +gnome -kde  # add and remove mix-ins
$> mark-devkit ego profile mix-ins -kde        # the flags must be used before mix-ins
$> mark-devkit ego profile python mark          # set the python profile
```

### Parallel sync

With `sync_jobs` (or `ego sync --jobs N`) greater than 1 the kits are synced in
parallel; the meta-repo is always synced before the kits, with the same output
of the kits. The summary and the
errors follow the order of the kits, and an error on a kit doesn't stop the sync
of the others.

On a terminal every kit in progress has a progress bar, replaced at the end by a
line with the result:

```
✔ core-kit                  mark-iii             @ 41c0f8d6cff6
✔ games-kit                 mark-iii             @ db21a71f6e31 (already up to date)
dev-kit               mark-iii         [======>-----------]  40 % receiving 48.2 MiB (3.1 MiB/s)
net-kit               mark-iii         [====>-------------]  28 % Compressing objects:  44% (678/1540)
```

The percentage is an estimate: go-git reports the progress only for the phases
executed by the server (`Enumerating`, `Counting` and `Compressing objects`, until
40%). During the download the bar stays at 40% and the text shows the received
bytes and the speed; the indexing of the received objects goes from 90% to 100%.

Without a terminal (for example in a cron job), with `--quiet`, `--verbose` or
`--show-summary`, the bars are not used and every kit prints a line when it
starts and when it ends. The objects received are written on disk, but go-git
uses memory to index them: the peak depends mainly on the biggest kit and every
kit synced at the same time adds its own usage. A high number of jobs requires
more RAM; 4 is a good value for most systems.

### Use mark-devkit as ego

`mark-devkit` could be executed through the links `ego` and `epro`, like the
original tool, when the original tool is removed from the system:

```
$> ln -s mark-devkit /usr/bin/ego   # ego <args>  ->  mark-devkit ego <args>
$> ln -s mark-devkit /usr/bin/epro  # epro <args> ->  mark-devkit ego profile <args>
$> ego sync
$> epro mix-ins -kde +gnome
```

The links conflict with the files of the original `ego` package, so they must be
created only after its removal. The commands of the original tool not available
(`ego boot`, `ego doc`, `ego query`, `ego config get/set`) exit with an error.

## Configuration

The configuration is read from `/etc/mark-ego.yml` if present, otherwise from the
legacy `/etc/ego.conf` (INI format). If both files are missing, the default values
are used. When `/etc/mark-ego.yml` is present, `/etc/ego.conf` is ignored.
A complete commented example is available in `contrib/ego/mark-ego.yml`.

### General options

In `/etc/mark-ego.yml` these options are at the top level, in `/etc/ego.conf`
they are in the `[global]` section.

| `mark-ego.yml` | `ego.conf` `[global]` | Default | Description |
|---|---|---|---|
| `release` | `release` | `mark-iii` | The branch of the meta-repo to sync. |
| `meta_repo_url` | `meta_repo_url` | `<sync_base_url>` with `meta-repo` | The URL of the meta-repo. It accepts also a local path (`/path` or `file:///path`): in this case the metadata are read from the filesystem and the meta-repo is not synced. |
| `meta_repo_path` | `meta_repo_path` | `/var/git/meta-repo` | The directory where the meta-repo is cloned. |
| `sync_base_url` | `sync_base_url` | `https://github.com/macaroni-os/{repo}` | The template of the kits URL; `{repo}` is replaced with the kit name. If not set and `meta_repo_url` is a remote URL, it's derived from it. |
| `kits_path` | `kits_path` | `kits` | The directory of the kits: a relative path is under `meta_repo_path`, an absolute path is used as is. |
| `extra_kits_path` | - | `/var/git/extra-kits` | The directory of the custom kits defined in `extra_kits`: a relative path is under `meta_repo_path`, an absolute path is used as is. Available only in `mark-ego.yml`. |
| `extra_kits_dirs` | - | `[/etc/macaroni/mark-extra-kits.d/]` | Directories containing extra kit definitions. Paths are resolved under `ROOT`. Available only in `mark-ego.yml`. |
| `sync_jobs` | - | `1` | The number of kits synced in parallel (option `--jobs` of `ego sync`). Available only in `mark-ego.yml`. |
| `kits_depth` | `kits_depth` | `2` | The number of commits to fetch for every kit. The value `0` means depth 1, like the original `ego` tool. |
| `repos_conf_path` | `repos_conf_path` | `/etc/portage/repos.conf` | The directory where the `ego-<kit>` files are written. |
| `main_repo` | - | `core-kit` | The main repository: `main-repo` of `repos.conf`, the kit with the arch profiles and the default repository of the profiles without a `repo:` prefix. Available only in `mark-ego.yml`. |
| `profiles_repos` | - | - | The kits where the profiles (flavors, mix-ins, etc.) are read, in addition to `main_repo` that is always used (see [Profiles](#profiles)). Available only in `mark-ego.yml`. |
| `python_profile` | `python_kit_profile` | `default_python_profile` of the meta-repo or `mark` | The python profile used when it isn't defined in `/etc/portage/make.profile/parent`. |
| `sync_user` | `sync_user` | `portage` | The owner of the files after a sync executed as root, used only when the meta-repo doesn't exist yet. Otherwise, the owner of the meta-repo directory is preserved. |

### Kits options

| `mark-ego.yml` | `ego.conf` | Description |
|---|---|---|
| `kits_branches: {kit: branch}` | `[kits]` `kit = branch` | Use a branch different from the default branch of the kit. |
| `disabled_kits: [kit, ...]` | `[kits]` `kit = skip` | Disable kits of the release or custom kits. |
| `enabled_kits: [kit, ...]` | - | Enable kits defined in `kit_extras`, that are disabled by default. |
| `kit_profiles: [profile, ...]` | - | Enable kit profiles (`kit_profiles` of the meta-repo). |
| `extra_kits: [...]` | - | Add custom kits not available in the meta-repo. |
| `communities_kits: [...]` | - | The repositories with the kits exposed by the communities (see [Communities](#communities)). |

Every element of `extra_kits` supports these fields:

| Field | Mandatory | Default | Description |
|---|---|---|---|
| `name` | yes | - | The name of the kit and of its directory. |
| `url` | yes | - | The URL of the git repository. |
| `branch` | no | default branch of the remote | The branch to use. |
| `commit_sha1` | no | - | Pin the kit to a specific commit. |
| `priority` | no | `1` | The priority of the kit in `repos.conf`. |
| `depth` | no | `kits_depth` | The number of commits to fetch for this kit. |

```yaml
release: mark-iii
disabled_kits:
  - games-kit
extra_kits:
  - name: my-kit
    url: https://github.com/myorg/my-kit
    branch: master
    priority: 10
```

You can also define one custom kit per `.yml` or `.yaml` file (symlinks are
followed) in the directories listed in `extra_kits_dirs`. Each file contains a single mapping with the same
fields as an item in `extra_kits`. Use a unique kit name across the main
configuration and all directories. `ego kit add-extra-kit` writes to
`extra_kits` in the main configuration.

`ego kit disable <name>` saves the custom kit in `disabled_kits` and immediately
removes its generated `ego-<name>` file from `repos_conf_path`. It also updates
`make.profile/parent` and removes direct references to the disabled kit. The kit
definition and clone remain available. Run `ego kit enable <name>` followed by
`ego sync` to restore the Portage entry.

### Communities

A community repository exposes a list of kits, in the `kits.json` file generated by
the `kit bump-community` command, that the users can add in the `extra_kits` option.
Every element of `communities_kits` supports these fields:

| Field | Mandatory | Default | Description |
|---|---|---|---|
| `name` | yes | - | The name of the community. |
| `url` | yes | - | The URL of the git repository. With the `file://` prefix the `kits.json` file is read directly from the local directory (under `ROOT`). |
| `branch` | no | default branch of the remote | The branch to use. |

The remote repositories are cloned under `/var/git/communities/<name>`. The
`kits.json` file is synced automatically if it isn't available locally,
otherwise only with the `--sync` flag of `ego show-community`. The command
`ego sync` doesn't sync the communities.

```
$> mark-devkit ego kit add-community-url https://github.com/foo/community-kits
$> mark-devkit ego kit add-community-url file:///srv/community-kits --name local
$> mark-devkit ego show-community                  # show the kits of all communities
$> mark-devkit ego show-community foo --sync       # update and show the kits of a community
$> mark-devkit ego kit add-extra-kit foo-kit --community
$> mark-devkit ego kit add-extra-kit foo-kit --community-name local --branch devel
$> mark-devkit ego kit remove-community-url local
```

The kit added with `--community` is copied in `extra_kits` with its fields; the flags
`--branch`, `--commit-sha1`, `--priority` and `--depth` override them. If the kit
is available in multiple communities, the `--community-name` flag is needed.
The changes of the community are not applied to the kits already added: remove
the kit and add it again. The command `ego kit remove-community-url` doesn't remove
the kits added from the community.

```yaml
communities_kits:
  - name: foo
    url: https://github.com/foo/community-kits
    branch: main
```

### Environment variables and flags

* `--ego-config <file>` or `EGO_CONFIG`: use a different configuration file. A file
  with the `.yml` or `.yaml` extension is read as YAML, otherwise as INI.
* `ROOT`: all paths are read and written under this directory.
* `EGO_SYNC_BASE_URL`: override the `sync_base_url` option.

### Notes

* The commands `ego kit enable`, `ego kit disable`, `ego kit add-extra-kit`,
  `ego kit remove-extra-kit`, `ego kit add-community-url` and
  `ego kit remove-community-url` update only `/etc/mark-ego.yml`: with the legacy
  `/etc/ego.conf` they return an error. To convert the legacy file use:

```
$> mark-devkit ego config migrate --dry-run   # print the converted YAML configuration
$> mark-devkit ego config migrate             # write /etc/mark-ego.yml
```

  The `/etc/ego.conf` file is not modified (it's still used by the original `ego`
  tool).
* When the configuration file is written, only the options that have been set
  are stored; the default values stay in the code.
* The other options of the original `/etc/ego.conf` file are ignored without errors.

The `kit-info.json` file of the meta-repo supports these additional fields:

* `kit_extras`: the settings of the kits (like `kit_settings`) that are not synced
  by default but only when enabled by the user or by a kit profile.

* `kit_profiles`: the kit profiles that could be enabled by the user. A kit profile
  enables the kits defined in the `kits` field (or the `<profile>-kit` kit if not
  defined) and the kits in `depends` and disables the kits in `conflicts`:

```json
  "kit_profiles": {
    "xlibre": {
      "conflicts": [ "xorg-kit" ],
      "depends": [ "core-kit", "core-gl-kit" ]
    }
  }
```

* `default_python_profile`: the python profile of the release, used when it isn't
  defined in `/etc/portage/make.profile/parent` and in the configuration file
  (see [Python profile](#python-profile)):

```json
  "default_python_profile": "mark"
```

## Profiles

The directories of the Portage profiles of a kit are defined by the file
`profiles/profiles.mark.yaml` of the kit. The paths are relative to the `profiles`
directory of the kit and the directories could have any name:

```yaml
version: 1
profiles:
  arch: mark/arch
  build: mark/build
  flavor: mark/flavor
  mix-ins: mark/mix-ins
  python: funtoo/kits/python-kit
```

| Key | Description |
|---|---|
| `arch` | The arch profiles. The subarches are under `<arch>/<arch name>/subarch`. Only the main repository provides the arch profiles. |
| `build` | The build profiles. |
| `flavor` | The flavor profiles. |
| `mix-ins` | The mix-ins. The mix-ins of an arch are under `<mix-ins>/<arch name>/mix-ins`. |
| `python` | The python profiles (see [Python profile](#python-profile)). Only the value of the main repository is used, for all kits. |

* The profiles are read only from the main repository (`main_repo`) and from the
  kits of the `profiles_repos` option of `/etc/mark-ego.yml`. The main repository
  is always used: the kits of `profiles_repos` are in addition to it, so without
  the option only the profiles of the main repository are available. A kit of
  `profiles_repos` could be a kit of the release, an extra kit or a kit of a
  community; it's ignored with a warning if it isn't in `repos.conf` or if it
  doesn't provide the `profiles.mark.yaml` file:

```yaml
# /etc/mark-ego.yml
profiles_repos:
  - foo-kit
```

* The profiles of a kit that is not the main repository are shown and set with
  the `<kit>:` prefix, so the same name could be used by different kits:

```
$> mark-devkit ego profile list mix-ins
    gnome, foo-kit:gnome, kde
$> mark-devkit ego profile mix-ins +foo-kit:gnome -kde
```

* A mix-in could be always removed, also if its kit is no longer in
  `profiles_repos` or if it's no longer available. Only the new mix-ins must be
  available.
* The `profiles_repos` option doesn't change the python profiles: the entries are
  added for every enabled kit that provides the selected python profile (see
  [Python profile](#python-profile)).
* The same directory can't be used by two keys and only the keys above are
  supported. If the file of the main repository is not valid, the `ego profile`
  commands return an error; the invalid file of another kit is ignored with a
  warning.
* If the main repository doesn't provide the file, no profiles are available.
  The sync of the kits and `repos.conf` work anyway.
* The type of an entry of `/etc/portage/make.profile/parent` is resolved from the
  directories of the file of its kit, also if the kit is not in `profiles_repos`
  (in this case the file is used only for this purpose). The entries that are not under these
  directories (for example the entries written by the original `ego` tool, like
  `core-kit:funtoo/1.0/linux-gnu/flavor/core`) are resolved from the name of the
  parent directory, as the original tool does, and they are replaced on the
  first change of the same profile type.

## Python profile

Differently from the original `ego` tool, the python profile is no longer bound
to the branch of the `python-kit`: it's a profile entry that defines the python
version (or set of python targets) used by the system and it's managed with:

```
$> mark-devkit ego profile list python       # show the available python profiles
$> mark-devkit ego profile python mark       # set the python profile
$> mark-devkit ego profile get python        # print the current python profile
```

The python profile is resolved in this way:

* the available values are the directories under the path defined by the `python`
  key of the `profiles.mark.yaml` file of the main repository, in the `profiles`
  directory of the enabled kits. If the key is not defined, no python profiles
  are available and the current python entries are kept.

* the current value is read from the python entries of the
  `/etc/portage/make.profile/parent` file. If not present, it's used (in order):
  1. the option `python_profile` of `/etc/mark-ego.yml` (or `python_kit_profile`
     of the legacy `/etc/ego.conf`);
  2. the field `default_python_profile` of the `kit-info.json` file of the meta-repo;
  3. the default value `mark`.

  The option `python_profile` is used only when the `parent` file doesn't contain
  a python entry: to change the python profile of a system use
  `mark-devkit ego profile python <value>`.

* on `mark-devkit ego sync` and on every profile change, the
  `/etc/portage/make.profile/parent` file is updated with an entry for every
  enabled kit that provides the selected python profile, after the other profiles.
  For example, with `python: funtoo/kits/python-kit` and the profile `mark`:

```
core-kit:mark/arch/x86-64bit
core-kit:mark/arch/x86-64bit/subarch/generic_64
core-kit:mark/build/mark
core-kit:mark/flavor/core
core-kit:funtoo/kits/python-kit/mark
```

  If other enabled kits provide the same profile (for example
  `dev-kit/profiles/funtoo/kits/python-kit/mark`), an entry like
  `dev-kit:funtoo/kits/python-kit/mark` is added too. The python entries with a
  different path (for example after a change of the `python` key) are replaced
  with the entries of the new path.

* if no enabled kit provides the selected python profile, the current python
  entries are kept and a warning is printed.

To support multiple python releases, every python profile is a directory with a
complete Portage profile for a python version. A profile like `mark` could be an
alias of the default version, so the default version can be changed for all the
systems that use it without changing their `parent` file. The common settings
are defined outside the python directory, otherwise they are shown as python
profiles:

```
profiles/
├── funtoo/kits/python-kit/      # python key of profiles.mark.yaml
│   ├── mark/
│   │   └── parent               # ../python3.9: the default version
│   ├── python3.9/
│   │   ├── parent               # ../../python-common
│   │   ├── make.defaults        # PYTHON_TARGETS="python3_9" PYTHON_SINGLE_TARGET="python3_9"
│   │   └── package.mask/python  # >=dev-lang/python-3.10
│   └── python3.11/
│       ├── parent               # ../../python-common
│       ├── make.defaults        # PYTHON_TARGETS="python3_11" PYTHON_SINGLE_TARGET="python3_11"
│       └── package.mask/python  # >=dev-lang/python-3.12
└── funtoo/kits/python-common/   # the common settings
```

```
$> mark-devkit ego profile python python3.11  # use python 3.11 on this system
$> mark-devkit ego profile python mark        # follow the default version
```

The main repository (`main-repo` of Portage, the kit that provides the arch
profiles and the default repository of the profiles without a `repo:` prefix)
is defined by the option `main_repo` of `/etc/mark-ego.yml` (default `core-kit`)
and it is shown by `mark-devkit ego profile`.

## Differences from the original ego

`mark-devkit ego` keeps the same commands and files of the original Funtoo `ego`
tool where possible, so the two tools could be used on the same system during
the transition. These are the differences.

### Commands

| Original `ego` | `mark-devkit ego` | Notes |
|---|---|---|
| `ego sync [--kits\|--no-kits] [--meta\|--no-meta] [--config\|--no-config] [--dest]` | `ego sync` | Same flags. New flags: `--deep`, `--jobs`, `--quiet`, `--verbose`, `--show-summary`, `--write-summary-file`. |
| `ego sync --in-place` | `ego sync --no-meta --no-kits` | See below. |
| `ego kit status`, `ego kit show`, `ego kit list` | `ego kit status` (alias `show`), `ego kit list` | New subcommands: `enable`, `disable`, `profiles`, `add-extra-kit`, `remove-extra-kit`, `add-community-url`, `remove-community-url`. |
| - | `ego show-community` | The kits exposed by the communities. |
| `ego profile show`, `show-json`, `get`, `list`, `update`, `arch`, `build`, `subarch`, `flavor`, `mix-ins` | `ego profile ...` | Same subcommands. New profile type `python`. `ego profile show` shows also the enabled kit profiles. |
| `ego config get`, `ego config set` | - | The YAML configuration is edited manually or with the `ego kit` commands. `ego config migrate` converts `/etc/ego.conf` to `/etc/mark-ego.yml`. |
| `ego doc`, `ego query` | - | Not available. |
| `ego boot` | - | Implemented in `macaronictl` |

The option `--in-place` of the original `ego sync` doesn't download anything: it
moves the meta-repo and the kits on the configured branches with `git checkout`,
`git reset --hard` and `git clean -fd`, then it updates `repos.conf` and the
profiles. In `mark-devkit ego` the same update is done by
`ego sync --no-meta --no-kits`, that updates `repos.conf` and the profiles without
touching the repositories; `ego profile update` updates only the profiles. The
reset of the repositories is not needed because a kit is cloned again when its
branch changes.

### Configuration

* The configuration is `/etc/mark-ego.yml` (YAML). `/etc/ego.conf` is read only if
  `/etc/mark-ego.yml` doesn't exist and the commands that change the configuration
  work only with the YAML file (see `ego config migrate`).
* The `[kits]` section with `kit = skip` becomes `disabled_kits` and `kit = branch`
  becomes `kits_branches`.
* New options: `main_repo`, `extra_kits_path`, `enabled_kits`, `kit_profiles`,
  `extra_kits`, `communities_kits`. `python_kit_profile` becomes `python_profile`.
* The main repository is not fixed to `core-kit`: it's the `main_repo` option.
  The priority of a kit in `repos.conf` is `1` (`-500` for `nokit`) like the
  original tool, but it could be changed for the extra kits and in the meta-repo.

### Meta-repo metadata

* `kit-info.json` supports the fields `kit_extras`, `kit_profiles` and
  `default_python_profile`, ignored by the original tool.
* Every kit of the meta-repo (`kit_order` and `kit_extras`) is moved to the
  commit of `kit-sha1.json`: a branch without sha1 is not part of the release and
  it's an error. Only the kits of the user (`extra_kits`) could use the HEAD of
  their branch, when `commit_sha1` is not defined.
* The kit type `indy` (a kit synced to the HEAD of its branch) is not supported
  and the fields `type` and `stability` of `kit_settings` are ignored: Mark
  manages the stability with the branches. So there is no stability column in
  `ego kit status` and `ego kit list`, and no warning for deprecated or non-prime
  branches. `kit bump-release` still writes `"type": "auto"` and
  `"stability": {"<branch>": "prime"}` because the original tool needs them (for
  it a branch not in `stability` is missing).
* The field `default` of `kit_settings` is not supported: the default branch of a
  kit is the first branch of `release_defs`, otherwise the only branch of
  `kit-sha1.json`.

### Kits

* The kits of `kit_extras` are synced only if enabled by the user or by a kit
  profile. The original tool doesn't know them, so it doesn't sync them.
* `extra_kits` adds custom kits not available in the meta-repo, also from the
  lists of the communities (`communities_kits`).
* The repositories are synced with the same code of `kit clone` (go-git) and the
  owner of the files is restored after a sync executed as root, while the original
  tool runs `git` as the sync user.
* The kits could be synced in parallel (`sync_jobs` option or `ego sync --jobs`),
  while the original tool syncs one kit at a time. See
  [Parallel sync](#parallel-sync).

### Profiles

* The original tool reads the profiles from every kit of `repos.conf` with the
  `profiles.ego.desc` file. `mark-devkit ego` reads them only from the main
  repository and from the kits of the `profiles_repos` option.
* The directories of the profiles are read from `profiles.mark.yaml` instead of
  `profiles.ego.desc`, with free paths (see [Profiles](#profiles)).
* The type of the entries written by the original tool is resolved from the name
  of the parent directory, so these entries are recognized and replaced.
* The python profile is a profile type managed by `ego profile python`, not bound
  to the branch of `python-kit` (see [Python profile](#python-profile)).

### Using both tools on the same system

The two tools write the same files: `/etc/portage/repos.conf/ego-*` and
`/etc/portage/make.profile/parent`. To avoid conflicts until the original tool
is dismissed:

* the directories of `profiles.mark.yaml` must have the same name of their key
  (`mark/arch`, `mark/build`, `mark/flavor`, `mark/mix-ins`): the original tool
  resolves the type of the entries of `parent` from the name of the directory;
* the `python` key must be `funtoo/kits/python-kit`: on every update of `parent`
  the original tool removes only the entries under this path and adds its own
  entry, so with another path the system would have two python profiles;
* `python_kit_profile` of `/etc/ego.conf` must have the same python profile
  selected with `mark-devkit ego`, otherwise the original tool restores its value;
* the extra kits are not synced and not added in `repos.conf` by the original tool;
* the links `ego` and `epro` to `mark-devkit` (see
  [Use mark-devkit as ego](#use-mark-devkit-as-ego)) use the same paths of the
  original tool (`/usr/bin/ego`, `/usr/bin/epro`): they are used only after the
  removal of the original tool.

# Stages

The `stages` commands manage the stages (for example the stage3 tarballs) available
on S3 or on local directories: they remove the old versions and generate the JSON
catalog of the website (`site/static/meta/stage3.json` of macaroni-site). They are
used by the build of the stage3 after the upload of the tarballs.

The specfile defines the pattern of the files, the retention, the targets and the
catalog (see the example `contrib/stages/stage3-terragon.yml`):

```yaml
stages:
  pattern: '^stage3-(?P<arch>[^-]+-[^-]+)-(?P<subarch>.+?)-(?P<release>mark(?:-[0-9]+)?|next)\+(?P<flavor>[^+]+)(?:\+(?P<branch>.+))?-(?P<date>\d{4}-\d{2}-\d{2})\.tar\.xz$'
  group_by: [release, flavor, branch, arch, subarch]
  companions: [".md5", ".sha256", ".asc"]

retention:
  keep: 3
  min_age: 1h
  rules:
    - match: { branch: mark-experimental }
      keep: 1

targets:
  - name: cdn
    type: s3
    prefix: terragon/
  - name: local
    type: dir
    path: /srv/stages/terragon

catalog:
  targets: [cdn]
  base_url: https://<public-url>/mark-stages-terragon
  keep: 1
  exclude:
    - { release: next }
```

* The fields of a stage are read from the **name of the file** with the named groups
  of `pattern` (the group `date`, `YYYY-MM-DD`, is mandatory): the files could be in
  directories with the date or directly under the prefix/path of the target.
  The example allows `-` and `+` in the subarch and recognizes `mark`, numbered
  releases such as `mark-31`, and `next` as release names.
* The files are listed recursively (`recursive: false` lists only the first level).
  A missing directory or an empty prefix is not an error.
* The stages with the same values of `group_by` are versions of the same stage,
  sorted by date. For every group the latest `keep` versions are kept (or the value
  of the first rule of `rules` matched) and the others are removed with their
  `companions` (`<file><suffix>`, for example `.md5`). With a local directory the
  empty parent directories are removed too.
* The files more recent than `min_age` (default `1h`) and the files not recognized
  by the pattern are never removed. A stage with the same name of a more recent
  stage in another directory is a duplicate and it's removed.
* The S3 credentials are read from the flags `--minio-*` or from the environment
  variables `MINIO_URL`, `MINIO_BUCKET`, `MINIO_ID`, `MINIO_SECRET`, `MINIO_REGION`.
  The bucket could be defined also in the target.

```
$> mark-devkit stages prune --specfile stage3-terragon.yml --dry-run  # show the files to remove
$> mark-devkit stages prune --specfile stage3-terragon.yml            # remove the old versions
$> mark-devkit stages prune --specfile stage3-terragon.yml --target local -q
$> mark-devkit stages catalog --specfile stage3-terragon.yml --to site/static/meta/stage3.json
```

List the target names to include in a single catalog under `catalog.targets`,
for example `targets: [cdn, archives]` when both targets are defined.
Existing specs can still use `catalog.target` for one target.
The catalog contains the latest `catalog.keep` versions of each included group
in each target. All targets share `catalog.base_url`. The URL uses the full
object key for S3, or the path relative to the target directory for `dir`.
The catalog entries include `filename`, `url` (`<base_url>/<key>`), `date`, `arch`,
`subarch`, `release` (`<branch>` or `<release>`), `labels`, `size` and, if the
companion is available, `md5_url` (`.md5`) and `checksum_url` (`.sha256`). The file is
written only if the content is changed.
`labels` lists the `+`-separated segments between the filename's `release` and
`date` groups. For example, `mark+terragon+mark-xl-2026-11-28` yields
`["terragon", "mark-xl"]`. Entries without labels use an empty array.

# Autogen

The `autogen` command is used by M.A.R.K. workflow to autogen new ebuilds in a similar way at
metatools before but with a better integration for our CD/CI chain and for a CDN / Object Store
integration.

These the major differences:

* it doesn't follow a monolitic process on autogen ebuilds. It permits defined different YAML
  files with a specific target Kit. The defined YAML could be elaborated in parallel on different
  distributed nodes.

* it doesn't need a specific path for the YAML files that could be called with different names.

* it manages the autogen process like a step to use together with the process defined in the
  `kit merge` command. In particular, it generates the defined ebuilds in a source directoty
  that is later merged to the target kit as direct commit or as PR but as additional version
  to existing version. It doesn't replace the existing version.

* the *generator* component doesn't defined a complete process that describe the full
  generation process, but it used to define the searching data step about availables versions
  of a specific package and later describe how define artefacts to use after the core logic
  (transforms, selector) is been executed. This permits to implement easily new generator and
  to use existing core software for common operations (fetching, hashing, sync, etc).

* it permits to use different render engines:

  - `helm`: golang engine used by K8S and based on sprig
  - `pongo2`: golang engine that uses a django/jinja similar syntax
  - `j2cli`: python jinja2 engine that uses the `j2cli` tool and that permits to define custom
     macro to use on template.

* it uses a `flat` distfiles paradigm to store tarballs. It uses the feature available
  in the `distfiles-sync` command too, to deploy to a specific directory or to a specific S3
  Object Storage like Minio, Ceph, etc.

* inside the specfile used to define the package to autogen it permits to use Helm engine too
  for specific fields in order to render the string based on the metadata retrieved.
  These fields are:
    - *asset name*: The asset name is the name used as target distfiles.
    - *asset url*: used on *builtin-noop* generator to defined the url of the artefact
    - *asset prefix*: used on *builtin-dirlisting* generator to define the prefix path to use
      on download the tarball of the package.
    - *tarball*: used to override the name of the distfiles file when there aren't assets.

The `autogen` command needs at least two specific flags: `--specfile <file>` to pass the name
of the file with YAML specs of the packages to autogen, `--kitfile <file>` used to retrieve
the metadata of the target kit.

## Generators

| Generator | Source |
|---|---|
| [`builtin-github`](#builtin-github) | GitHub releases and tags |
| [`builtin-forgejo`](#builtin-forgejo) | Forgejo and Gitea releases and tags |
| [`builtin-gitlab`](#builtin-gitlab) | GitLab releases and tags |
| [`builtin-dirlisting`](#builtin-dirlisting) | Download links in an HTML index |
| [`builtin-noop`](#builtin-noop) | Versions and downloads specified in YAML |
| [`builtin-pypi`](#builtin-pypi) | PyPI releases and package metadata |
| [`builtin-json`](#builtin-json) | A JSON endpoint queried with JSONPath |
| [`builtin-rss`](#builtin-rss) | RSS, Atom, and SourceForge RDF feeds |
| [`custom`](#custom) | An executable that reads and writes YAML |

### `builtin-github`

Set `github.user` to the repository owner and `github.repo` to the repository
name. Each defaults to the package name when omitted. Set `github.query` to
`releases` (the default) or `tags`. The optional `github.match` regular
expression filters the results. Release queries skip drafts and prereleases
by default. Set `github.experimental: true` to include them, or
`github.ignore_tags: true` to process releases without looking up their tags.

The generator normally uses a source archive. For a release attachment, use
an asset with a `matcher` for the upstream filename and a `name` for the
local distfile. An asset with an explicit `url` also works with a tag query.

```yaml
mark-devkit:
  generator: builtin-github
  defaults:
    category: dev-util
    github:
      user: macaroni-os
      repo: mark-devkit
      query: releases
  packages:
    - mark-devkit-bin:
        assets:
          - name: 'mark-devkit-v{{ .Values.version }}-linux-amd64'
            matcher: '^mark-devkit-.*-linux-amd64$'
            use: amd64
```

See the [GitHub example spec](contrib/autogen/github_example.yml) for multiple architectures.

### `builtin-forgejo`

Set `generator_opts.host` to the base URL of the Forgejo or Gitea instance.
The `forgejo` block takes `user`, `repo`, `query` (`releases` by default, or
`tags`), and an optional `match` regular expression. The owner and repository
each default to the package name. Release queries support `experimental`
and `ignore_tags`. An asset `matcher` selects a release attachment by name.

```yaml
calamares:
  generator: builtin-forgejo
  generator_opts:
    host: https://codeberg.org
  defaults:
    category: app-admin
    forgejo:
      user: Calamares
      query: releases
  packages:
    - calamares:
        transform:
          - kind: string
            match: 'Calamares '
            replace: ''
```

See the [Forgejo example spec](contrib/autogen/forgejo_example.yml).

### `builtin-gitlab`

Set `generator_opts.host` to the base URL of the GitLab instance. The
generator constructs the API path with `generator_opts.api_version`, which
defaults to `"4"`. In the `gitlab` block, `user` is the project namespace
and `repo` is the project name. Each defaults to the package name. The
default `query` is `releases`. Use `tags` for a tag query or `match` to filter
results with a regular expression. An asset `matcher` selects a named release
link that provides a direct download URL.

```yaml
gnome:
  generator: builtin-gitlab
  generator_opts:
    host: https://gitlab.gnome.org
  defaults:
    category: dev-util
    gitlab:
      user: GNOME
      query: releases
  packages:
    - calls: {}
```

See the [GitLab example spec](contrib/autogen/gitlab_example.yml).

### `builtin-dirlisting`

Set `dir.url` to an HTTP or HTTPS index and `dir.matcher` to a Go regular
expression for the link's `href`. The optional `dir.exclude` is another
regular expression applied to the same value. The generator passes the
basename of each matching link to version selection, so use `transform`
to extract a version from filenames. It uses the selected link as the
download when no explicit `assets` are defined. Set `dir.ignore_artefacts` to
`true` to skip that automatic artifact.

```yaml
xorg:
  generator: builtin-dirlisting
  defaults:
    category: x11-libs
    dir:
      url: https://www.x.org/releases/individual/lib/
  packages:
    - libX11:
        dir:
          matcher: 'libX11-[0-9]+(?:\.[0-9]+)+\.tar\.xz$'
        transform:
          - kind: string
            match: 'libX11-'
            replace: ''
          - kind: string
            match: '.tar.xz'
            replace: ''
```

See the [X.Org directory listing example](contrib/autogen/dirlisting_example2.yml).

### `builtin-noop`

Supply candidate versions in `vars.versions` as a list of strings. The
generator performs no upstream version lookup, which makes it suitable
for pinned releases and snapshots. Define downloads with `assets` using
a full `url` or a `prefix` plus `name`. Download URLs and names can use the
selected version and custom variables in templates.

```yaml
xorg:
  generator: builtin-noop
  defaults:
    category: x11-libs
  packages:
    - libX11:
        vars:
          versions: ["1.8.1"]
        assets:
          - name: 'libX11-{{ .Values.version }}.tar.xz'
            prefix: https://www.x.org/releases/individual/lib/
```

See the [static version and snapshot examples](contrib/autogen/noop_example.yml).

### `builtin-pypi`

The PyPI JSON API supplies versions, metadata, and downloadable files.
The project name defaults to the package name. Override it with
`pypi_name` when the names differ. By default, the generator takes the first
source distribution (`sdist`) of the selected release and uses its digests.
Use `assets` with `matcher` and `name` to select another file, such as a wheel.

`python_compat` supplies the Python compatibility used for version discovery
and for the template. A nonempty `python_requires_ignore` skips the
`Requires-Python` filter. Use `pydeps` and `pydeps_ignore` to customize the
generated dependencies.

```yaml
python-modules:
  generator: builtin-pypi
  defaults:
    category: dev-python
  packages:
    - propcache:
        python_compat: 'python3+'
        pydeps:
          'py:all:tool':
            - setuptools
```

See the [PyPI example spec](contrib/autogen/pypi_example.yml) for dependency
overrides and a template.

### `builtin-json`

Set `json.url` to the endpoint and `json.version_filter` to a JSONPath that
returns version strings or an object whose keys are versions. `json.method`
defaults to `GET`, `json.params` supplies query parameters, and `json.exclude`
filters versions with a regular expression.

`json.src_uri_filter` is an optional JSONPath rendered with the selected
version. The first matching string becomes the download URL. Use
`json.map_filter_vars` to expose the first JSONPath result for each named
template variable. Explicit `assets` can also define downloads.

This example expects a response with a `releases` array of objects containing
`version` and `url`.

```yaml
example-tool:
  generator: builtin-json
  defaults:
    category: net-misc
  packages:
    - example-tool:
        json:
          url: https://api.example.org/releases
          params:
            channel: stable
          version_filter: '$.releases[*].version'
          src_uri_filter: '$.releases[?(@.version == "{{ .Values.original_version }}")].url'
```

See the [JSON example spec](contrib/autogen/json_example.yml) for version filtering.

### `builtin-rss`

`builtin-rss` reads RSS 2.0, Atom, and SourceForge RDF feeds. It extracts
versions from entry titles and uses the associated download URLs as source
artifacts. Entries from all reachable feeds are combined, and duplicate
download URLs are removed for each version.

```yaml
example-tool:
  generator: builtin-rss
  defaults:
    category: net-misc
  packages:
    - example-tool:
        rss:
          url: 'https://sourceforge.net/projects/example-tool/rss?path=/releases'
          mirrors:
            - https://mirror.example.org/example-tool/releases.xml
          matcher: 'example-tool-(?P<version>\d+(?:\.\d+)+)\.tar\.(?:xz|gz)$'
```

| `rss` field | Description |
|---|---|
| `url` | Required primary feed URL. Include any query parameters needed to select the release directory. |
| `matcher` | Required Go regular expression matched against the full entry title. The first capture group supplies the upstream version. |
| `mirrors` | Optional list of additional feed URLs. The generator attempts each of them even when the primary feed succeeds. |
| `artifact_pattern` | Go regular expression matched against the basename of the title. The default accepts `.tar.xz`, `.tar.gz`, `.tar.bz2`, and `.tar.zst`, ignoring case. A custom pattern replaces that default. |
| `exclude`, `exclude_patterns` | Lists of Go regular expressions matched against the full entry title, including any path. The lists are combined. A nonempty combined list replaces the built-in exclusions. |
| `enable_default_excludes` | Defaults to `true`. Set it to `false` to skip the built-in exclusions for names such as Windows or Linux binaries, snapshots, release candidates, and signatures. Explicit exclusions still apply. |
| `ignore_artefacts` | Set to `true` to skip automatic artifact generation. Explicit package-level `assets` are still processed. |

`rss.url`, `rss.matcher`, and the URLs in `rss.mirrors` support templates with
package `vars` and `pn`. Use the shared `transform`, `exclude`, and `selector`
options for version policy. To pin an upstream version, set `vars.version` to
the exact captured value.

By default, all matching artifacts for the selected version are used. With
explicit `assets`, use `matcher` to select the first matching feed artifact by
filename, `name` alone to select an exact filename, or `url` or `prefix` plus
`name` to specify a download directly. A static package can omit `rss` by
providing explicit download assets and a fixed `vars.version`.

See the [RSS example spec](contrib/autogen/rss_example.yml) for package-level
filters and shared version rules.

### `custom`

Set `generator_opts.script` to an executable. Relative script paths are
resolved against the directory containing the spec. The executable receives
three arguments: the mode, the path to the input YAML, and the path where it
must write the output YAML.

In `process` mode, the input contains the package `name`, `atom`, and `vars`.
Return candidate versions in `vars.versions` as a list of strings. The
generator also accepts `artefacts` with `name` and `url` in the output.
After version selection, `set-version` receives the chosen version in
`vars.version` and can supply version-specific values and downloads. Set
`generator_opts.enable_set_version` to `"false"` when the script only needs
to implement `process`.

```yaml
xorg:
  generator: custom
  generator_opts:
    script: ./custom_example.sh
    enable_set_version: "false"
  defaults:
    category: x11-libs
  packages:
    - libX11: {}
```

The [custom example spec](contrib/autogen/custom_example.yml) includes both
modes, with a [process-only script](contrib/autogen/custom_example.sh) and a
[two-phase script](contrib/autogen/custom_example2.sh).

## Extensions

In order to manage special packages where it's needed to add additional tarballs,
for example with Golang vendor dependencies it's possible to use the *extensions*.
The availables *extensions* at the moment are:

* `custom`: this extension permits to run external script (Bash, Python, etc.)
  and generate additional tarballs for the generated package.

* `golang`: this extention like before in metatools generates the Golang vendor
  bundle tarballs to use with packages without *vendor* directory.

* `rust`: this extension generates the Rust crates bundle tarballs.

* `git-submodules`: this extension generates the bundle tarballs with the
  files of the git submodules used in the upstream project.

## Definitions

In the *autogen* language every block of YAML is called *definition* and is managed
by a map that has as values the following informations:

* `generator`: the name of the generator to use.
* `template`: the name of the template engine to use: *helm*, *pongo2*, *j2cli*.
* `defaults`: the defaults section permits to define attributes to apply to all
  packages to autogen for the specific *definition*.
* `packages`: the list of the packages to autogen as a map where the key is the name
  of the package and the values are the configuration options with custom options based
  on the used generator.
* `transform`: as a value of a specific atom, it permits to define multiple transform
  rules (at the moment only of kind *string*) to clean the existing version from data
  not usable for version string parsing.
* `selector`: as a value of a specific atom, it permits to define condition (in and)
  about the version to select.

Example:

```yaml
macaroni:
  generator: builtin-github
  template:
    engine: helm

  defaults:
    category: dev-util
    github:
      user: macaroni-os
      query: releases
  packages:
    - mark-devkit:
        template: templates/mark-devkit-custom.tmpl
```

By default if the `template` attribute is not defined the tools search in the
directory of the specfiles following the convention: `templates/<aton-name>.tmpl`.

```
$> mark-devkit autogen --help
Executes Autogen elaboration.

Usage:
   autogen [flags]

Aliases:
  autogen, a

Flags:
      --backend string             Set the fetcher backend to use: dir|s3. (default "dir")
      --concurrency int            Define the elaboration concurrency. (default 3)
      --deep int                   Define the limit of commits to fetch. (default 5)
      --download-dir string        Override the default ${workdir}/downloads directory.
      --github-user string         Override the default Github user used for PR.
  -h, --help                       help for autogen
      --keep-workdir               Avoid to remove the working directory.
  -k, --kitfile string             The YAML with the target kit definition.
      --minio-bucket string        Set minio bucket to use or set env MINIO_BUCKET.
      --minio-endpoint string      Set minio endpoint to use or set env MINIO_URL.
      --minio-keyid string         Set minio Access Key to use or set env MINIO_ID.
      --minio-prefix string        Set the prefix path to use or set env MINIO_PREFIX. Note: The path is without initial /.
      --minio-region string        Optionally define the minio region.
      --minio-secret string        Set minio Access Key to use or set env MINIO_SECRET.
      --pr                         Push commit over specific branch and as Pull Request.
      --push                       Push commits to origin.
      --show-values                For debug purpose print generated values for any elaborated package in YAML format.
      --signature-email string     Specify the email of the user for the commits.
      --signature-name string      Specify the name of the user for the commits.
      --skip-merge                 Just generate the ebuild without merge to target kit. To use with --keep-workdir.
      --skip-pull-sources          Skip pull of sources repositories.
      --skip-reposcan-generation   Skip reposcan files generation.
      --specfile string            The specfile with the rules of the packages to autogen.
      --sync                       Sync artefacts to S3 backend server. (default true)
      --to string                  Override default work directory. (default "workdir")
      --verbose                    Show additional informations.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.
```

# Autogen Thin a.k.a. `doit`

To help developers and contributors this command permits to execute a subset of the
steps of the `autogen` command. In particular, it used to generates locally the new ebuilds
without the other steps (merging, sync, etc.).

```
$> mark-devkit doit --help
Executes minimal Autogen elaboration for testing purpose.

Usage:
   autogen-thin [flags]

Aliases:
  autogen-thin, doit

Flags:
      --concurrency int       Define the elaboration concurrency. (default 3)
      --deep int              Define the limit of commits to fetch. (default 5)
      --download-dir string   Override the default ${workdir}/downloads directory.
  -h, --help                  help for autogen-thin
  -k, --kitfile string        The YAML with the target kit definition.
      --show-values           For debug purpose print generated values for any elaborated package in YAML format.
      --specfile string       The specfile with the rules of the packages to autogen.
      --to string             Override default work directory. (default "workdir")
      --verbose               Show additional informations.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.
```

Considering the following examples of spec file:

```yaml
# file myspec.yml
x11libs:
  generator: builtin-noop
  template:
    engine: helm

  defaults:
    category: x11-libs
  packages:
    - libX11:
        vars:
          desc: "X.Org X11 library"
          versions:
            - "1.8.1"

        assets:
          - name: "libX11-{{ .Values.version}}.tar.xz"
            prefix: https://www.x.org/releases/individual/lib/

    - libX11:
        vars:
          desc: "X.Org X11 library"
          versions:
            - "1.7.0"

        assets:
          - name: "libX11-{{ .Values.version}}.tar.bz2"
            prefix: https://www.x.org/releases/individual/lib/

    - metatools:
        category: sys-apps
        vars:
          github_user: macaroni-os
          github_repo: funtoo-metatools
          homepage: https://github.com/macaroni-os/funtoo-metatools
          license: Apache-2.0
          desc: "M.A.R.K. metatools -- autogeneration framework."
          versions:
            - 1.3.8_pre20240818
          snapshot: 3ca77d7dac6b9256e161d0bce47c7f7eb85e6e96

        assets:
          - name: "{{ .Values.pn }}-{{ .Values.version }}-{{ substr 0 7 .Values.snapshot }}.zip"
            url: "https://github.com/{{ .Values.github_user }}/{{ .Values.github_repo }}/archive/{{ .Values.snapshot }}.zip"
```

and the following kit file:

```yaml
# cat merge.kit.d/test.yml
sources:
# We need this to inherit the eclass used for kit cache JSON generation
- name: "core-kit"
  url: "https://github.com/macaroni-os/core-kit"
  branch: "mark-testing"

target:
  name: test-kit
  url: "https://github.com/macaroni-os/test-kit"
  branch: mark-labs

  fixups:
    include:
      - file: ../../LICENSE
        to: LICENSE

      - file: ../../.github/FUNDING.yml
        to: .github/FUNDING.yml

  atoms_defaults:
    max_versions: 2

  atoms:

    - pkg: sys-apps/metatools
    - pkg: x11-libs/libX11
```

The command:

```bash
$> mark-devkit doit --specfile myspec.yml --kitfile merge.kit.d/test.yml --show-values
😷 Loading specfile contrib/autogen/noop_example.yml
🏰 Work directory:	workdir
🚀 Target Kit:		mark-kit
🏭 [x11libs] Processing definition ...
🏭 [x11libs] Processing atom libX11...
🍕 [libX11] For package x11-libs/libX11 selected version 1.8.1
👀 [libX11] Values:
category: x11-libs
desc: X.Org X11 library
original_version: 1.8.1
pn: libX11
version: 1.8.1
versions:
    - 1.8.1

🏭 [x11libs] Processing atom libX11...
🍕 [libX11] For package x11-libs/libX11 selected version 1.7.0
👀 [libX11] Values:
category: x11-libs
desc: X.Org X11 library
original_version: 1.7.0
pn: libX11
version: 1.7.0
versions:
    - 1.7.0

🏭 [x11libs] Processing atom metatools...
🍕 [metatools] For package sys-apps/metatools selected version 1.3.8_pre20240818
👀 [metatools] Values:
category: sys-apps
desc: M.A.R.K. metatools -- autogeneration framework.
github_repo: funtoo-metatools
github_user: macaroni-os
homepage: https://github.com/macaroni-os/funtoo-metatools
license: Apache-2.0
original_version: 1.3.8_pre20240818
pn: metatools
snapshot: 3ca77d7dac6b9256e161d0bce47c7f7eb85e6e96
version: 1.3.8_pre20240818
versions:
    - 1.3.8_pre20240818

🎉 All done
```

This command generates under the *workdir* (managed by the `--to` flag) the following files:

```
$> tree workdir/
workdir/
├── downloads
│   ├── libX11-1.7.0.tar.bz2
│   ├── libX11-1.8.1.tar.xz
│   └── metatools-1.3.8_pre20240818-3ca77d7.zip
└── sources
    └── mark-kit
        ├── sys-apps
        │   └── metatools
        │       ├── Manifest
        │       └── metatools-1.3.8_pre20240818.ebuild
        └── x11-libs
            └── libX11
                ├── Manifest
                ├── libX11-1.7.0.ebuild
                └── libX11-1.8.1.ebuild

7 directories, 8 files
```

Under `downloads` the tarballs of the artefacts elaborated and under `sources` the directory
of the target kit with the new ebuilds.

The flag `--show-values` is a good debugging tool to show what versions are been retrieved
and later elaborated.

# Metro run

The `metro run` command replaces the Funtoo *metro* tool and builds stage tarballs and live ISO images.

```
$> mark-devkit metro run --help
Run one or more job.

Usage:
   metro run [flags]

Aliases:
  run, r, j

Flags:
      --box-config string       Anise configuration file with the box options (native and buildah backends). Override the options of chroot_box of the job.
      --chroot-backend string   Backend used to run the chroot hooks: fchroot|native|buildah. Override chroot_box.backend of the job. If both are empty fchroot is used.
      --cleanup                 Cleanup rootfs directory. (default true)
      --cpu string              Specify specific CPU type for QEMU to use
      --fchroot-debug           Enable debug on fchroot.
  -h, --help                    help for run
      --job string              The job to diagnose.
      --option stringArray      Add runtime options for the job.
      --quiet                   Avoid to see the hooks command output.
      --skip-hooks-phase        Skip hooks executions. For development only.
      --skip-packer-phase       Skip packer phase.
      --skip-source-phase       Skip source phase.
      --specfile string         The specfiles of the jobs.

Global Flags:
  -c, --config string   MARK Devkit configuration file
  -d, --debug           Enable debug output.
```

See [mark-stages](https://github.com/macaroni-os/mark-stages) repository for the documentation.

## Chroot backends

The `inner-chroot` and `outer-chroot` hooks are executed with the backend defined by
`chroot_box.backend` of the job:

* **`fchroot`** (default): it uses the external tool `fchroot`.
* **`native`**: it uses `anise box exec --backend native`. The mounts are done in a private mount
  namespace and are always removed at the end of the command.
* **`buildah`**: it uses `anise box exec --backend buildah`. It needs `buildah` too and by default
  the commands run with reduced capabilities.

The `native` and `buildah` backends require an `anise` release with the `--backend` option on `anise box exec`.
Their options could be defined in two ways. Through an anise configuration file with the `box` section, where
the path is relative to the directory of the specfile and supports the templates:

```yaml
jobs:
- name: job1
  chroot_box:
    backend: native
    config: ./anise-box.yaml
```

or directly in the job, with the options of the `box` section of anise:

```yaml
jobs:
- name: job1
  chroot_box:
    backend: native
    native_opts:
      # CPU model used by QEMU
      cpu: cortex-a72
      # nobind: false
    buildah_opts:
      # oci|rootless|chroot
      isolation: chroot
      args:
        - "--cap-add=all"
```

If both are present, every inline option replaces the same option of the file. Without options anise uses its
default configuration file.

The mounts are defined by `chroot_binds` (of the job and of the hook) with all the backends. The same source
could be mounted on multiple targets and a bind of the hook replaces the bind of the job with the same target.
For this reason `native_opts.mounts` isn't accepted in the job. With the `native` backend the `mounts` of the anise
configuration file are mounted too, but before `chroot_binds`, that wins if the target is the same.

The flag `--chroot-backend` overrides the backend of the job and `--box-config` replaces both `config` and the
inline options.

With these backends:

* the variables of the host aren't passed to the hooks, only the options and the `environments` of the job.
  They are visible in the arguments of the `anise` process: don't use them for secrets.
* a hook without `entrypoint` is executed with `/bin/bash -c`.
* `--cpu` and `--fchroot-debug` aren't available.

The backend isn't used by the finalizers of the `anise` source: they follow the file defined in `anise_config`.

## Live ISO images

Set the job output to the final ISO file:

```yaml
output:
  type: iso
  dir: ./output
  name: phoenix.iso
```

During the packer phase, Metro runs `outer-create-iso` hooks on the host in declaration order.
Use `MARKDEVKIT_ISOWORK` for temporary boot files and write the image to `MARKDEVKIT_ISOFILE`.
After the hooks succeed, An `outer-post-output` hook can then generate its checksum.

An `inner-chroot` hook uses `workspacedir/rootfs` by default. Set `chroot_dir` on the hook
to select another prepared directory relative to `workspacedir`. For example, the Vipnix
job uses `chroot_dir: rootfs/stage3` to run Portage inside the extracted stage3.

**Build permissions.** Run the build as root on a Linux host or in a container that permits
chroot, filesystem mounts and bind mounts. UID 0 inside an unprivileged container can still
receive `Failed mounting proc on rootfs: operation not permitted` when Anise runs package
finalizers. If that happens, the job stops before ISO generation.

The examples include `phoenix-geniso` (Anise with Syslinux and systemd-boot), `vipnix`
(Portage with GRUB), and `phoenix-grub` (Anise with the Vipnix GRUB workflow).
To build the Anise/GRUB example from the repository root:

```sh
cd contrib/iso
mark-devkit metro run --specfile metro.yaml --job phoenix-geniso
mark-devkit metro run --specfile metro.yaml --job vipnix
mark-devkit metro run --specfile metro.yaml --job phoenix-grub

```

The ISO and its SHA-256 checksum are written to `contrib/iso/output/`. See the
[Metro job definitions](contrib/iso/metro.yaml) for the complete recipes.

