# wrangle-packages

A feed of Wrangle tools. The manifests in this branch require the tool format
from [Wrangle's simplify branch](https://github.com/patrickhuber/wrangle/tree/simplify):
each version is stored as `feed/<tool>/<version>/tool.yml` with a top-level
`tool` key. Older Wrangle releases expecting `package.yml` are not compatible.

## Updating the feed

Build Wrangle from commit `42da702156ae3e88737e887cfc6ea4cfe571af45` of
the simplify branch and set `GITHUB_TOKEN` to a token with access to public
repositories. Configure both system and user config files (or bootstrap
against a compatible default feed), and add this vault to `spec.vaults` in
your Wrangle user or system configuration:

```yaml
- name: env
  type: env
  properties:
    include: [GITHUB_TOKEN]
```

Run `wrangle feed generate --directory .` from the repository root. Add
`--tool <name>` to update a single tool. The scheduled GitHub Actions workflow
builds the same pinned Wrangle commit and generates updates automatically.
It also validates all version manifests and rendered templates using that
commit's feed decoder before and after generation.

The pinned Wrangle commit cannot discover jq releases: GitHub's `jq-` tag
prefix is not accepted by its release-version parser. Existing jq manifests
remain available, but automatic jq updates require an upstream fix.

## Creating a tool

Under `feed`, create a directory named for the tool containing:

1. `resource.yml`, which describes how to discover releases.
2. `platforms.yml`, which lists platforms and architectures.
3. `template.yml`, a Go template for a tool manifest.
4. Optionally, `state.yml`, which records the latest generated version.

For example:

```yaml
# resource.yml
resource:
  name: github-release
  type: github-release
  source:
    owner: patrickhuber
    repository: shim
    version_regex: '[0-9]+\.[0-9]+\.[0-9]+'
    access_token: ((GITHUB_TOKEN))
```

```yaml
# platforms.yml
platforms:
- platform: linux
  architectures: [amd64]
- platform: darwin
  architectures: [amd64]
- platform: windows
  architectures: [amd64]
```

```yaml
# template.yml
tool:
  name: shim
  version: "{{ .version }}"
  targets:
  {{- range .platforms }}
  {{- $platform := .platform }}
  {{- range .architectures }}
  {{- $architecture := . }}
  - platform: {{ $platform }}
    architecture: "{{ $architecture }}"
    {{- $extension := "" }}
    {{- $archive := ".tar.gz" }}
    {{- if eq $platform "windows" }}
      {{- $extension = ".exe" }}
      {{- $archive = ".zip" }}
    {{- end }}
    executables:
    - shim{{ $extension }}
    steps:
    - action: download
      with:
        url: https://github.com/patrickhuber/shim/releases/download/v{{ $.version }}/shim-{{ $.version }}-{{ $platform }}-{{ $architecture }}{{ $archive }}
        out: shim-{{ $.version }}-{{ $platform }}-{{ $architecture }}{{ $archive }}
    - action: extract
      with:
        archive: shim-{{ $.version }}-{{ $platform }}-{{ $architecture }}{{ $archive }}
  {{- end }}
  {{- end }}
```

```yaml
# state.yml
version: 0.0.1
```

Run `wrangle feed generate --directory . --tool shim` to generate new versions.
