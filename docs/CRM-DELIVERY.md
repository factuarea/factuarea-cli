# CRM en la CLI: entrega

El CRM de la CLI **no se escribe a mano**: sale del generador que ya produce el resto de la API (`internal/gen`, que escribe `internal/cmd/resources_gen.go`) a partir del documento OpenAPI único, congelado, de la API pública. No hay capa nativa, ni spec propia, ni contrato de comandos propio, ni helper CRM.

## Cómo se regenera

```
make generate-from-file SPEC_FILE=<backend/api.json del repo de la app>
```

`generate-from-file` copia el documento byte a byte a `internal/spec/openapi.json` (no normaliza, para conservar el sha256) y ejecuta `go run internal/gen/main.go`. Repetirlo no produce diff.

Las 408 operaciones CRM llevan un `operationId` que NO empieza por `public-api.v1.` (está congelado, no se renombra). El generador toma entonces el nombre del comando de `x-route-name` (`internal/spec/namespace.go`, `ResolveRouteName`): `public-api.v1.crm-leads.index` da `factuarea crm-leads index`, y las 12 rutas de secuencias, que se llaman `v1.crm.sequences.*` (sin el prefijo `public-api.`), dan `factuarea crm sequences <accion>`. Un `operationId` sin prefijo y sin `x-route-name` válido sigue siendo un error duro del generador.

Todas las operaciones CRM cuelgan del eje de empresa (`/companies/{company}/crm/...`): la empresa se resuelve con la cadena habitual (posicional, `--company`, autodetección si la credencial alcanza un solo NIF).

## Evidencia

| Dato | Valor |
| --- | --- |
| Commit base de la rama `feat/epic-crm-axis-sync` | `65d4232` (merge de `chore/release-v0.10.0` en `main`) |
| Commit de la entrega | el único commit de la rama sobre `65d4232`, asunto `feat(crm): CRM generado del export único (fase 9 de crm-developer-surfaces-sync)` (`git log --oneline 65d4232..feat/epic-crm-axis-sync`) |
| Digest canónico del documento | `9ab60e624e63fe8b9cfb9dab888681df062f03d9662a59f3ea4d13a4bd53a83e` (`openapi-final.sha256`; lo mide `TestCanonicalDigestReproducesTheFrozenProcedure` con `FACTUAREA_FROZEN_SPEC=<backend/api.json>`) |
| sha256 crudo de `internal/spec/openapi.json` | `971c6adadd37f9c6e2e91a4310b8bef01a3071ae157b20da0fbc290dbd7c3a2e` (lo que muestra `factuarea version` como `spec`, abreviado) |
| Operaciones | 1144 en total, 408 de CRM (`FACTUAREA_CRM_OPERATIONS=<crm-operations.json> go test ./internal/cmd -run TestCommandTreeGeneratesEveryCrm`) |
| Versión | `0.10.0-crm-axis` (binario construido con `-X ...buildinfo.Version`; la última versión publicada es `0.10.0`) |

### Binario construido

```
go build -ldflags "-s -w \
  -X github.com/factuarea/factuarea-cli/internal/buildinfo.Version=0.10.0-crm-axis \
  -X github.com/factuarea/factuarea-cli/internal/buildinfo.Commit=$(git rev-parse --short HEAD)" \
  -o factuarea ./cmd/factuarea
install -m 0755 factuarea ~/.local/bin/factuarea
factuarea version        # {"commit":"<hash>","spec":"971c6adadd37","version":"0.10.0-crm-axis"}
factuarea commands | jq 'length'   # 1144
```

### Receta Lead a Opportunity a Activity

Con una credencial que alcance un solo NIF no hace falta `--company`. Cada escritura añade sola su `Idempotency-Key`; `--dry-run` compila el cuerpo sin llamar a la API.

```
# 1. Alta del lead
factuarea crm-leads create --name "Ana Prospecto" --email ana@example.com
# 2. Conversión del lead a contacto (confirmada)
factuarea crm-leads convert <lead> --strategy create_contact --confirmed
# 3. Oportunidad ligada al lead
factuarea crm-opportunities create --title "Renovación" --lead-id <lead> \
  --pipeline-id <pipeline> --stage-id <stage> --amount 1200.00 --currency EUR
# 4. Actividad sobre la oportunidad
factuarea crm-activities create --type call --title "Llamar a Ana" \
  --target.type opportunity --target.id <opportunity> --timezone Europe/Madrid
```

Los errores de módulo y de plan del contrato (`feature_not_available_in_plan`, `module_not_available_in_sandbox`, `module_not_in_plan`, 404 `resource_not_found` con `unreleased`/`unratified`) se muestran con su código, en texto y con `--json`.

Esto cierra la task 2.5 de `crm-cli-delivery`.
