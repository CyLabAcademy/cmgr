# Challenge Specification

- Namespace: cmgr/examples
- Type: custom
- Category: example
- Points: 1
- Difficulty: easy

## Metadata

`Difficulty` is optional and is one of `easy`, `medium` or `hard`,
case-insensitive; any other value fails the load. A challenge that leaves it out reports no
difficulty, and front-ends keep whatever they already hold for it.

## Body Content

`Description`, `Details`, and `Hints` are emitted as GitHub Flavored
Markdown for the frontend to render. The source may freely mix Markdown
syntax and raw HTML; any author-written raw HTML elements are converted
in place to their Markdown equivalents before the field is stored, so
`<code>`, `<a>`, `<em>`, `<strong>`, `<del>`, `<ul>`/`<ol>`/`<li>`,
`<table>`, `<pre>`, `<hr>`, etc. are normalized to Markdown. Author-written
attributes beyond what Markdown can express (`download`, `target`,
`onclick`, `class`, `style`, etc.) are stripped during conversion, while
the element itself is still normalized to Markdown where possible — only
`href`/`title` on links and `src`/`alt`/`title` on images are retained.
Tags with no Markdown equivalent (e.g. `<script>`, `<iframe>`, `<style>`)
are dropped entirely. Markdown content outside of HTML tags is preserved
verbatim — no escaping, no entity encoding, no emphasis-delimiter
substitution — which means content like LaTeX (`$x_1$`, `$$\sum a_i$$`)
and templated placeholders pass through untouched. The only whitespace
normalization applied is an outer trim on each stored field; in the
`Hints` section, continuation lines are additionally de-indented so the
hint body isn't read as an indented code block.

The exception is the templated shortcuts (`{{url_for(...)}}`,
`{{link(...)}}`, `{{link_as(...)}}`) described below: those expand to raw
`<a>` HTML with `download` / `target='_blank'` after the Markdown
conversion has run, since Markdown link syntax can't express those
attributes. Authors cannot reproduce the same effect by writing
`<a download>` directly — the conversion step will strip the attribute.

`<h2>` tags are technically possible via html (the markdown version on the
other hand will cause a structural collision for `problem.md`), but should
be avoided due to frontend-styling constraints.

Line breaks follow standard Markdown rules.

## Description

This portion of the challenge description is displayed to users regardless of whether an instance of the challenge is currently running. It may include static text, as well as the following templates:

- `{{url_for("file", "display text")}}` (link to an artifact file published in a build)
- `{{lookup("key")}}` ("key" must have been published in `metadata.json` when creating a build)

## Details

This portion of the challenge description is displayed to users when an instance of a challenge is
running. It may include any content permitted in the "Description" section, as well as the following
instance-specific templates:

- `{{http_base("port_name")}}` (URL prefix for HTTP requests to the named port)
- `{{server("port_name")}}` (hostname which hosts for connecting to the
associated port for the challenge)
- `{{port("port_name")}}` (The specific port number competitors will see which
may not be the same number as exposed by Docker if the front-end is proxying
connections.)
- `{{link("port_name", "/url/in/challenge")}}` (convenience wrapper for generating an HTML link)
- `{{link_as("port_name", "/url/in/challenge", "display text")}}` (convenience
wrapper for generating an HTML link with text different from the URL)

**Note:** As a convenience, `port_name` can be omitted any time the challenge only
publishes a single port to competitors.  For templates that only take
`port_name` as an argument, the parentheses should be omitted when using this
convenience.  The template strings exposed to front-ends will always be
normalized to include `port_name` and have replaced `link` and `linkAs` with
an HTML href tag that uses `http_base`.

## Hints

- A list of hints for the end user.
- The hints are all templatable.
- Whether there is a cost for displaying them is up to the front-end system

Each line starting with `-` at column 0 is parsed as the start of a new
hint, so a Markdown `- item` list cannot appear inside the body of a
single hint. If you need an unordered list, write it as `<ul><li>item</li></ul>`
(which is normalized to a Markdown list in the stored hint).

## Tags

- example
- markdown

## Attributes

- Organization: ACI
- Created: 2020-06-24

## Challenge Options

This optional section can be used to apply additional restrictions to instances of this challenge
via a ```` ```yaml```` fenced code block. The available options are listed below, along with an
example.

For [multi-container](./custom/README.md) challenges, by default any specified options apply to all
containers. However, it is possible to specify separate options for each host (build stage) via an
`overrides:` key, as seen in [this example](./multi/problem.md). Note that when an override is
specified, it serves as a fully distinct set of challenge options for that container and will not be
merged with any specified top-level options.

Container options are never applied to the ["builder"](./custom/README.md) stage or to solver
containers.

- The `init` option runs an init process as PID 1 inside the container. This can be useful if your
  challenge process forks, and will ensure that zombie processes are reaped. This is equivalent to
  passing the [`--init`](https://docs.docker.com/engine/reference/run/#specify-an-init-process) flag
  to `docker run`. Specify a boolean value, as shown in the example below. Defaults to `false`.

- The `cpus` option specifies a maximum number of CPU cores that a container can utilize at full
  capacity. This may be useful in order to prevent computationally-heavy challenge instances from
  dominating the host. This is equivalent to passing the
  [`--cpus`](https://docs.docker.com/engine/reference/run/#cpu-period-constraint) option to `docker
  run`. Specify a floating-point value, as shown in the example below. Unset by default.

- The `memory` option specifies the maximum amount of memory available to a container. Attempting to
  exceed this limit at runtime may cause the container to restart, depending on how the challenge
  process handles allocation failures. This is useful in order to put an upper bound on the memory
  available to each challenge instance, preventing memory leaks from crashing the Docker host. This
  is equivalent to passing the
  [`--memory`](https://docs.docker.com/engine/reference/run/#user-memory-constraints) option to
  `docker run`. Specify an integer value with unit, as shown in the example below. Unset by default.

- The `ulimits` option can be used to specify various [resource
  limits](https://access.redhat.com/solutions/61334) inside the container. Note that the `nproc`
  ulimit is not supported, for reasons described
  [here](https://docs.docker.com/engine/reference/commandline/run/#for-nproc-usage) (use the
  `pidslimit` option instead). This is equivalent to passing
  [`--ulimit`](https://docs.docker.com/engine/reference/commandline/run/#set-ulimits-in-container---ulimit)
  options to `docker run`. Specify a list of limit names and limits, as shown in the example below.
  Unset by default.

- The `pidslimit` option specifies the maximum number of simultaneous processes inside the
  container. This is useful in order to prevent forkbombs from crashing the Docker host. This is
  equivalent to passing the
  [`--pids-limit`](https://docs.docker.com/engine/reference/commandline/run/) option to `docker
  run`. Specify an integer value, as shown in the example below. Unset by default.

- The `readonlyrootfs` option can be used to mount the container's root filesystem as read-only. If
  your challenge does not need to write to disk outside of `/dev/shm`, this is an easy way to
  improve the security of your challenge containers. This is equivalent to passing the
  [`--read-only`](https://docs.docker.com/engine/reference/commandline/run/) flag to `docker run`.
  Specify a boolean value, as shown in the example below. Defaults to `false`.

- The `droppedcaps` option can be used to drop additional Linux capabilities inside the container
  beyond Docker's
  [defaults](https://docs.docker.com/engine/reference/run/#runtime-privilege-and-linux-capabilities).
  This is equivalent to passing
  [`--cap-drop`](https://docs.docker.com/engine/reference/run/#runtime-privilege-and-linux-capabilities)
  options to `docker run`. Specify a list of uppercase capability names, as shown in the example
  below. Unset by default.

- The `nonewprivileges` option can be used to
  [prevent](https://www.kernel.org/doc/html/latest/userspace-api/no_new_privs.html) processes inside
  the container from gaining additional privileges via `execve()` calls (by exploiting setuid
  binaries, etc). This is equivalent to passing the
  [`--security-opt="no-new-privileges=true"`](https://docs.docker.com/engine/reference/run/#security-configuration)
  option to `docker run`. Specify a boolean value, as shown in the example below. Defaults to
  `false`.

- The `diskquota` option can be used to limit the maximum size of the container's writable layer.
  This is equivalent to passing the [`--storage-opt
  size`](https://docs.docker.com/engine/reference/commandline/run/#set-storage-driver-options-per-container)
  option to `docker run`.

  Note that this option is **only supported** when using the `overlay2` Docker storage driver and
  [pquota-enabled](https://access.redhat.com/documentation/en-us/red_hat_enterprise_linux/7/html/storage_administration_guide/xfsquota)
  XFS backing storage (see this [Docker Engine PR](https://github.com/moby/moby/pull/24771) for more
  details.) If these requirements are not met, container creation will fail at runtime.

  To help prevent this issue, the `diskquota` option only takes effect if the
  `CMGR_ENABLE_DISK_QUOTAS` environment variable is set.

  Specify an integer value with unit, as shown in the example below. Unset by default.

- The `cgroupparent` option can be used to manually specify the cgroup that a container will run in.
  This is equivalent to passing the
  [`--cgroup-parent`](https://docs.docker.com/engine/reference/run/#specify-custom-cgroups) flag to
  `docker run`.

  Note that it is also possible to set a default parent cgroup for all containers at the [daemon
  level](https://docs.docker.com/engine/reference/commandline/dockerd/#default-cgroup-parent).

  Specify a cgroup name, as shown in the example below. Unset by default.

- The `cap_immutable` option adds the `LINUX_IMMUTABLE` Linux capability to the container. This is
  equivalent to passing the
  [`--cap-add=LINUX_IMMUTABLE`](https://docs.docker.com/engine/reference/run/#runtime-privilege-and-linux-capabilities)
  option to `docker run`.

  This capability allows processes inside the container to use operations such as `chattr +i`.
  Because it grants additional privilege beyond Docker's default capability set, only enable it for
  challenges that explicitly require immutable file attribute management. Specify a boolean value,
  as shown in the example below. Defaults to `false`.

- The `seccomp` option replaces the seccomp policy applied to the challenge's runtime containers.
  By default every Linux container receives cmgr's embedded policy; set `seccomp.profile` to the
  filename of a JSON seccomp profile to use that instead.

  The profile must be a regular file sitting directly beside `problem.md` or `problem.json`. It
  cannot be a symbolic link, live in a subdirectory, start with `.`, or reuse a challenge metadata
  filename, and its name may contain only letters, digits, `_`, `-`, and `.`. Profiles are capped
  at 1MB and are validated as seccomp documents before the challenge is accepted.

  Because the profile sits in the challenge directory it contributes to the challenge's source
  checksum, so editing it causes `cmgr update` to rebuild the challenge. (This is why profile
  filenames may not begin with `.` -- hidden files are excluded from that checksum, so edits to
  them would go unnoticed.)

  A complete profile replaces cmgr's policy rather than extending it, so the usual starting point
  is a copy of `cmgr/seccomp.json` with the specific rules a challenge needs. For example, a
  legacy challenge that calls `personality(READ_IMPLIES_EXEC)` -- directly or via `setarch -X` --
  needs cmgr's `personality` rule widened, since neither cmgr's policy nor Docker's default
  permits that bit:

  ```json
  {
    "names": ["personality"],
    "action": "SCMP_ACT_ALLOW",
    "args": [
      {"index": 0, "value": 18446744073704964087, "op": "SCMP_CMP_MASKED_EQ"}
    ]
  }
  ```

  That mask is the bitwise complement of `0x460008`, permitting any combination of `UNAME26`,
  `ADDR_NO_RANDOMIZE`, `PER_LINUX32`, and `READ_IMPLIES_EXEC`. It covers `setarch -R -X`, whereas
  an exact-match rule on `READ_IMPLIES_EXEC` alone would not. Granting `READ_IMPLIES_EXEC` makes
  readable pages executable and so defeats NX for that container; scope it to the challenges that
  require it rather than applying it broadly.

  The policy applies to runtime containers only. Build, artifact, and solver containers keep
  cmgr's embedded policy. Unset by default.

  Because per-host `overrides` are fully distinct and are not merged with the
  top-level options, a host that has its own `overrides.<host>` block does not
  inherit a top-level `seccomp` profile: that container falls back to cmgr's
  embedded policy unless the override sets `seccomp` itself. Set the profile
  under each host that needs it, or keep the challenge single-container.

  Ready-to-copy profiles for common cases, including the one above, are in
  [examples/seccomp/](seccomp/). Its README also records which syscalls the default policy
  already denies, and why a restrictive "seccomp jail" cannot be built as a container profile.

  A complete worked challenge using one is in [examples/execstack/](execstack/).


```yaml
# sample challenge options:
init: true
cpus: 0.5
memory: 512m
ulimits:
    - nofile=512:1024
    - stack=4096
    - fsize=2048
pidslimit: 5
readonlyrootfs: true
droppedcaps:
    - CHOWN
    - SETPCAP
    - SETUID
nonewprivileges: true
diskquota: 256m
cgroupparent: customcgroup.slice
cap_immutable: true
seccomp:
    profile: execstack.json

# only relevant for multi-container challenges:
overrides:
    work:
        pidslimit: 10
    randomDnsName:
        cpus: 0.25
```

## Extra Sections

Any `h2` sections (i.e. lines starting with `##`) that don't match one of the
headers above (not including "Extra Sections") will be parsed and added as
additional attributes where the header text is the key and the value is raw
text (i.e. no Markdown conversions) up to but not including the next `h2`
header.  Whitespace at the start and end of this block of text is stripped,
but all other whitespace is preserved exactly as written.

## Mandatory Sections

There are only a few mandatory parts of this structure: the title line which
is interpreted as the challenge name, the "type" entry (must be a list bullet
in the block immediately following the title), and at least one templated
reference to each artifact file and port exposed to the competitor (most
likely in the "details" section).  Although not required, the "namespace"
entry is highly encouraged as it minimizes the likelihood of naming conflicts
if challenges are released and/or merged with other sources.

## Renaming Challenges

Challenge IDs are usually determined by sanitizing the user-facing challenge name
and prepending the provided namespace (if any).

However, this means that changing a challenge's name and running `cmgr update` will be
interpreted as removing the formerly-named challenge and adding a new one. This can be problematic
when challenges have existing references to their former IDs in schemas or front-end software.

To avoid this issue, it is possible to specify an ID separately from the user-facing name
by adding an "ID" list bullet to the block immediately following the title. When specified, the
value of this ID field, rather than the challenge's name, is sanitized and prepended with the
namespace to determine the challenge ID.

This makes it possible to update the user-facing name of a deployed challenge without
affecting existing schema or front-end references by explicitly specifying the challenge's
former name as its ID when changing its name.
