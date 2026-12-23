# polyenv

**`polyenv`** es un gestor CLI de entornos *polyglot* y reproducibles diseñado para auditoría, desarrollo local y CI/CD. Piensa en él como un `venv` de Python, pero capaz de aislar scripts, binarios y variables de entorno en un único manifiesto sin depender de Docker ni de contenedores pesados.

## ¿Por qué polyenv?

Cuando un proyecto mezcla múltiples herramientas (por ejemplo, un binario de Terraform, un script en Ruby, utilidades CLI específicas y variables de entorno sensibles), garantizar que todo el equipo y el pipeline de CI usen exactamente las mismas versiones suele ser un dolor de cabeza.

* **Sin sobrecarga de contenedores:** Aislamiento ligero mediante *subshells* e inyección controlada de `PATH` y variables.
* **Reproducibilidad estricta:** Archivo de bloqueo (*lockfile*) con verificación de integridad SHA-256.
* **Portabilidad total:** Distribuido como un único binario compilado en Go.

## Inicio rápido

1. **Inicializa un entorno en tu proyecto:**

   ```bash
   polyenv init
   ```

   Esto generará un archivo `envlock.toml` en la raíz de tu repositorio.

2. **Define tus herramientas y variables:** Edita `envlock.toml` para declarar las versiones exactas que necesitas:

   ```toml
   [env]
   APP_ENV = "staging"
   
   [tools]
   terraform = "1.9.0"
   jq = "1.7.1"
   ```

3. **Instala y bloquea las dependencias:**

   ```bash
   polyenv sync
   ```

   Descargará los binarios en `~/.polyenv/store`, verificará sus firmas SHA-256 y generará/actualizará `envlock.lock`.

4. **Activa el subshell aislado:**

   ```bash
   polyenv shell
   ```

   Para salir del entorno, simplemente ejecuta `exit`. El prompt mostrará el indicador `(polyenv)` mientras el entorno esté activo.

5. **O ejecuta comandos puntuales sin abrir una shell:**

   ```bash
   polyenv run -- terraform plan
   polyenv run -- jq '.foo' file.json
   ```

### Secretos locales

Crea un archivo `.env.local` (excluido de Git) en la raíz del proyecto para inyectar secretos y overrides que no deben commitearse:

```bash
# .env.local
API_TOKEN="super-secret"
export DB_PASSWORD="hunter2"
```

Las variables de `.env.local` tienen prioridad sobre las de `[env]` en `envlock.toml`.

### Catálogo de herramientas

`polyenv sync` resuelve las URLs automáticamente para las herramientas del catálogo integrado: `terraform`, `jq`, `kubectl`, `yq`, `fd`, `helm` y `node` (Linux/macOS, amd64/arm64). Basta declarar la versión:

```toml
[tools]
kubectl = "1.30.0"
helm = "3.16.4"
```

Para `terraform`, `jq`, `kubectl`, `helm` y `node`, el catálogo también conoce la URL del manifiesto de checksums publicado por el proveedor: `sync` verifica el artefacto descargado contra él antes de instalarlo (ver *Verificación de integridad*). `yq` y `fd` no publican un formato compatible y se instalan solo con TLS + checksum del lockfile.

Para herramientas fuera del catálogo, declara `url`/`sha256` explícitos en el manifiesto.

### Aislamiento con namespaces (Linux)

En Linux puedes ejecutar el entorno dentro de *namespaces* reales usando [bubblewrap](https://github.com/containers/bubblewrap) (`bwrap`). El filesystem del host se monta en solo lectura, `/tmp` es privado, el PID/IPC/UTS están aislados y `$HOME` apunta a un directorio sandbox dentro del store:

```bash
polyenv shell --isolate
polyenv run --isolate -- terraform plan
```

Dentro del sandbox, `POLYENV_ISOLATED=1`. Ten en cuenta que las credenciales de tu `$HOME` real no están disponibles; copia lo que necesites en `~/.polyenv/store/.home`.

### Auditoría e integridad

```bash
polyenv audit          # verifica SHA-256 de cada binario contra envlock.lock
polyenv audit --vulns  # además consulta OSV para herramientas con 'ecosystem'
```

La integridad se verifica en dos niveles:

* **En la descarga** (`sync`): si la herramienta declara `sha256` (hash del binario extraído) o `checksum_url` (manifiesto sha256sum del artefacto), se comprueba antes de instalar. El catálogo ya incluye `checksum_url` para terraform, jq, kubectl, helm y node, así que sus descargas se validan contra los checksums oficiales del proveedor.
* **En cada ejecución** (`shell`, `run`, `audit`): el SHA-256 del binario en el store se compara con `envlock.lock`, detectando cualquier alteración posterior.

Para herramientas propias puedes apuntar `checksum_url` a un archivo con líneas `<sha256>  <archivo>` (formato sha256sum) o un hash suelto:

```toml
[tools.mytool]
version = "1.0.0"
url = "https://example.com/mytool-linux-amd64"
checksum_url = "https://example.com/mytool.SHA256SUMS"
```

Para que `--vulns` funcione, declara el ecosistema OSV de la herramienta en el manifiesto. OSV indexa por *package name*, que puede diferir del nombre del binario — usa `package` para fijarlo (por ejemplo, el module path en Go o el nombre en npm):

```toml
[tools.mytool]
version = "1.0.0"
ecosystem = "Go"                     # u "npm", "PyPI", etc.
package = "github.com/example/mytool"  # opcional; por defecto usa el nombre
```

### GitHub Action

El repositorio incluye una acción compuesta en [`action/`](./action/action.yml) para usar polyenv en CI/CD. El workflow [`release.yml`](./.github/workflows/release.yml) publica binarios `linux/darwin` × `amd64/arm64` en cada tag `v*`, que es lo que la acción descarga:

```yaml
- uses: abazo/polyenv/action@v1
  with:
    version: latest      # release de polyenv a instalar
    command: terraform plan   # opcional: ejecuta dentro del entorno
    audit: "true"        # opcional: corre 'polyenv audit' tras sync
```

La acción instala el binario de polyenv, ejecuta `polyenv sync` sobre tu `envlock.toml` y, si se indica, `audit` o un comando dentro del entorno.

### Manifiesto avanzado

Además de la forma simple (`jq = "1.7.1"`), las herramientas pueden declararse como tabla para fijar URL y checksum, con overrides por plataforma:

```toml
[tools.mytool]
version = "1.0.0"
sha256 = "..."

[tools.mytool.platforms."linux-arm64"]
url = "https://example.com/mytool-linux-arm64"
sha256 = "..."
```

Consulta `envlock.example.toml` para más ejemplos.

## Arquitectura básica

* **`envlock.toml`**: Manifiesto declarativo legible por humanos.
* **`envlock.lock`**: Registro exacto de URLs, plataformas y hashes SHA-256.
* **`~/.polyenv/store`**: Caché local compartida e inmutable de los binarios descargados.

## Contribuir

Este proyecto está en fase temprana de desarrollo. Consulta el archivo [ROADMAP.md](./ROADMAP.md) para ver en qué estamos trabajando y cómo puedes ayudar.

## Licencia

MIT
