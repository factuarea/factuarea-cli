# Changelog

Todo cambio reseñable de la CLI de Factuarea se anota aquí. El formato sigue
[Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y el versionado,
[SemVer](https://semver.org/lang/es/): mientras la CLI está en `0.x` una rotura
viaja en una `minor`, y `1.0.0` queda reservado para la GA de la API pública
(ver [`docs/RELEASING.md`](docs/RELEASING.md)).

Este fichero arranca con la ventana de rotura del eje de empresa; las etiquetas
anteriores (hasta `v0.4.0`) no tienen entrada aquí.

## [Unreleased]

### Añadido

- **El árbol de comandos pasa a 851 operaciones en 687 paths** (digest canónico
  `8b60f85a1ce019af80c1d577cff7cbea37ee09c1c5565f6a383c890631e8fbf1`), frente
  a las 830 operaciones y 666 paths de la entrada «Comandos del ERP omnicanal»
  de la `0.9.0`: 21 comandos nuevos y ninguno retirado. Los 21 son los 20 de
  importación por entidad y el listado de movimientos de stock de la empresa
  (más abajo). Los comandos de importación y los nuevos ya van en el manifiesto
  de `factuarea commands --json`, con su `required_scope` y sus marcas.

- **Importación por entidad: 20 comandos en cuatro grupos.** Cada entidad
  (`warehouses`, `warehouse-stock`, `sales-orders` y `purchase-orders`) publica
  los mismos cinco comandos: vista previa, ejecución, plantilla y consulta y
  descarga de errores de una importación.

  | Grupo | Comandos | Scope |
  | --- | --- | --- |
  | `warehouses` | `import`, `preview-import` | `warehouses:write` |
  | `warehouses` | `import-template`, `imports show`, `imports errors` | `warehouses:read` |
  | `warehouse-stock` | `import`, `preview-import` | `warehouses:write` |
  | `warehouse-stock` | `import-template`, `imports show`, `imports errors` | `warehouses:read` |
  | `sales-orders` | `import`, `preview-import` | `sales_orders:write` |
  | `sales-orders` | `import-template`, `imports show`, `imports errors` | `sales_orders:read` |
  | `purchase-orders` | `import`, `preview-import` | `purchase_orders:write` |
  | `purchase-orders` | `import-template`, `imports show`, `imports errors` | `purchase_orders:read` |

  Las cuatro ejecuciones (`import`) son irreversibles y piden `--confirm` con
  la empresa; la vista previa no escribe. La plantilla y la descarga de errores
  son binarias (CSV): se guardan con `-o`. El fichero va por `--file-file` y los
  campos de texto del formulario, por `-d` como objeto JSON plano.

- **DeCA propuesto desde un traspaso.** `transport-documents create` acepta
  `--stock-transfer-ids` (lista separada por comas) junto a `--delivery-note-ids`.
  El almacén de origen de cada envío viaja en `shipments[].origin_warehouse_id`,
  por `-d/--data-file`, en `create`, `update` y `modify`.

- **Catorce tipos de vínculo de tarea.** `tasks entity-links create` (y
  `entity_link.type` de `tasks create`) y el filtro `--entity_type` de
  `tasks linked` aceptan `invoice`, `quote`, `proforma`, `delivery_note`,
  `purchase_invoice`, `recurring_invoice`, `contact`, `product`, `employee`,
  `sales_order`, `purchase_order`, `return_order`, `goods_receipt` y
  `stock_transfer`.

- **Pedido sugerido del escáner.** `purchase-scans show` publica en
  `order_matching` la referencia leída (`order_reference`), el pedido elegido
  (`purchase_order_id`), el sugerido por la conversión automática
  (`suggested_purchase_order_id`) y sus candidatos. Se corrigen en la revisión
  con `fields.order_reference` y `fields.purchase_order_id` de
  `purchase-scans review`, y `purchase-scans convert` acepta `--purchase-order-id`
  (pide además el scope `purchase_orders:write`).

- **Movimientos de stock de la empresa y opciones nuevas de la segunda ronda.**
  - `factuarea stock-movements list` (scope `products:read`) lista el libro de
    movimientos de toda la empresa, con `--direction`, `--product_id`,
    `--warehouse_id`, `--reason` y `--reason[in]`, `--source_type` y
    `--source_type[in]`, y `--occurred_at[gte]` / `--occurred_at[lte]` para acotar
    un periodo. Es un grupo propio: `products stock-movements list` sigue siendo
    el de un artículo.
  - `carriers create` y `carriers update` admiten `--tax-id` y la dirección del
    transportista (`--address.line`, `--address.postal-code`, `--address.city`,
    `--address.province` y `--address.country`).
  - `purchase-orders close` admite `--reason`, el motivo del cierre.
  - `products create` y `products update` admiten `--default-warehouse-id`, el
    almacén por defecto del artículo.
  - Filtros de listado nuevos: `stock-transfers list` con `--warehouse_id` y
    `--warehouse_id[in]` (origen o destino); `goods-receipts list` con
    `--has_rejections`; `purchase-invoices list` con `--purchase_order_id`,
    `--match_status` y `--match_status[in]`; `returns list` con `--origin_id`;
    `delivery-notes picking-queue list` con `--list_state` (`open`, `not_started`
    o `all`); e `integrations events list` con `--store_id`.
  - Por `-d/--data-file`: `contents` de cada bulto (`delivery-notes packages
    create` y `update`), `rejected_quantity`, `rejection_reason` y
    `rejection_note` de las líneas de `goods-receipts create`, y
    `lines[].destination_location_id` en `stock-transfers receive`.

## [0.9.0] - 2026-10-17

El artefacto de este repositorio YA viaja con el contrato del eje: `internal/spec/openapi.json` embebe el documento de **664 operaciones** en **534 paths**, el mismo que sirve producción desde el despliegue del 2026-10-17, y `internal/cmd/resources_gen.go` se ha regenerado entero desde él.

### Añadido

- **Comandos del ERP omnicanal.** El árbol de comandos pasa a **830 operaciones**
  en 666 paths (digest canónico
  `17692e50578a8d5c42a3bd1abba1f97d496f6470f9c5e971bdbf92404374f24a`): 166
  comandos nuevos para pedidos de venta y de compra, recepciones, almacenes,
  traspasos, reservas, disponibilidad, transportistas, bultos, devoluciones y
  escaparate con sus credenciales. Usan el mismo eje de empresa que el resto.

### Cambiado — rotura

- **Todo comando de un recurso de empresa gana el segmento de empresa.** En la
  v1, los recursos de una empresa cuelgan de `/v1/companies/{company}/…`: la
  empresa deja de deducirse en silencio de la credencial y pasa a viajar en la
  invocación, donde se ve, se registra y se puede auditar.

  ```console
  # Antes
  $ factuarea invoices list --json

  # Ahora
  $ factuarea invoices list acme_co --json
  ```

  Alcance: de las **508** operaciones del contrato, **432** cuelgan del eje de
  empresa, **60** del eje de cuenta (`/v1/accounts/{account}/…`, la cuenta
  propia), **6** son de cuentas gestionadas (la cuenta es el recurso), **5** son
  rutas raíz de provisión e importación y **5** son catálogos e identidad de
  raíz (432 + 60 + 6 + 5 + 5 = 508), así que la rotura toca casi todo el árbol. **Ningún comando se renombra**: los que dejan de existir se RETIRAN
  (las bajas se listan más abajo, cada una con su sustituto cuando lo hay) y
  los demás conservan su nombre; lo que cambia es cómo se invoca. Lo que se escribe en ese segmento es el `id` de la empresa —el que
  publica `factuarea account show` en `data.scope[].id`—, nunca su NIF.

  Ojo con el marcador: en las **8** operaciones de
  `/v1/accounts/{account}/companies/{company}` —los NIF de la cuenta—
  `{company}` es el **recurso** y no el eje, así que ahí se escribe siempre. La
  CLI las distingue por el path, nunca por el nombre del parámetro.

  Una sola ventana de rotura: ver https://docs.factuarea.com/docs/changelog/axis-and-payload-breaking-window

  Esa entrada anuncia la rotura **entera** de la v1 —el re-anclaje de los
  recursos al eje de empresa y el cambio de payload que viaja con él: la fecha
  de cobro renombrada (`paid_at` → `paid_on`) y los importes, que pasan de
  número a cadena— como **una sola rotura en una sola ventana**. No son dos
  anuncios ni dos migraciones: quien adapte su integración una vez, la adapta
  entera. La entrada la publica el portal de documentación, que va después de
  este trabajo; esta nota solo la referencia y no la reproduce.

- **El modelo de cuentas: el vale de la cuenta se retira y lo sustituye el
  traspaso de NIF.** Las tres operaciones de `account claim-tokens` desaparecen
  del árbol y cada una tiene su pareja:

  | Antes (retirada) | Ahora |
  | --- | --- |
  | `factuarea account claim-tokens accept` | `factuarea account nif-transfers accept` |
  | `factuarea account claim-tokens create` | `factuarea account nif-transfers create` |
  | `factuarea account claim-tokens list`   | `factuarea account nif-transfers list` |

  `create` y `accept` son irreversibles y nombran la cuenta como último
  argumento: se escribe como argumento posicional, `--account` no la rellena. Se
  retiran además, sin pareja, las seis operaciones de impuestos de empresa
  `taxes create`, `taxes update`, `taxes delete`, `taxes set-default`,
  `taxes set-default-for-document` y `taxes toggle`. En total, **9 bajas** (las 3 de `claim-tokens`, que tienen
  pareja, y las 6 de impuestos, que no) y **36 altas**; son retiradas y altas
  del árbol, no renombres: el árbol pasa de 481 a **508** comandos (**432** del eje de empresa,
  **60** del de cuenta, **6** de cuentas gestionadas, **5** de provisión raíz y
  **5** de catálogos e identidad).

  Una sola ventana de rotura: ver https://docs.factuarea.com/docs/changelog/axis-and-payload-breaking-window

  Novedades del modelo de cuentas: https://docs.factuarea.com/docs/changelog/account-model

### Añadido

- **Tres formas de decir la empresa, y una de no decirla**, para que la
  mitigación esté en el mismo sitio que la rotura:

  ```bash
  # Forma larga: la empresa como primer argumento posicional.
  factuarea invoices show acme_co inv_01931b3e --json

  # La misma, con la flag persistente --company (vale en cualquier comando del árbol).
  factuarea invoices show --company acme_co inv_01931b3e --json

  # Forma corta: si tu credencial alcanza UNA sola empresa, no escribes la empresa.
  factuarea invoices show inv_01931b3e --json
  ```

  La ayuda larga (`--help`) de todo comando con eje termina enseñando las dos
  formas y avisando de la tercera:

  ```
  Forma canónica:  factuarea invoices show [company] <invoice>
  Forma corta:     factuarea invoices show <invoice> --company <company>
  Si tu credencial alcanza una sola empresa, ni siquiera hace falta --company: se resuelve sola.
  ```

- **Resolución automática cuando la credencial alcanza un solo NIF**, tercer
  eslabón de una cadena de cuatro: argumento posicional → flag persistente
  `--company` → el ámbito de la credencial (`GET /v1/me`, campo `data.scope`)
  cuando alcanza **una sola** empresa → error accionable. El valor resuelto se
  recuerda durante esa invocación y **jamás se escribe en disco**: un valor
  persistido sobreviviría a la rotación de la clave o al cambio de perfil, y
  acabarías operando en silencio sobre una empresa fuera de tu ámbito. No
  existe `FACTUAREA_COMPANY` ni clave de empresa en `config.toml`, y su
  ausencia es una decisión, no un olvido.

- **Errores de uso accionables**, por stderr, con código de salida `2` y antes
  de ejecutar la operación. Cuando la credencial alcanza varias empresas, el
  mensaje enumera el ámbito —`id` a la izquierda, que es lo que la flag come;
  NIF y nombre a la derecha, que es lo que tú reconoces— para que la orden
  siguiente se copie y se pegue:

  ```console
  $ factuarea invoices show inv_01931b3e
  Error: tu credencial alcanza 2 empresas y no elijo por ti; pasa una como argumento posicional (<company>) o fíjala con --company:
    --company cmp_01931b3e7a2c   B12345678 — Acme Sillas SL
    --company cmp_01934c8d2e5f   B87654321 — Nordic Muebles SL
  ```

  Aportar la empresa por las dos vías a la vez también es error de uso: la CLI
  no elige por ti. Y en las operaciones irreversibles que actúan sobre la
  empresa **entera**, `--company` no la rellena a propósito, porque confirmar
  sobre un identificador que no has escrito no confirma nada.

- **El hueco de la empresa se publica aparte para los agentes**:
  `factuarea commands --json` lo declara en `optional_args`
  (`{"company": "--company"}`), sin mover el orden ni los nombres de `args`.

- **Superficie nueva del contrato del eje: 17 operaciones** respecto al contrato
  de 469 (15 del eje de cuenta —`members`, `invitations`, `nif-transfers`,
  `owner transfer`, `usage`, `module-access`—, más
  `companies issuing-readiness` y `recurring-invoices bulk-status`), que con 5
  bajas dejó 481. Encima van las **36 altas** del modelo de cuentas (cuentas
  gestionadas, webhooks y request logs de cuenta, entre otras; 481
  + 36 − 9 = 508). Es superficie **añadida**: no consume ventana de rotura, y
  ya está en el árbol de comandos.

- **Las cinco operaciones de API keys se mudan al eje de cuenta.** Desaparecen
  `factuarea companies api-keys {list,create,show,revoke,rotate-secret}` y las
  publica `factuarea account api-keys …` sobre `/v1/accounts/{account}/api-keys`:
  una clave alcanza una cartera, no una empresa suelta.

- **El devloop y el arranque de sesión se re-anclan al contrato.** `listen`,
  `trigger` y la comprobación de `login` consultaban rutas planas que la v1 ya no
  declara: la identidad de la credencial pasa de `/v1/account` a `/v1/me` (y se
  lee del propio contrato embebido, no de un literal), y el feed de eventos y los
  fixtures de `trigger` cuelgan ya de `/v1/companies/{company}/…`, resolviendo la
  empresa por la MISMA cadena de precedencia que el árbol generado.

- **El eje de cuenta tiene su propia flag, `--account`**, persistente como
  `--company`. Rellena el `{account}` de `/v1/accounts/{account}/…` y hace opcional
  su posicional: `factuarea account members list --account <account>`. Precedencia:
  posicional → `--account` → solo en las lecturas, la cuenta propia de tu credencial
  (`GET /v1/me`, `data.account.id`; se recuerda por invocación y jamás se escribe
  en disco). **Las escrituras no deducen la cuenta**: sin posicional ni `--account`
  terminan con error de uso (código `2`) sin enviar nada, y el mensaje nombra la
  cuenta de tu credencial. En las irreversibles cuyo último parámetro es la propia
  cuenta (`account nif-transfers create|accept`, `account owner transfer`) ni la
  flag vale. En `managed-accounts` la cuenta es el recurso y se escribe siempre;
  las rutas raíz de provisión e importación no llevan cuenta, y `--company` nunca
  rellena la cuenta. `factuarea commands --json` lo declara en `optional_args`
  (`{"account": "--account"}`).

- **Grupos nuevos**: `managed-accounts` (`list`, `create`, `show`, `access-level`,
  `plan`, `management end`, `claim-tokens create` —el reemisor del vale de la
  cuenta GESTIONADA, no el vale retirado de la cuenta propia— y `imports
  {create,preview,template}`, con ficheros por `--file-accounts_file` y
  `--file-customers_file` y las opciones por `-d`), `account webhooks` (con
  `deliveries`), `account request-logs`, `account nif-transfers` y la hoja
  `account provisioning-usage`.

[Unreleased]: https://github.com/factuarea/factuarea-cli/compare/v0.9.0...HEAD
[0.9.0]: https://github.com/factuarea/factuarea-cli/compare/v0.8.0...v0.9.0
