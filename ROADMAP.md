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

* [x] Generación y validación automática de `envlock.lock`.
* [x] Soporte multi-arquitectura (Linux/macOS, `amd64`/`arm64`) en el manifiesto y el lockfile.
* [x] Comando `polyenv run -- <comando>` para ejecutar tareas puntuales dentro del entorno sin abrir una shell interactiva.
* [x] Indicador visual en el prompt de la terminal (ej. `(polyenv) $ `) cuando el entorno está activo.
* [x] Gestión básica de secretos (lectura desde archivos `.env.local` excluidos de Git).

## Fase 3: Aislamiento avanzado y Ecosistema

Dar el salto hacia la seguridad, auditoría y facilidad de adopción en equipos.

* [x] Aislamiento real en Linux mediante *namespaces* opcionales (evitar acceso a binarios fuera del entorno).
* [x] Registro/catálogo comunitario de recetas para herramientas populares (evitando escribir URLs manuales).
* [x] Acción oficial de GitHub (`polyenv-action`) para integrar entornos en CI/CD en segundos.
* [x] Comando `polyenv audit` para verificar que los binarios locales no han sido alterados y comprobar si hay vulnerabilidades conocidas.

## Fase 4: Cobertura de lenguajes y gestores de paquetes

Ampliar el alcance más allá de las herramientas CLI para convertir a polyenv en un gestor de entornos polyglot completo, compitiendo con soluciones como mise o asdf.

* [] Soporte nativo para runtimes de lenguajes: Integrar la resolución automática de versiones para Python, Ruby, Go, Rust, Java, etc., con plugins o backends dedicados (similar al enfoque de mise con plugins de asdf).

* [] Compatibilidad con archivos de versión existentes: Leer y respetar archivos como .python-version, .ruby-version, .node-version, go.mod, rust-toolchain.toml para facilitar la adopción sin migraciones forzadas.

* [] Integración con gestores de paquetes por lenguaje: Permitir que polyenv coordine la instalación de dependencias (por ejemplo, invocar pip, npm, cargo dentro del entorno aislado) y que las versiones de estas dependencias se reflejen en el lockfile para una reproducibilidad total.

* [] Expansión del catálogo integrado: Añadir soporte para un conjunto mucho más amplio de herramientas CLI populares (por ejemplo, awscli, gcloud, docker, kubectl, helm, terraform, jq, yq, fd, ripgrep, bat, etc.) con URLs de descarga y checksums gestionados automáticamente.

## Fase 5: Ecosistema, extensibilidad y comunidad

Consolidar polyenv como una plataforma extensible y sostenible por la comunidad.

* [] Sistema de plugins oficial: Definir una API clara para que la comunidad contribuya plugins que añadan soporte para nuevos lenguajes, herramientas o backends de instalación (similar al ecosistema de plugins de asdf).

* [] Registro centralizado de plugins/recetas: Un repositorio o índice gestionado por la comunidad donde los usuarios puedan descubrir, instalar y actualizar plugins de forma sencilla.

* [] Documentación completa y guías de migración: Publicar documentación detallada para usuarios y desarrolladores de plugins, incluyendo guías para migrar desde asdf, mise, nvm, pyenv y otros gestores.

* [] Programa de pruebas de integración con CI de terceros: Añadir workflows de ejemplo y plantillas para GitHub Actions, GitLab CI, CircleCI, etc., que demuestren cómo usar polyenv en pipelines reales.

## Fase 6: Madurez, rendimiento y experiencia de producción

Optimizar el rendimiento, la fiabilidad y la seguridad para entornos de producción a gran escala.

* [] Optimización del rendimiento: Reducir el tiempo de polyenv sync y polyenv shell mediante descargas paralelas, caché inteligente de binarios y compresión de artefactos.

* [] Soporte completo para Windows: Añadir compatibilidad nativa con Windows (actualmente el aislamiento con bubblewrap es solo para Linux) mediante el uso de mecanismos equivalentes como Job Objects o Windows Sandbox.

* [] Endurecimiento de la seguridad: Integrar verificación de firmas GPG/PGP además de SHA-256, y permitir políticas de seguridad configurables (por ejemplo, bloquear la instalación de herramientas con vulnerabilidades críticas detectadas por OSV).

* [] Auditoría avanzada y generación de SBOM: Extender polyenv audit para generar un Software Bill of Materials (SBOM) del entorno, facilitando el cumplimiento de normativas de seguridad y la trazabilidad de dependencias.

* [] Modo offline y espejos locales: Permitir la sincronización de entornos en entornos sin conexión a Internet mediante un repositorio local de binarios y manifiestos.

## Fase 7: Integración profunda con el ciclo de vida de desarrollo

Convertir a polyenv en una pieza central del flujo de trabajo diario del desarrollador.

* [] Integración con editores y IDEs: Desarrollar extensiones o protocolos (por ejemplo, LSP) para que editores como VS Code, Neovim o JetBrains detecten automáticamente el entorno polyenv activo y ajusten sus intérpretes y herramientas.

* [] Gestión de tareas y hooks: Añadir la capacidad de definir tareas personalizadas (similares a las de mise) y hooks que se ejecuten en momentos clave (por ejemplo, post-sync, pre-shell) para automatizar la configuración del entorno.

* [] Entornos efímeros y reproducibles para CI: Ofrecer un modo --ephemeral que cree un entorno temporal desde cero (sin caché local) para garantizar que las pruebas de CI se ejecuten en un estado completamente limpio.

* [] Telemetría opt-in y métricas de uso: (Opcional y respetuoso con la privacidad) Recopilar métricas anónimas de uso para que los maintainers puedan priorizar características y detectar problemas de rendimiento.
