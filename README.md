# polyenv

**`polyenv`** is a CLI manager for reproducible, *polyglot* environments designed for auditing, local development, and CI/CD. Think of it as Python's `venv`, but able to isolate scripts, binaries, and environment variables in a single manifest without depending on Docker or heavyweight containers.

## Why polyenv?

When a project combines multiple tools (for example, a Terraform binary, a Ruby script, project-specific CLI utilities, and sensitive environment variables), ensuring that the entire team and CI pipeline use exactly the same versions can quickly become a headache.

* **No container overhead:** Lightweight isolation through *subshells* and controlled injection of `PATH` and variables.
* **Strict reproducibility:** A lockfile with SHA-256 integrity verification.
* **Full portability:** Distributed as a single compiled Go binary.

## Quick Start

1. **Initialize an environment in your project:**

   ```bash
   polyenv init
   ```

   This will generate an `envlock.toml` file at the root of your repository.

2. **Define your tools and variables:** Edit `envlock.toml` to declare the exact versions you need:

   ```toml
   [env]
   APP_ENV = "staging"
   
   [tools]
   terraform = "1.9.0"
   jq = "1.7.1"
   ```

3. **Install and lock the dependencies:**

   ```bash
   polyenv sync
   ```

   This will download binaries to `~/.polyenv/store`, verify their SHA-256 hashes, and generate or update `envlock.lock`.

4. **Activate the isolated subshell:**

   ```bash
   polyenv shell
   ```

   To exit the environment, simply run `exit`. The prompt will display the `(polyenv)` indicator while the environment is active.

5. **Or run one-off commands without opening a shell:**

   ```bash
   polyenv run -- terraform plan
   polyenv run -- jq '.foo' file.json
   ```

### Local Secrets

Create a Git-excluded `.env.local` file at the project root to inject secrets and overrides that should not be committed:

```bash
# .env.local
API_TOKEN="super-secret"
export DB_PASSWORD="hunter2"
```

Variables in `.env.local` take precedence over those in `[env]` in `envlock.toml`.

### Tool Catalog

`polyenv sync` automatically resolves URLs for tools in the built-in catalog: `terraform`, `jq`, `kubectl`, `yq`, `fd`, `helm`, and `node` (Linux/macOS, amd64/arm64). You only need to declare the version:

```toml
[tools]
kubectl = "1.30.0"
helm = "3.16.4"
```

For `terraform`, `jq`, `kubectl`, `helm`, and `node`, the catalog also knows the URL of the checksum manifest published by the provider. `sync` verifies the downloaded artifact against it before installation (see *Integrity Verification*). `yq` and `fd` do not publish a compatible format and are installed with TLS plus the lockfile checksum only.

For tools outside the catalog, declare an explicit `url` and `sha256` in the manifest.

### Namespace Isolation (Linux)

On Linux, you can run the environment inside real *namespaces* using [bubblewrap](https://github.com/containers/bubblewrap) (`bwrap`). The host filesystem is mounted read-only, `/tmp` is private, PID/IPC/UTS are isolated, and `$HOME` points to a sandbox directory inside the store:

```bash
polyenv shell --isolate
polyenv run --isolate -- terraform plan
```

Inside the sandbox, `POLYENV_ISOLATED=1`. Note that credentials from your real `$HOME` are unavailable; copy anything you need into `~/.polyenv/store/.home`.

### Auditing and Integrity

```bash
polyenv audit          # verifies each binary's SHA-256 hash against envlock.lock
polyenv audit --vulns  # also queries OSV for tools with 'ecosystem'
```

Integrity is verified at two levels:

* **During download** (`sync`): if the tool declares `sha256` (the extracted binary hash) or `checksum_url` (the artifact's sha256sum manifest), it is checked before installation. The catalog already includes `checksum_url` for terraform, jq, kubectl, helm, and node, so their downloads are validated against the provider's official checksums.
* **Before every execution** (`shell`, `run`, `audit`): the SHA-256 hash of the binary in the store is compared with `envlock.lock`, detecting any subsequent modification.

For your own tools, you can point `checksum_url` to a file containing `<sha256>  <filename>` lines (sha256sum format) or a standalone hash:

```toml
[tools.mytool]
version = "1.0.0"
url = "https://example.com/mytool-linux-amd64"
checksum_url = "https://example.com/mytool.SHA256SUMS"
```

For `--vulns` to work, declare the tool's OSV ecosystem in the manifest. OSV indexes by *package name*, which may differ from the binary name. Use `package` to specify it (for example, the Go module path or npm package name):

```toml
[tools.mytool]
version = "1.0.0"
ecosystem = "Go"                     # or "npm", "PyPI", etc.
package = "github.com/example/mytool"  # optional; defaults to the tool name
```

### GitHub Action

The repository includes a composite action in [`action/`](./action/action.yml) for using polyenv in CI/CD. The [`release.yml`](./.github/workflows/release.yml) workflow publishes `linux/darwin` × `amd64/arm64` binaries for every `v*` tag, which is what the action downloads:

```yaml
- uses: abazo/polyenv/action@v1
  with:
    version: latest      # polyenv release to install
    command: terraform plan   # optional: run inside the environment
    audit: "true"        # optional: run 'polyenv audit' after sync
```

The action installs the polyenv binary, runs `polyenv sync` against your `envlock.toml`, and optionally runs `audit` or a command inside the environment.

### Advanced Manifest

In addition to the simple form (`jq = "1.7.1"`), tools can be declared as tables to specify URLs and checksums, with platform overrides:

```toml
[tools.mytool]
version = "1.0.0"
sha256 = "..."

[tools.mytool.platforms."linux-arm64"]
url = "https://example.com/mytool-linux-arm64"
sha256 = "..."
```

See `envlock.example.toml` for more examples.

## Basic Architecture

* **`envlock.toml`**: Human-readable declarative manifest.
* **`envlock.lock`**: Exact record of URLs, platforms, and SHA-256 hashes.
* **`~/.polyenv/store`**: Shared, immutable local cache of downloaded binaries.

## Contributing

This project is in an early stage of development. See [ROADMAP.md](./ROADMAP.md) to learn what we are working on and how you can help.

## License

MIT
