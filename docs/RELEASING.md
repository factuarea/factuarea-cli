# Releasing

La distribución está automatizada con GoReleaser + GitHub Actions. Una release se dispara empujando un tag `vX.Y.Z`.

## Requisitos previos (una sola vez)

1. **Repos en GitHub:**
   - `github.com/factuarea/factuarea-cli` (este repo).
   - `github.com/factuarea/homebrew-tap` (vacío; GoReleaser empuja ahí el cask de Homebrew).
2. **Secrets** del repo `factuarea-cli` (Settings → Secrets → Actions):
   - `HOMEBREW_TAP_TOKEN` — PAT (classic o fine-grained) con `contents: write` sobre `factuarea/homebrew-tap`.
   - `GITHUB_TOKEN` es automático (no hay que crearlo).
3. **npm scope** `@factuarea` debe existir y permitir publicar `@factuarea/cli` y `@factuarea/cli-<os>-<arch>`.
4. **Trusted Publishing en npm** (sin token): en npmjs.com, en **cada uno de los seis paquetes** (`@factuarea/cli` y
   los cinco `@factuarea/cli-<os>-<arch>`), *Settings → Trusted Publisher → GitHub Actions* con organización
   `factuarea`, repositorio `factuarea-cli`, workflow `release.yml` y el entorno vacío. Un paquete nuevo hay que
   publicarlo una primera vez a mano antes de poder configurarlo.

## Publicar una release

```bash
git tag v0.1.0
git push origin v0.1.0
```

El workflow `release.yml` (on tag `v*`):
1. **goreleaser**: compila las 6 plataformas, genera `checksums.txt`, **firma con cosign keyless** (OIDC, `id-token: write`), SBOM, sube los binarios + `install.sh` a GitHub Releases, y empuja el **cask** a `homebrew-tap`.
2. **npm-publish**: reescribe las versiones a la del tag, genera los paquetes por plataforma desde `dist/` (`npm/scripts/build-packages.mjs`, que **verifica el checksum de cada archive** contra `dist/checksums.txt` antes de copiar el binario) y publica `@factuarea/cli` + los `@factuarea/cli-<os>-<arch>` con `--provenance --access public` (firma Sigstore).

Si solo falla el job de npm, no hace falta otra versión: *Actions → Release → Run workflow* con el tag. Descarga los
ficheros firmados de ese release, comprueba sus checksums y publica lo que falte (`npm/scripts/dist-from-release.mjs`).

CI (`ci.yml`) corre en cada push/PR: build/vet/gofmt/test `-race` (ubuntu+macos) y un job de **drift** (`FACTUAREA_CHECK_DRIFT=1`) que compara el spec embebido con el vivo de `api.factuarea.com`.

## Verificar tras publicar

```bash
brew install --cask factuarea/tap/factuarea && factuarea version
npm i -g @factuarea/cli && factuarea version
curl -fsSL https://github.com/factuarea/factuarea-cli/releases/latest/download/install.sh | sh
```

## Ensayo en local (sin publicar)

```bash
goreleaser check
goreleaser release --snapshot --clean --skip=sign,sbom   # cosign/syft solo en CI
```

## Actualizar el spec antes de una release

```bash
make generate        # baja el openapi vivo de prod y regenera resources_gen.go
# o, contra el backend local, para incluir superficie aún no desplegada:
make generate-dev
```

> **Elige la fuente a conciencia.** `GET https://api.factuarea.com/v1/openapi.json` (el `SPEC_URL` por defecto) sirve la spec completa que el backend genera en runtime, así que `make generate` es fiable. Lo que da es la superficie **de producción**, y producción va por detrás de `develop`: si el CLI ya embebe recursos que aún no se han desplegado, regenerar contra prod los BORRA. Para una release que deba adelantarse al deploy, usa `make generate-dev` (`php artisan public-api:export-spec` del backend local, **no** `scramble:export`: el primero aplica el transformador de webhooks y el segundo deja el spec embebido sin el bloque `webhooks` que el endpoint vivo sí sirve).
>
> El `spec drift-guard` de CI compara lo embebido con el spec vivo, pero es `continue-on-error: true` y trata "develop adelantado a prod" como resultado normal: su verde **no** demuestra paridad con producción. Si necesitas saber qué falta en prod, lee su log.

### Contrato embebido

El spec embebido de `internal/spec/openapi.json` es el contrato v1 de la `0.17.0`
más **la actividad de los gastos y la parte del IVA que se deduce**: **1347
operaciones en 1078 paths** (sha256 del documento
`b436955ab2fb4163777aec66a0728fed3431fc0b9d85571b76dad15069feea55`, el que
muestra `factuarea version` con sus primeros 12 hex; digest canónico
`0337d083cab8c7e72f536a761385413fd08d8660156ccf01d6b14d11a8be4af7`, el que
declara `internal/cmd/testdata/v1-command-tree-manifest.json`). La `0.17.0`
embebe 1346 operaciones en 1077 paths: el delta es **+1** operación y ninguna
retirada. Va por delante de producción: no se etiqueta hasta que la API sirva
estos campos, y antes se vuelve a tomar el contrato publicado.

El comando de una operación sale de su `operationId` (`public-api.v1.*`) o, si no
lo tiene, de `x-route-name`. Los nombres del CRM se ajustan en
`internal/spec/crm_names.go`; un nombre publicado no se puede cambiar.

Con un contrato que va por delante de producción, `make generate` es destructivo:
baja el de producción y retira del binario los comandos nuevos. El orden es:

1. desplegar la API con las operaciones nuevas;
2. comprobar cuántas operaciones declara el contrato publicado
   (`curl -fsSL https://api.factuarea.com/v1/openapi.json | jq '[.paths[] | keys[]] | length'`);
3. `make generate` (o, con el contrato exportado a mano,
   `make generate-from-file SPEC_FILE=<contrato>`), volver a dejar en verde el
   contraste del árbol con
   `go test ./internal/cmd/ -run TestCommandTreeMatchesGolden -update-command-tree`
   y ajustar los recuentos fijados (`erpWaveOperations`,
   `commandTreeOperationsFrozen`, `bankingOperationsCount`, `crmCommandsCount` y
   las cifras de ejes del README);
4. regenerar el manifiesto de operaciones desde el contrato embebido,
   `FACTUAREA_SPEC_COMMIT=<commit del backend> go test ./internal/cmd/ -run TestUpdateOperationManifest -update-operation-manifest`,
   y, con el contrato a mano, medir su digest (la ruta, **absoluta**):
   `FACTUAREA_FROZEN_SPEC=<ruta absoluta al contrato> go test ./internal/cmd/ -run TestCanonicalDigestReproducesTheFrozenProcedure`;
5. cerrar la entrada del changelog con su versión y etiquetar la release.

El `spec drift-guard` de CI es `continue-on-error`: su verde no demuestra
paridad con producción.

## Fase 2 (pendiente)

- Notarización macOS (Apple Developer ID) y firma Authenticode (Windows).
- Canales adicionales: Scoop, WinGet, deb/rpm, Docker.
- Instalador en dominio propio `get.factuarea.com`.
- Relay WebSocket para `listen` (requiere cambio de backend).
