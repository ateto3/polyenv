# Roadmap de polyenv

Este documento define las fases de desarrollo para llevar **polyenv** desde un prototipo funcional hasta una herramienta lista para producción en entornos locales y de CI/CD.

## Fase 1: MVP (Núcleo y gestión básica)

El objetivo es tener un binario funcional en Go capaz de gestionar el ciclo de vida básico de un entorno.

* [x] Estructura inicial del CLI en Go (usando `cobra` o la librería estándar `flag`).
* [x] Parser del archivo de configuración `envlock.toml`.
* [x] Comando `polyenv init` para generar una plantilla base.
* [x] Comando `polyenv sync` con descarga de binarios desde URLs directas a `~/.polyenv/store`.
* [x] Verificación de checksums SHA-256 durante la descarga.
* [x] Comando `polyenv shell` que lance un *subshell* (`bash`/`zsh`) con el `PATH` modificado y las variables del manifiesto inyectadas.

## Fase 2: Reproducibilidad y UX

Mejorar la experiencia de uso y asegurar que los entornos sean idénticos en distintas máquinas.

* \[ \] Generación y validación automática de `envlock.lock`.
* \[ \] Soporte multi-arquitectura (Linux/macOS, `amd64`/`arm64`) en el manifiesto y el lockfile.
* \[ \] Comando `polyenv run -- <comando>` para ejecutar tareas puntuales dentro del entorno sin abrir una shell interactiva.
* \[ \] Indicador visual en el prompt de la terminal (ej. `(polyenv) $ `) cuando el entorno está activo.
* \[ \] Gestión básica de secretos (lectura desde archivos `.env.local` excluidos de Git).

## Fase 3: Aislamiento avanzado y Ecosistema

Dar el salto hacia la seguridad, auditoría y facilidad de adopción en equipos.

* \[ \] Aislamiento real en Linux mediante *namespaces* opcionales (evitar acceso a binarios fuera del entorno).
* \[ \] Registro/catálogo comunitario de recetas para herramientas populares (evitando escribir URLs manuales).
* \[ \] Acción oficial de GitHub (`polyenv-action`) para integrar entornos en CI/CD en segundos.
* \[ \] Comando `polyenv audit` para verificar que los binarios locales no han sido alterados y comprobar si hay vulnerabilidades conocidas.

