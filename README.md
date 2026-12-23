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
