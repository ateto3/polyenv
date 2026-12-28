# polyenv Roadmap

This document defines the development phases for taking **polyenv** from a working prototype to a production-ready tool for local and CI/CD environments.

## Phase 1: MVP (Core and Basic Management)

The goal is to deliver a functional Go binary capable of managing the basic lifecycle of an environment.

* [x] Initial Go CLI structure (using `cobra` or the standard `flag` package).
* [x] Parser for the `envlock.toml` configuration file.
* [x] `polyenv init` command to generate a base template.
* [x] `polyenv sync` command to download binaries from direct URLs into `~/.polyenv/store`.
* [x] SHA-256 checksum verification during download.
* [x] `polyenv shell` command that launches a *subshell* (`bash`/`zsh`) with the modified `PATH` and manifest variables injected.

## Phase 2: Reproducibility and UX

Improve the user experience and ensure environments are identical across different machines.

* [x] Automatic generation and validation of `envlock.lock`.
* [x] Multi-architecture support (Linux/macOS, `amd64`/`arm64`) in the manifest and lockfile.
* [x] `polyenv run -- <command>` command to run one-off tasks inside the environment without opening an interactive shell.
* [x] Visual indicator in the terminal prompt (for example, `(polyenv) $ `) when the environment is active.
* [x] Basic secrets management (reading Git-excluded `.env.local` files).

## Phase 3: Advanced Isolation and Ecosystem

Move toward stronger security, auditing, and easier team adoption.

* [x] Real Linux isolation through optional *namespaces* (preventing access to binaries outside the environment).
* [x] Community-maintained recipe registry/catalog for popular tools (avoiding manual URL entry).
* [x] Official GitHub Action (`polyenv-action`) for integrating environments into CI/CD in seconds.
* [x] `polyenv audit` command to verify that local binaries have not been modified and check for known vulnerabilities.

## Phase 4: Language and Package Manager Coverage

Expand beyond CLI tools to turn polyenv into a complete polyglot environment manager, competing with solutions such as mise or asdf.

* [ ] Native language runtime support: integrate automatic version resolution for Python, Ruby, Go, Rust, Java, and others through dedicated plugins or backends (similar to mise's approach with asdf plugins).

* [ ] Compatibility with existing version files: read and respect files such as `.python-version`, `.ruby-version`, `.node-version`, `go.mod`, and `rust-toolchain.toml` to ease adoption without forced migrations.

* [ ] Language-specific package manager integration: allow polyenv to coordinate dependency installation (for example, invoking pip, npm, or cargo inside the isolated environment) and record those dependency versions in the lockfile for complete reproducibility.

* [ ] Built-in catalog expansion: add support for a much broader set of popular CLI tools (for example, awscli, gcloud, Docker, kubectl, Helm, Terraform, jq, yq, fd, ripgrep, and bat) with download URLs and checksums managed automatically.

## Phase 5: Ecosystem, Extensibility, and Community

Establish polyenv as an extensible, sustainable community platform.

* [ ] Official plugin system: define a clear API that lets the community contribute plugins for new languages, tools, or installation backends (similar to the asdf plugin ecosystem).

* [ ] Centralized plugin and recipe registry: a community-managed repository or index where users can discover, install, and update plugins easily.

* [ ] Complete documentation and migration guides: publish detailed documentation for users and plugin developers, including guides for migrating from asdf, mise, nvm, pyenv, and other managers.

* [ ] Third-party CI integration testing program: add example workflows and templates for GitHub Actions, GitLab CI, CircleCI, and others that demonstrate how to use polyenv in real pipelines.

## Phase 6: Production Maturity, Performance, and Experience

Optimize performance, reliability, and security for large-scale production environments.

* [ ] Performance optimization: reduce `polyenv sync` and `polyenv shell` execution time through parallel downloads, intelligent binary caching, and artifact compression.

* [ ] Full Windows support: add native Windows compatibility (bubblewrap isolation is currently Linux-only) using equivalent mechanisms such as Job Objects or Windows Sandbox.

* [ ] Security hardening: integrate GPG/PGP signature verification in addition to SHA-256 and allow configurable security policies (for example, blocking installation of tools with critical vulnerabilities detected by OSV).

* [ ] Advanced auditing and SBOM generation: extend `polyenv audit` to generate a Software Bill of Materials (SBOM) for the environment, easing security compliance and dependency traceability.

* [ ] Offline mode and local mirrors: allow environment synchronization in internet-isolated environments through a local repository of binaries and manifests.

## Phase 7: Deep Development Lifecycle Integration

Make polyenv a central part of the developer's daily workflow.

* [ ] Editor and IDE integration: develop extensions or protocols (for example, LSP) so editors such as VS Code, Neovim, and JetBrains automatically detect the active polyenv environment and adjust their interpreters and tools.

* [ ] Task and hook management: add support for defining custom tasks (similar to mise tasks) and hooks that run at key points (for example, post-sync or pre-shell) to automate environment setup.

* [ ] Ephemeral, reproducible CI environments: provide an `--ephemeral` mode that creates a temporary environment from scratch (without a local cache) to ensure CI tests run in a completely clean state.

* [ ] Opt-in telemetry and usage metrics: (optional and privacy-respecting) collect anonymous usage metrics so maintainers can prioritize features and detect performance issues.
