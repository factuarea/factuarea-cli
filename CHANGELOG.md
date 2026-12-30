# Changelog

Todo cambio reseñable de la CLI de Factuarea se anota aquí. El formato sigue
[Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y el versionado,
[SemVer](https://semver.org/lang/es/): mientras la CLI está en `0.x` una rotura
viaja en una `minor`, y `1.0.0` queda reservado para la GA de la API pública
(ver [`docs/RELEASING.md`](docs/RELEASING.md)).

Este fichero arranca con la ventana de rotura del eje de empresa; las etiquetas
anteriores (hasta `v0.4.0`) no tienen entrada aquí.

## [Unreleased]

## [0.18.0] - 2026-12-30

`internal/spec/openapi.json` embebe el contrato v1 con **la actividad de los
gastos, la parte del IVA que se deduce y los precios por tramos**: **1348
operaciones** en **1079 paths** (sha256 `03f197f4…fa5a`, digest canónico
`45e32dd3…4582`), y `internal/cmd/resources_gen.go` se ha regenerado desde él.
Frente a la `0.17.0` (1346 operaciones en 1077 paths) son **dos comandos nuevos** y
ninguno retirado, renombrado ni movido de ruta. El árbol queda en 1262 operaciones
del eje de empresa, 69 del eje de cuenta, 6 de cuentas gestionadas, 6 rutas raíz de
provisión e importación y 5 catálogos e identidad de raíz
(1262 + 69 + 6 + 6 + 5 = 1348).

### Añadido

- **`company-activities list`**: las actividades económicas de la empresa, con las
  archivadas al final y sin paginación. `vat_deduction` (`full` o `none`) dice si el
  IVA de sus gastos se puede deducir. Las actividades se gestionan en la aplicación.
  Scope `purchase_invoices:read`.
- **`account document-overage`**: los documentos por encima del cupo del plan de cada
  NIF de la credencial, con su cupo, el precio de cada uno y el importe pendiente de
  liquidar. Cada NIF tiene su propio cupo y su propia ventana anual.
- **La actividad de un gasto.** `purchase-invoices create` y `update` aceptan
  `--activity-id` (y `--null-activity-id`) o `--is-common-expense` (y
  `--null-is-common-expense`) para un gasto común a varias actividades. Son
  excluyentes: al editar, poner una quita la otra.
- **Deducir solo una parte del IVA de una línea.** `lines[].vat_deductible_percentage`,
  de 0 a 100, en `purchase-invoices create` y `update`. Como `lines` es una lista de
  objetos, va con el cuerpo completo (`-d` o `--data-file`).
- **Filtros.** `purchase-invoices list` acepta `--activity_id` (el UUID de la actividad,
  o `none` para los gastos sin actividad que tampoco son comunes) e
  `--is_common_expense` (`true` o `false`). Una actividad ajena o inexistente da una
  página vacía, no un error.
- **Códigos `422`** al crear y editar un gasto: `common_vat_percentage_required` (el
  gasto es común, alguna línea no lleva su porcentaje y el año no tiene uno),
  `vat_deductibility_conflict` (`vat_deductible` y `vat_deductible_percentage` se
  contradicen en una línea) y `business_rule_violation` con subcódigo
  `invalid_expense_activity` (actividad archivada, o enviada junto a
  `is_common_expense: true`). Terminan con el código de salida `5`, como cualquier
  error de validación.

  ```bash
  factuarea company-activities list acme_co --json
  factuarea purchase-invoices update acme_co <gasto> --activity-id <actividad>
  factuarea purchase-invoices list acme_co --is_common_expense true --paginate --json
  ```

### Cambiado

- **El gasto publica su actividad.** Las respuestas que devuelven un gasto
  (`purchase-invoices show`, `list`, `create`, `update`, `attach-file`, `mark-paid`,
  `find-by-external-id`, `pending` y `overdue`) y los eventos y entregas de webhook que
  lo llevan añaden `activity_id`, `is_common_expense` y `common_vat_percentage` (de solo
  lectura) y, en cada línea, `vat_deductible_percentage`. En la línea, `null` significa
  que nadie indicó un porcentaje y decide `vat_deductible`: no equivale a `100`.
- **Precios por tramos.** `account billing` añade `document_overage`; el estado de las
  plazas de NIF adicionales, `pricing`; y sus previsualizaciones, el desglose por
  tramos. Las cuentas gestionadas añaden `welcome_offer`, y sus previsualizaciones de
  alta y de cambio de plan, `pricing_model` (`plan` o `graduated`).
- **Evento de cuenta `account.document_quota_threshold_crossed`**, que aceptan
  `account webhooks create`, `update` y `test`.
- **Una línea sin `vat_deductible` ni porcentaje toma lo que propone la actividad del
  gasto.** Sin actividad ni marca de común se sigue deduciendo entera, salvo que la
  empresa tenga actividades activas y todas estén exentas (`vat_deduction` `none`):
  entonces un gasto nuevo no deduce nada de su IVA.
- **`purchase-invoices update` acepta un campo de solo lectura con el valor que ya
  tiene** (`common_vat_percentage`, `documented_without_invoice` y `source_document`):
  se puede leer un gasto y reenviarlo. Cambiarlo responde `400` `parameter_unknown`.

### Corregido

- **`--deductible-percentage` es el porcentaje del IRPF**, no el del IVA, como decía el
  contrato embebido: alimenta la casilla `[02]` del Modelo 130 y vale para el gasto
  entero. El del IVA es `lines[].vat_deductible_percentage`. El comportamiento no cambia.

## [0.17.0] - 2026-12-28

`internal/spec/openapi.json` embebe el contrato v1 con **CRM y leads**: **1346
operaciones** en **1077 paths** (sha256 `b5d42f66…f27d`, digest canónico
`850803e9…6e58`), y `internal/cmd/resources_gen.go` se ha regenerado entero desde
él. Frente a la `0.16.0` (1168 operaciones en 924 paths) son **178 comandos
nuevos** y ninguno retirado, renombrado ni movido de ruta. El árbol queda en 1261
operaciones del eje de empresa, 68 del eje de cuenta, 6 de cuentas gestionadas, 6
rutas raíz de provisión e importación y 5 catálogos e identidad de raíz
(1261 + 68 + 6 + 6 + 5 = 1346).

### Añadido

- **CRM y leads: 177 comandos**, en `factuarea crm …` (26 grupos) y
  `factuarea contacts lead …`. Un Lead es un contacto con el rol `lead`: no
  necesita NIF y nunca es a la vez cliente. Todos usan el eje de empresa y
  responden también con una clave de pruebas (`fact_test_`).

  | Grupo | Comandos | Plan |
  | --- | --- | --- |
  | `contacts lead` | `show`, `update`, `assign`, `change-stage`, `qualify`, `disqualify`, `reopen`, `record-consent`, `history`, `stats`, `bulk-update`, `export`, `erasure-preview` | Esencial |
  | `crm activities` | `list`, `show`, `create`, `create-original`, `update`, `change-status`, `comment`, `log-email`, `response-sla`, `stats` | Esencial |
  | `crm activities attachments` | `show`, `upload`, `delete` | Esencial |
  | `crm capture-forms` | `list`, `show`, `prepare-save`, `save`, `save-original`, `publish`, `reauthorize`, `rotate-access`, `metrics`, `metrics-summary` | Esencial |
  | `crm capture-submissions` | `list`, `show`, `create`, `replay` | Esencial |
  | `crm contact-people` | `list`, `show`, `create`, `update`, `archive`, `options`, `duplicates`, `merge-preview`, `merge`, `normalization-preview`, `set-relationships`, `interactions` | Esencial |
  | `crm task-links` | `list`, `create`, `update`, `unlink`, `availability` | Esencial |
  | `crm documents` | `list`, `show`, `upload`, `download`, `rename`, `link`, `replace-version`, `archive`, `restore`, `restore-original`, `share`, `revoke-share`, `invoice-original` | Esencial |
  | `crm configuration` | `list`, `options`, `save-field-definition`, `save-field-option`, `archive-field-definition`, `show-field-values`, `preview-field-values`, `replace-field-values`, `export-field-values`, `enable-contact-lifecycle` | Esencial |
  | `crm imports` | `preview`, `show`, `apply`, `apply-original`, `recovery-preview` | Esencial |
  | `crm entity-exports` | `create`, `show`, `download` | Esencial |
  | `crm make-webhooks` | `prepare`, `attach`, `detach`, `show-delivery` | Esencial |
  | `crm access` | `context`, `credential-context` | Esencial |
  | `crm access-policies` | `set` (`list`: Profesional) | Esencial |
  | `crm opportunities` | `list`, `show`, `create`, `create-original`, `update`, `move-stage`, `move-stage-original`, `close`, `reopen`, `set-participants`, `bulk-update`, `export`, `timeline`, `trend`, `health` | Profesional |
  | `crm opportunities lines` | `add`, `update`, `remove`, `replace` (y sus `*-original`), `totals`, `quote-preview` | Profesional |
  | `crm opportunities documents` | `list`, `candidates`, `link`, `unlink`, `create-quote`, `convert-quote-to-invoice`, `financial-summary` | Profesional |
  | `crm pipelines` | `list`, `show`, `create`, `update`, `archive-preview`, `archive` | Profesional |
  | `crm pipelines stages` | `save`, `reorder`, `archive`, `save-health-configuration` | Profesional |
  | `crm pipelines loss-reasons` | `save` | Profesional |
  | `crm stage-playbooks` | `show`, `create`, `update`, `publish` | Profesional |
  | `crm forecast` | `show`, `series` | Profesional |
  | `crm insights` | `funnel`, `stage-flow`, `stalled` | Profesional |
  | `crm insights exports` | `create`, `show`, `download` | Profesional |
  | `crm sales-goals` | `list`, `create`, `update`, `archive`, `progress`, `series`, `breakdown`, `drill-through` | Profesional |
  | `crm sales-teams` | `list`, `show`, `create`, `update`, `set-member`, `archive` | Profesional |
  | `crm saved-views` | `list`, `show`, `records`, `create`, `update`, `delete`, `export`, `show-export`, `export-receipt`, `create-receipt`, `update-receipt`, `delete-receipt` | Profesional |

  El plan de la columna es el mínimo. Sin él la API responde `403`
  (`module_not_in_plan` o `feature_not_available_in_plan`).

- **`automations stats show`**: estadísticas de las ejecuciones.
- **Consultar el resultado de una escritura sin respuesta.** Los comandos
  `*-original` son lecturas: no piden `--live`, y reciben en `--idempotency-key`
  la clave de la escritura original y en `--original_body_sha256` el hash del
  cuerpo enviado, que es el que imprime `--dry-run`.
- **Duración de las actividades.** `crm activities create` y `update` reciben
  `--duration-minutes` en llamadas, reuniones y notas.
- **Exportaciones.** `crm saved-views export` y `crm entity-exports create` no
  piden `--live` y aceptan `--idempotency-key`.
- **Irreversibles.** `crm capture-forms rotate-access`, `crm saved-views delete`
  y `crm opportunities documents convert-quote-to-invoice` piden
  `--confirm <id del recurso>` sin terminal interactiva.
- **Filtros de objetivos.** `crm sales-goals list` y `drill-through` reciben
  `--filters` como pares `clave=valor` (`--filters status=archived`).
- **`commands --json`** anuncia las cabeceras que un comando necesita como flags
  (`--idempotency-key`, `--x-crm-save-attempt`).

### Cambiado

- **`contacts create` ya no exige `--name`.** La API lo sigue pidiendo salvo para
  un Lead del que se envía correo, teléfono o móvil.
- **`quotes create`, `proformas create` y `delivery-notes create` ya no exigen
  `--client-id`.** Admiten `--recipient.kind` y `--recipient.id`.
- **Comandos existentes con flags o valores nuevos.**
  - `contacts list` y `search` ganan los filtros de Lead (`--lead_status`,
    `--lead_stage`, `--lead_lifecycle`, `--owner_id`, `--lead_source`,
    `--has_owner`); `contacts stats`, los mismos salvo `--has_owner`.
  - `contacts assign-contact-role` gana los datos fiscales, la dirección y los
    perfiles de cliente y de proveedor.
  - `--expected-document-revision` y `--expected-recipient-version` en `create` y
    `update` de `quotes`, `proformas` y `delivery-notes`, y en
    `delivery-notes mark-delivered`.
  - `delivery-notes create` y `update` ganan `--delivery-purpose`; `convert` de
    presupuestos, proformas y albaranes, `--document-promotion-json`;
    `sales-orders create`, `--prices-include-tax`; `quotes accept`,
    `--acceptance-method`.
  - `tasks create` y `tasks entity-links create` aceptan `opportunity`.
  - `tax-reports generate-130` gana `--cifra-negocios-referencia-centimos`.
  - `account webhooks` (`create`, `update`, `test`) y `webhook-endpoints`
    (`create`, `update`, `test-event`) aceptan los 21 eventos de CRM y leads.
  - `account api-keys create` acepta los scopes del CRM.
  - `webhook-endpoints test-event` ya no ofrece en `--type` los tres eventos
    `mandate.*`, que no se podían suscribir.

### Corregido

- **Filtros `nombre[clave]=valor`.** `--metadata` en los listados (`invoices`,
  `quotes`, `proformas`, `delivery-notes`, `recurring-invoices`,
  `purchase-invoices` y `products`) y `--invoice_lines` en
  `sales-orders serving-plan` se enviaban como un solo parámetro `nombre=valor`,
  que no es la forma del contrato. Ahora se escriben como pares `clave=valor`
  (`--metadata erp=A-1`) y viajan como `metadata[erp]=A-1`.

## [0.16.0] - 2026-12-23

`internal/spec/openapi.json` embebe el contrato v1 con **banca, tesorería y pagos
PSD2**: **1168 operaciones** en **924 paths** (sha256 `e84ff704…f183`, digest
canónico `b2e1882e…2f16`), y `internal/cmd/resources_gen.go` se ha regenerado
entero desde él. Frente a la `0.15.0` (1022 operaciones en 815 paths; la `0.15.1`
y la `0.15.2` no cambian el contrato) son **146 comandos nuevos** y ninguno
retirado, renombrado ni movido de ruta; **8 comandos existentes** ganan flags,
campos o valores. El
árbol queda en 1083 operaciones del eje de empresa, 68 del eje de cuenta, 6 de
cuentas gestionadas, 6 rutas raíz de provisión e importación y 5 catálogos e
identidad de raíz (1083 + 68 + 6 + 6 + 5 = 1168). Los 146 nuevos cuelgan del eje
de empresa y van en el manifiesto de `factuarea commands --json`, con su
`required_scope` y sus marcas. **Conectar con el banco y ordenar pagos
desde él todavía no están disponibles**: sus comandos existen, pero la API responde
`422` (`provider_not_released` y `bank_payment_not_released`). El resto funciona ya
en producción.

### Añadido

- **Banca, tesorería y pagos: 146 comandos en 31 grupos**, en once familias.
  Ninguna responde con una clave de pruebas (`fact_test_`).

- **Cuentas bancarias y cuenta de cobro: 11 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Cuentas | `bank-accounts` | `list`, `show` | `bank_accounts:read` |
  | Cuentas | `bank-accounts` | `create`, `update`, `archive`, `set-default` | `bank_accounts:write` |
  | Cuenta de cobro | `collection-account-assignments` | `list` | `bank_accounts:read` |
  | Cuenta de cobro | `collection-account-assignments` | `invoice-assign`, `invoice-remove`, `series-assign`, `series-remove` | `bank_accounts:write` |

- **Extractos e importación: 5 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Extractos | `bank-statements` | `list`, `show` | `bank_transactions:read` |
  | Importación | `bank-statements` | `import-preview`, `import-confirm` | `bank_transactions:write` |
  | Extractos | `bank-statements` | `delete` | `bank_transactions:write` |

- **Movimientos y adjuntos: 12 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Movimientos | `bank-transactions` | `list`, `show` | `bank_transactions:read` |
  | Movimientos | `bank-transactions` | `create-manual`, `update`, `delete-manual`, `ignore`, `restore`, `split` | `bank_transactions:write` |
  | Adjuntos | `bank-transaction-attachments` | `list`, `download` | `bank_transactions:read` |
  | Adjuntos | `bank-transaction-attachments` | `upload`, `delete` | `bank_transactions:write` |

- **Exportación y posición: 2 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Exportar movimientos | `bank-transactions` | `export` | `bank_transactions:export` |
  | Posición | `bank-position` | `show` | `bank_balances:read` |

- **Conexiones con el banco: 11 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Bancos | `bank-institutions` | `list` | `bank_connections:read` |
  | Conexiones | `bank-connections` | `list`, `show` | `bank_connections:read` |
  | Conexiones | `bank-connections` | `sync` | `bank_connections:write` |
  | Conexiones | `bank-connections` | `reauthorize`, `revoke` | `bank_connections:connect` |
  | Autorizaciones | `bank-connection-authorizations` | `show` | `bank_connections:read` |
  | Autorizaciones | `bank-connection-authorizations` | `create` | `bank_connections:connect` |
  | Cuentas enlazadas | `bank-connection-accounts` | `list` | `bank_connections:read` |
  | Cuentas enlazadas | `bank-connection-accounts` | `link`, `unlink` | `bank_connections:write` |

- **Conciliación: 8 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Vista previa | `bank-reconciliations` | `preview` | `bank_transactions:read` |
  | Propuestas y asignaciones | `bank-transactions` | `reconciliation-suggestions`, `allocations` | `bank_transactions:read` |
  | Conciliar y deshacer | `bank-transactions` | `reconcile`, `unreconcile`, `reconciliation-suggestions-dismiss` | `bank_transactions:write` |
  | Por lotes | `bank-reconciliation-batches` | `show` | `bank_transactions:read` |
  | Por lotes | `bank-reconciliation-batches` | `create` | `bank_transactions:write` |

- **Reglas y captura de gastos: 13 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Reglas | `bank-rules` | `list`, `show` | `bank_transactions:read` |
  | Reglas | `bank-rules` | `create`, `update`, `delete`, `reorder` | `bank_transactions:write` |
  | Reglas propuestas | `bank-rule-proposals` | `list` | `bank_transactions:read` |
  | Reglas propuestas | `bank-rule-proposals` | `accept`, `dismiss` | `bank_transactions:write` |
  | Captura | `bank-transactions` | `suggestions` | `bank_transactions:read` |
  | Captura | `bank-transactions` | `categorize`, `suggest-categories`, `create-expense` | `bank_transactions:write` |

- **Detección y préstamos: 19 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Hallazgos | `bank-detection-findings` | `list`, `show` | `bank_transactions:read` |
  | Hallazgos | `bank-detection-findings` | `confirm`, `dismiss` | `bank_transactions:write` |
  | Traspasos propios | `bank-internal-transfers` | `list`, `show` | `bank_transactions:read` |
  | Liquidaciones | `bank-settlement-groups` | `list`, `show` | `bank_transactions:read` |
  | Pagos de impuestos | `tax-report-payments` | `list`, `show` | `bank_transactions:read` |
  | Préstamos | `bank-loans` | `list`, `show`, `schedule-preview`, `installments list` | `bank_transactions:read` |
  | Préstamos | `bank-loans` | `create`, `update`, `archive`, `early-repayment`, `installments update` | `bank_transactions:write` |

- **Tesorería: 29 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Resumen y previsión | `treasury-overview` | `show` | `treasury:read` |
  | Resumen y previsión | `treasury-forecast` | `show` | `treasury:read` |
  | Informes | `treasury-reports` | `budget-vs-actual`, `real-vs-forecast`, `unreconciled-aging` | `treasury:read` |
  | Informes | `treasury-reports` | `position` | `bank_balances:read` |
  | Escenarios | `treasury-scenarios` | `list`, `show` | `treasury:read` |
  | Escenarios | `treasury-scenarios` | `create`, `update`, `delete` | `treasury:write` |
  | Presupuestos | `treasury-budgets` | `list`, `show` | `treasury:read` |
  | Presupuestos | `treasury-budgets` | `create`, `update`, `delete` | `treasury:write` |
  | Partidas previstas | `treasury-scheduled-items` | `list`, `show` | `treasury:read` |
  | Partidas previstas | `treasury-scheduled-items` | `create`, `update`, `delete` | `treasury:write` |
  | Alertas | `treasury-alert-rules` | `list`, `show` | `treasury:read` |
  | Alertas | `treasury-alert-rules` | `create`, `update`, `delete` | `treasury:write` |
  | Recurrencias | `treasury-detected-recurrences` | `list` | `treasury:read` |
  | Recurrencias | `treasury-detected-recurrences` | `dismiss`, `restore` | `treasury:write` |

- **Remesas y mandatos SEPA: 30 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Identificadores de acreedor | `sepa-creditor-identifiers` | `list` | `sepa_mandates:read` |
  | Identificadores de acreedor | `sepa-creditor-identifiers` | `create`, `archive` | `sepa_mandates:write` |
  | Mandatos | `sepa-mandates` | `list`, `show`, `pdf`, `evidence`, `signature-link` | `sepa_mandates:read` |
  | Mandatos | `sepa-mandates` | `create`, `delete`, `confirm-b2b`, `record-evidence`, `revoke` | `sepa_mandates:write` |
  | Enlace de firma | `sepa-mandates` | `signature-link-generate`, `signature-link-regenerate`, `signature-link-revoke`, `signature-link-send` | `sepa_mandates:write` |
  | Remesas | `sepa-batches` | `list`, `show`, `download-file` | `sepa_batches:read` |
  | Remesas | `sepa-batches` | `create`, `delete`, `add-items`, `remove-item`, `update-item` | `sepa_batches:write` |
  | Emisión y devoluciones | `sepa-batches` | `issue`, `mark-sent`, `close`, `cancel`, `status-report` | `sepa_batches:write` |

- **Pagos PSD2: 6 comandos.**

  | Tema | Grupo | Comandos | Scope |
  | --- | --- | --- | --- |
  | Consulta | `bank-payments` | `list`, `show`, `verify-payees` | `bank_payments:read` |
  | Órdenes | `bank-payments` | `create`, `approve`, `cancel` | `bank_payments:write` |

- **Irreversibles.** 27 de los comandos nuevos lo son y piden
  `--confirm <id del recurso>` cuando no hay terminal interactiva. Los dos que
  actúan sobre la empresa entera (`bank-payments create` y
  `bank-reconciliation-batches create`) exigen además la empresa como argumento
  posicional: `--company` no la rellena.
- **`Idempotency-Key` en los pagos.** `bank-payments create` y `approve` la
  envían siempre: la CLI genera una por llamada y `--idempotency-key` fija la
  tuya. Para repetir un pago que se cortó, reutiliza la misma.
- **Subidas y descargas.** `bank-statements import-preview` y `import-confirm`,
  `bank-transaction-attachments upload` y `sepa-batches status-report` suben el
  fichero con `--file-file`; `bank-loans create` y `schedule-preview` aceptan el
  cuadro en CSV con `--file-schedule_file`, que es opcional. `bank-transactions
  export`, `bank-transaction-attachments download`, `sepa-batches download-file`
  y `sepa-mandates pdf` descargan con `-o`.
- **Scope privilegiado.** Los comandos de pagos y los de conectar un banco
  (`bank_payments:read`, `bank_payments:write` y `bank_connections:connect`)
  piden un scope que hay que conceder de forma explícita a la API key: el comodín
  `*` no lo incluye y ningún cliente OAuth de terceros lo obtiene.
- **La dirección del banco llega una sola vez.** `bank-connection-authorizations
  create` y `bank-connections reauthorize` traen `url` solo en la respuesta que
  crea la autorización; al repetir la petición con la misma `Idempotency-Key`
  llega `null`.
- **Remesas que ya no cuadran.** Si `sepa-batches issue` responde
  `sepa_batch_item_invalid` no se emite nada y, con `--json`,
  `error.details.row_errors` dice qué elementos fallan.

### Cambiado

- **Límites de subida.** `contacts import` y `preview-import` admiten hasta 10 MB
  y 25.000 filas de datos (por encima, `import_row_limit_exceeded`: hay que
  dividir el fichero); `products video upload` y `purchase-invoices attach-file`,
  hasta 10 MB (el contrato anterior anunciaba 50 MB).
- **Comandos existentes con flags, campos o valores nuevos.**
  - `purchase-invoices list` gana `--pending_supporting_document`.
  - `purchase-scans convert` gana `--attach-to-purchase-invoice-id`.
  - `contacts create` y `contacts update` ganan `--allow-duplicate-tax-id`.
  - `tasks create` (`--entity-link.type`) y `tasks entity-links create`
    (`--entity-type`) aceptan `bank_movement`.
  - `webhook-endpoints test-event` y `account webhooks test` aceptan en `--type`
    los 43 eventos de banca y tesorería.
- **`--file-<campo>` solo se exige cuando el contrato marca algún fichero como
  obligatorio.** `verifactu representation register` se puede enviar sin
  `--file-document` (un poder con su referencia), y `packs images upload` sin
  fichero llega a la API, que responde con el error.
- **`commands --json` ya no anuncia `--company` donde la flag no rellena.** Las 26
  irreversibles que actúan sobre la empresa entera (24 ya existían) pierden
  `optional_args`: la empresa se escribe como argumento posicional, igual que
  antes. La ejecución de los comandos no cambia.
- **`contacts import` y `preview-import`: el contrato nombra ahora
  `target_roles[]`** la lista de roles. En `-d` siguen valiendo `target_roles` y
  `target_roles[]`, como desde la `0.15.1`.

## [0.15.2] - 2026-12-22

### Arreglado

- **La CLI ya no toca el llavero del sistema si no lo necesita.** Cada orden que
  llamaba a la API escribía y borraba en él una entrada de prueba, también con la
  key en `FACTUAREA_API_KEY`; con el llavero bloqueado, o en un proceso sin él,
  la orden se quedaba colgada. Ahora solo se consulta para leer, guardar o borrar
  una credencial guardada.
- **Un llavero que no responde ya no cuelga la CLI.** A los 5 segundos avisa de
  que está esperando y a los 2 minutos abandona con el aviso de usar
  `FACTUAREA_API_KEY`, sin dejar procesos `security` abiertos. No cambia dónde se
  guardan las credenciales: no hace falta volver a entrar.

## [0.15.1] - 2026-12-22

### Arreglado

- **Los campos de texto de una subida llegan al servidor como se escriben en
  `-d`.** Afectaba a los comandos con `--file-<campo>`:
  - un número salía en notación científica a partir del millón (`1000000` como
    `1e+06`) y perdía cifras por encima de 2^53: una contraseña de certificado
    escrita como número llegaba cambiada;
  - un `null` se enviaba como el texto `<nil>`; ahora no se envía;
  - un booleano salía como `true` o `false`, que `dry_run` de `contacts import`
    y `auto_create_series` de `sales-orders import` rechazan; ahora sale como
    `1` o `0`;
  - una lista o un objeto salían como `[a b]` o `map[...]`, así que no se podían
    pasar `mapping`, `target_roles` ni `options`; ahora van con notación de
    corchetes (`target_roles[0]`, `mapping[Cabecera]`), y un objeto con `]` o un
    salto de línea en una clave viaja como JSON.
- **`target_roles[]` vale en `-d` igual que `target_roles`** en `contacts
  import` y en su vista previa, y sus roles llegan al servidor; con los dos
  nombres a la vez es un error de uso.
- **Un `-d` que no es un objeto JSON es un error de uso (código 2)** en las
  subidas, y no se envía nada; antes `-d null` llegaba a enviar la petición.

## [0.15.0] - 2026-12-19

`internal/spec/openapi.json` embebe el contrato v1 que sirve producción: **1022
operaciones** en **815 paths** (sha256 `e4705dd7…3b4f`), y
`internal/cmd/resources_gen.go` se ha regenerado entero desde él. Frente a la
`0.14.0` (969 operaciones en 774 paths) son **53 comandos nuevos** y ninguno
retirado, renombrado ni movido de ruta; **17 comandos existentes** ganan flags o
campos. Los 53 cuelgan del eje de empresa, y el árbol queda en 937 operaciones de
ese eje, 68 del eje de cuenta, 6 de cuentas gestionadas, 6 rutas raíz de
provisión e importación y 5 catálogos e identidad de raíz (937 + 68 + 6 + 6 + 5 =
1022). Los comandos nuevos ya van en el manifiesto de `factuarea commands --json`,
con su `required_scope` y sus marcas.

### Añadido

- **Autofacturación: 23 comandos.** Facturas que tu empresa emite en nombre de un
  proveedor, con scopes `self_billing:read` y `self_billing:write`.
  - `self-billed-invoices` (12): `create`, `update`, `issue`, `send`, `annul`,
    `delete`, `acceptance` (la decisión del proveedor), `find-by-external-id`,
    `list`, `show`, `pdf` y `verifactu-get`.
  - `self-billing-agreements` (8): el acuerdo con cada proveedor, con `create`,
    `update`, `revoke`, `list`, `show`, `pdf` y `document upload` / `document
    download` para la copia firmada.
  - `self-billing-settings show` y `update`, y `self-billing police-register`, que
    descarga el libro registro de un periodo.
- **Justificantes de compra: 11 comandos** en `purchase-receipts`, para compras a
  particulares sin factura: `create`, `update`, `sign`, `issue`, `void`, `delete`,
  `find-by-external-id`, `list`, `show`, `pdf` e `itp-summary` (el resumen mensual
  del ITP). Scopes `self_billing:read` y `self_billing:write`.
- **VeriFactu: 8 comandos.** `verifactu records xml`, `verifactu events xml` y
  `verifactu records xml-archive` descargan el XML de un registro, el de un evento
  y el archivo firmado de un periodo. `verifactu requirement-remissions`
  (`create`, `preview`, `list`, `show` y `lines`) remite a la AEAT los registros NO
  VERI*FACTU que pide un requerimiento.
- **Logo de los contactos**: `contacts logo upload`, `search`, `accept` y `remove`
  (scope `contacts:write`).
- **Regenerar el enlace público**: `public-link-regenerate` en `invoices`,
  `quotes`, `proformas`, `delivery-notes` y `sales-orders` sustituye el secreto de
  un enlace activo; la URL anterior deja de abrir el documento en el acto.
- **Reembolsos**: `invoices refunds-create` registra la devolución de lo cobrado de
  más en una factura, y `purchase-invoices register-refund` la de un proveedor
  sobre un gasto.

Hay 13 operaciones irreversibles nuevas, que sin terminal interactiva piden
`--confirm <id del recurso>`, y 8 descargas binarias, que se guardan con `-o`:
los PDF de justificantes, facturas autoemitidas y acuerdos, la copia firmada de un
acuerdo, el libro registro y los tres XML de VeriFactu.

### Cambiado

- Facturas de anticipo: `invoices create` y `update` ganan `--is-advance` y
  `--operation-regime` (`general`, `intracomunitaria`, `importacion_exportacion` o
  `isp`), e `invoices list`, `--is_advance` y `--has_pending_advance`. `invoices
  update` gana también los campos de rectificación (`--correction-code`,
  `--correction-nature`, `--correction-reason`, `--correction-type` y
  `--justification`); `invoices corrective`, `--draft`, e `invoices correctives`,
  `--include_drafts`.
- `account request-logs list` y `developers request-logs list` ganan `--source`
  (`api` o `mcp`).
- `products create` y `update` ganan `--barcode`, y `account nif-transfers create`,
  `--accept-offer-package-loss` y `--reduce-seats-on-accept`.
- `series create` y `series find-by-code` aceptan el tipo de documento
  `purchase_receipt`, y `pdf-templates create` y `duplicate`, el `--document-kind`
  `self-billing`. `account webhooks test` y `webhook-endpoints test-event` aceptan
  los eventos de justificantes (`purchase_receipt.issued`, `.voided`) y de
  facturas autoemitidas (`self_billed_invoice.issued`, `.accepted`, `.rejected`,
  `.annulled`).
- `delivery-notes send` ya no exige `--email`.

### Interno

- **La tabla de operaciones generada es un dato estático y la suite de tests parsea
  el contrato una sola vez.** `go test ./... -race` agotaba los 10 minutos de
  `internal/spec` en el CI de macOS. `internal/gen/gen.go` emite ahora la tabla
  como la variable de paquete `generatedOpTable`, sin código de inicialización, y
  `generatedOps()` devuelve una copia superficial; los tests de `internal/spec` y
  de `internal/gen` que solo leen el contrato embebido comparten un único parseo.
  El manifiesto de `factuarea commands --json` no cambia por ello.

## [0.14.0] - 2026-12-02

`internal/spec/openapi.json` embebe el contrato v1 final del ERP omnicanal: **969
operaciones** en **774 paths** (sha256 `a98bde4c…0ee4`), y
`internal/cmd/resources_gen.go` se ha regenerado entero desde él. Frente a la
`0.13.0` (751 operaciones) son **218 comandos nuevos** y ninguno retirado,
renombrado ni movido de ruta; **20 comandos existentes** ganan flags. El árbol
queda en 884 operaciones del eje de empresa, 68 del eje de cuenta, 6 de cuentas
gestionadas, 6 rutas raíz de provisión e importación y 5 catálogos e identidad
de raíz (884 + 68 + 6 + 6 + 5 = 969). Los comandos nuevos ya van en el manifiesto
de `factuarea commands --json`, con su `required_scope` y sus marcas.

### Añadido

- **ERP omnicanal: 217 comandos en 53 agrupaciones.** Pedidos de venta y de
  compra, recepciones de mercancía, almacenes con ubicaciones, traspasos,
  reservas, disponibilidad, transportistas, bultos, devoluciones y escaparate
  con sus credenciales. Usan el mismo eje de empresa que el resto. Los seis
  módulos que los gatean
  (`sales_orders`, `purchase_orders`, `warehouses`, `fulfilment`, `returns` y
  `storefront_api`) van en Avanzado (`integral`) y Enterprise (`enterprise`):
  con otro plan cada comando responde `403` con el código
  `feature_not_available_in_plan`, aunque la credencial lleve el scope. Las
  tiendas online (Shopify y WooCommerce) van en Profesional y solo facturan.
  Hay 47 operaciones irreversibles, que sin terminal interactiva piden
  `--confirm <id del recurso>`, y 16 descargas binarias, que se guardan con `-o`.
  La lista exacta, con su scope y sus marcas, sale de `factuarea commands --json`.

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
  son binarias: se guardan con `-o`. La plantilla es un CSV, o un libro `xlsx`
  con `--format xlsx`. El fichero va por `--file-file` y los campos de texto del
  formulario, por `-d` como objeto JSON plano.

- **Pedidos: plan de servicio, servicio desde varios almacenes y enlace público.**
  - `sales-orders serving-plan` (scope `sales_orders:read`) devuelve lo que falta
    por servir y facturar: por línea, lo pendiente, la reserva, la disponibilidad
    por almacén y las compras en camino, más la vista previa de la factura.
    `--invoice_lines`, `--invoice_series_id`, `--invoice_date` y `--buyer_tax_id`
    simulan la factura; no se reserva, numera ni escribe nada.
  - `sales-orders convert-to-delivery-notes` (scope `sales_orders:transition`,
    irreversible) sirve un pedido desde varios almacenes a la vez: un albarán
    por grupo, todos o ninguno. `groups` es una lista de objetos y va por
    `-d/--data-file`; `lines` de cada grupo asocia el id de la línea del pedido
    con la cantidad que sale de ese almacén.
  - `sales-orders link-contact` vincula el pedido a un contacto de la empresa
    (`--mode existing`, con `--business-contact-id`) o lo crea a partir del
    comprador (`--mode create`), sin cambiar la identidad del comprador.
  - `sales-orders public-link get` y `public-link update` consultan el enlace
    público del pedido y lo revocan, activan, amplían o reinician con `--action`
    (y `--extend-days` para ampliar). `sales-orders activities` lista su actividad.
  - `sales-orders` y `purchase-orders` publican `get-presentation`,
    `list-presentations`, `assign-presentation` y `revise-presentation`: son
    tipos de documento de la biblioteca de plantillas PDF, como las facturas, los
    presupuestos, las proformas y los albaranes. `pdf-templates create` y
    `publish-revision` aceptan `--supported-purposes.sales-order` y
    `--supported-purposes.purchase-order`.

- **Compras y recepciones.**
  - `goods-receipts update` edita la cabecera de una recepción (`--received-on`,
    `--warehouse-id`, `--supplier-delivery-note` y `--notes`) y `goods-receipts
    sheet` descarga su hoja en PDF (scope `pdfs:read`).
  - `purchase-orders receiving-plan` (solo lectura) muestra, en un almacén, lo
    pedido, recibido y pendiente de cada línea y la ubicación sugerida;
    `--warehouse_id` elige el almacén y `--receipt_id` la recepción que se está
    contando. `purchase-orders activities` lista la actividad del pedido.
  - `purchase-reorder-suggestions preview` calcula los borradores de pedido de
    compra que crearía aceptar la reposición, sin escribir nada.
  - `purchase-invoices match candidates`, `match show` y `match unlink` leen
    los pedidos candidatos y el estado del casado de un gasto con su pedido de
    compra, y deshacen el vínculo (`purchase_orders:read`, y `:write` en `unlink`).

- **Devoluciones y traspasos.**
  - `returns origins` lista los albaranes, facturas y pedidos de venta contra los
    que se puede pedir una devolución (`--origin_type` y `--search` los acotan);
    `returns refund-preview` muestra la factura rectificativa que saldría del abono,
    sin emitirla ni reservar número (`--target_invoice_id` fija la factura a
    corregir); `returns pdf` descarga la hoja de devolución (scope `pdfs:read`) y
    `returns send` la envía por correo (irreversible, scope `returns:transition`).
  - `stock-transfers update` edita las notas y el transporte previsto de un
    traspaso (`--notes` y `--transport.*`): despachado, solo cambian el
    seguimiento y la llegada prevista. `stock-transfers lines update` cambia una
    línea en borrador (`--quantity`, `--origin-location-id` y `--note`) y
    `stock-transfers preparation update` guarda la cantidad preparada de cada
    línea (por `-d/--data-file`).

- **Facturas recurrentes y pagos de un gasto.**
  `recurring-invoices unskip` (scope `recurring_invoices:write`) deshace el último
  salto de una factura recurrente: su próxima emisión vuelve a la fecha que tenía.
  `purchase-invoices update-payment` (scope
  `purchase_invoices:transition`) corrige la fecha, la forma de pago, la
  referencia y las notas de un pago vigente de un gasto, sin anularlo.

- **Flags nuevas de comandos que ya existían.**
  - `products create` y `products update`: `--default-warehouse-id`,
    `--reorder-point` y `--reorder-quantity`; `products variants create` y
    `update`: `--reorder-point` y `--reorder-quantity`.
  - `products update-stock` y `products bulk-update-stock`: `--adjustment-reason`,
    `--note` y `--quantity-scope` (y `--warehouse-id` en `update-stock`).
    `products stock-movements list` filtra por `--variant_id`.
  - `delivery-notes list`: `--carrier_id`, `--external_id` y `--fulfilment_status`,
    cada uno con su variante `[in]`.
  - `purchase-invoices list`: `--purchase_order_id`, `--match_status` y
    `--match_status[in]`; `integrations events list`: `--store_id`.
  - `automations rules list`: `--module`; `automations runs list`: `--document`.
  - `contacts create` y `contacts update`: la dirección de entrega
    (`--delivery-address.line-1`, `--delivery-address.line-2`,
    `--delivery-address.postal-code`, `--delivery-address.city`,
    `--delivery-address.province` y `--delivery-address.country-code`).
  - `stripe-autoinvoicing accounts update`: `--corrective-series-id` y
    `--simplified-corrective-series-id`.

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
  (pide además el scope `purchase_orders:write`). `purchase-scans show` acepta
  `--include`.

- **Movimientos de stock de la empresa y opciones nuevas de la segunda ronda.**
  - `factuarea stock-movements list` (scope `products:read`) lista el libro de
    movimientos de toda la empresa, con `--direction`, `--product_id`,
    `--variant_id`, `--warehouse_id`, `--reason` y `--reason[in]`, `--source_type`
    y `--source_type[in]`, `--source_id`, y `--occurred_at[gte]` /
    `--occurred_at[lte]` para acotar un periodo. Es un grupo propio:
    `products stock-movements list` sigue siendo el de un artículo.
  - `carriers create` y `carriers update` admiten `--tax-id` y la dirección del
    transportista (`--address.line`, `--address.postal-code`, `--address.city`,
    `--address.province` y `--address.country`).
  - `purchase-orders close` admite `--reason`, el motivo del cierre.
  - Filtros de listado nuevos: `stock-transfers list` con `--warehouse_id` y
    `--warehouse_id[in]` (origen o destino); `goods-receipts list` con
    `--has_rejections`, `--purchase_order_reference`, `--supplier_delivery_note`
    y las variantes `[contains]` de ambas; `purchase-orders list` con `--delivery`,
    `--invoice` y `--pending`; `sales-orders list` con `--delivery` y
    `--pending`; `returns list` con `--origin_id` y `--sales_order_id`;
    `delivery-notes picking-queue list` con `--list_state` (`open`, `not_started`
    o `all`); `stock-availability list` y `show` con `--for_sales_order`;
    `stock-transfers pdf` con `--copies`; `delivery-notes shipping-label` con
    `--package_ids[]` y `--paper`.
  - Por `-d/--data-file`: `contents` de cada bulto (`delivery-notes packages
    create` y `update`), `rejected_quantity`, `rejection_reason` y
    `rejection_note` de las líneas de `goods-receipts create`, y
    `lines[].destination_location_id` en `stock-transfers receive`.

## [0.13.0] - 2026-11-28

`internal/spec/openapi.json` embebe el contrato v1 de **751 operaciones** en
**596 paths** (sha256 `a0739184…0cbd`) y `internal/cmd/resources_gen.go` se ha
regenerado entero desde él: **15 comandos nuevos** y ninguno retirado,
renombrado ni movido de ruta. El árbol queda en 666 operaciones del eje de
empresa, 68 del eje de cuenta, 6 de cuentas gestionadas, 6 rutas raíz de
provisión e importación y 5 catálogos e identidad de raíz. Cinco comandos
existentes ganan flags y varias respuestas traen campos nuevos.

### Añadido

- **Bienes de inversión.** Seis comandos nuevos bajo `fixed-assets`: `list`,
  `show`, `create`, `update`, `dispose` y `delete`. `list` pagina por cursor
  (`--paginate`) y filtra por `--status` (`draft`, `amortizing`, `amortized` o
  `disposed`; `--status[in]` admite una lista separada por comas), `--asset_type`,
  `--purchase_invoice_id` (los bienes cuyo origen es ese gasto) y `--search`. `create`
  pide `--name`, `--asset-type` (los 13 tipos del libro de bienes de inversión),
  `--in-service-from`, `--depreciation-rate` y `--business-use-percent`. Hace
  falta además `--amortizable-value`, salvo que el bien nazca de la línea de un
  gasto con `--origin.purchase-invoice-id` y `--origin.line-index`: entonces el
  servidor deduce el valor de esa línea y descarta el que envíes.
  `--already-amortized-amount` y `--already-amortized-until` (el año) van
  juntas y recogen lo amortizado antes de Factuarea. Los importes y porcentajes
  (`--depreciation-rate`, `--business-use-percent`, `--amortizable-value`,
  `--already-amortized-amount` y `--sale-amount`) son decimales que el contrato
  admite como número o como texto: la CLI los envía como texto (`--depreciation-rate
  25` viaja como `"25"`), y con `-d` o `--data-file` también valen como número
  JSON. `update` es una edición parcial con esos mismos campos, salvo el
  origen. `dispose` pide `--disposed-on` y `--reason` (`disposal` o `sale`; con `sale`, también `--sale-amount`).
  `dispose` y `delete` son **irreversibles**: sin terminal interactiva piden
  `--confirm <id del bien>`. Un bien con cuotas ya incluidas en un Modelo 130
  presentado no se borra (`422 fixed_asset_has_declared_quotas`): se da de baja.
  Scopes: `purchase_invoices:read` en `list` y `show`, `:write` en `create`,
  `update` y `dispose`, y `:delete` en `delete`.

  ```bash
  factuarea fixed-assets create acme_co --name "Portátil" --asset-type it_equipment \
    --in-service-from 2026-09-01 --depreciation-rate 25 --business-use-percent 100 \
    --amortizable-value 1200
  factuarea fixed-assets dispose acme_co <bien> --disposed-on 2026-12-31 \
    --reason sale --sale-amount 600 --confirm <bien>
  ```

- **Categorías de gasto: alta, renombrado, archivo y filtros.** Cuatro comandos
  nuevos bajo `purchase-invoices expense-categories`: `create` (`--name`),
  `update` (`--name`), `archive` y `restore`, estos dos con la categoría como
  argumento. El nombre es único por empresa sin distinguir mayúsculas y cuenta
  también las archivadas (`422 expense_category_name_taken`). Archivar no
  borra: los gastos conservan su categoría y siguen contando en informes y
  exportaciones, pero una categoría archivada ya no se acepta en altas ni
  ediciones de gasto (`422 expense_category_archived`); repetir `archive`
  responde 200 sin cambios. `purchase-invoices expense-categories` (el
  listado) acepta ahora `--status`: `active` por defecto, `archived` o `all`.
  `purchase-invoices list` acepta `--expense_category_id`: el UUID de la
  categoría o `none` para los gastos sin categoría; una categoría ajena o
  inexistente da una página vacía, no un error. Scope `purchase_invoices:write`
  en los cuatro nuevos.
- **Marca de «presentado» del Modelo 130.** Tres comandos nuevos bajo
  `tax-reports`: `mark-filed` (`--year`, `--quarter`, `--filed-on`),
  `reopen-filed` (`--year`, `--quarter`) y `filings` (`--year` y `--quarter`,
  opcionales). Factuarea no presenta el modelo por ti: la marca es tu
  declaración y lleva la fecha en que lo presentaste, que debe ser posterior al
  último día del trimestre y no futura (`422 tax_report_filing_date_invalid`).
  Marcar un trimestre fija las cuotas de amortización de los bienes hasta
  entonces; reabrirlo las devuelve a recalculables, y solo se puede reabrir el
  último trimestre presentado del año (`422 tax_report_reopen_blocked`). Otros
  códigos: `tax_report_already_filed`, `tax_report_not_fileable` y, en 404,
  `tax_report_filing_not_found`. Scopes: `tax_reports:write` en `mark-filed` y
  `reopen-filed`, y `tax_reports:read` en `filings`.
- **Libros registro del IVA.** Dos comandos nuevos bajo `vat-registers`:
  `summary <book>` (`--year`, `--quarter`, `--accumulated`) y `export <book>`
  (`--year`, `--quarter`, `--file-format`, que vale `xlsx` o `csv`, y `-o` para
  guardar el fichero). `book` es `issued`, `received` o `investment_goods`; otro
  valor responde `422 vat_register_book_invalid`. El fichero va siempre
  acumulado desde el 1 de enero hasta el final del trimestre (o del año, sin
  `--quarter`); el resumen de un trimestre cubre solo ese trimestre salvo con
  `--accumulated true`. Con `xlsx` el libro trae las hojas `EXPEDIDAS`,
  `RECIBIDAS` y `BIENES-INVERSIÓN` (esta, omitida si está vacía) y `book` solo
  se valida; con `csv` exporta únicamente el libro pedido. Una factura emitida
  sin identificación del destinatario responde `422 vat_register_entry_incomplete`.
  Scope `tax_reports:read` en ambos.
- **Ajustes de las cuentas de Stripe y reglas de cobro de suscripciones.**
  `stripe-autoinvoicing accounts update` acepta `--simplified-series-id` (serie
  que numera las simplificadas; `--null-simplified-series-id` la devuelve a la
  de la empresa), `--document-language` (`es`, `en` o `ca`;
  `--null-document-language` la borra), `--cross-border-supply` (`services` o
  `goods`) y `--apply-customer-withholding`. `stripe-autoinvoicing accounts
  charge-rules create` y `update` aceptan `--applies-to-subscriptions` (y
  `--null-applies-to-subscriptions`): con `true`, la regla también se evalúa
  sobre las facturas que Stripe crea para suscripciones; sin ella vale `false`.
  `update` reemplaza la regla entera, así que omitir la flag la devuelve a
  `false`.

### Cambiado

- **El gasto publica su clasificación y sus bienes.** Las respuestas que
  devuelven un gasto (`purchase-invoices show`, `list`, `create`, `update`,
  `attach-file`, `mark-paid`, `find-by-external-id`, `pending` y `overdue`) y el
  `data.object` de los eventos y de las entregas de webhook (`events list` y
  `show`, `webhook-endpoints deliveries list` y `show`) añaden
  `operation_class_source` (`explicit`, `supplier_country` o `default`; `null`
  en los gastos anteriores) y, en cada línea, `fixed_asset` (`null` o el resumen
  del bien). Son campos de salida: la CLI los imprime tal cual.
- **`--operation-class` deja de ser siempre `corriente` por omisión.** Al crear
  un gasto sin ella, la clase se propone por el país y la identidad del
  proveedor: `intracomunitaria` para un proveedor de la UE con NIF-IVA y
  `corriente` para uno español peninsular; sin proveedor, con un proveedor de
  la UE sin NIF-IVA o en Canarias, Ceuta o Melilla, sale `corriente` con origen
  `default`. En `purchase-invoices update`, omitirla conserva la guardada, y
  `--null-operation-class` guarda `corriente` con origen `default`.
- **`lines[].fixed_asset` en el alta y la edición del gasto.** `purchase-invoices
  create` y `update` aceptan en cada línea el bloque `fixed_asset`
  (`asset_type`, `in_service_from`, `depreciation_rate` y `business_use_percent`,
  con `id` para conservar un bien existente al editar). Como `lines` es una
  lista de objetos, va con el cuerpo completo (`-d` o `--data-file`). Reenviar
  `lines` sin el bloque de un bien con `id` lo borra, y un gasto sin `lines`
  conserva sus bienes. Los 422 de dominio de este bloque traen `line_index`, la
  posición de la línea desde 0, y `param` nombra el campo igual que antes.
- **Un gasto con cuotas declaradas no se toca.** Borrar, anular, volver a
  borrador o quitar la línea de un gasto cuyo bien tiene cuotas incluidas en un
  Modelo 130 presentado responde `422 purchase_invoice_has_declared_fixed_asset_quotas`;
  en el borrado en lote figura entre los fallidos.
- **Cambian las cifras del 130 y del 303.** En el 130, la casilla `[02]` suma
  las cuotas de amortización de los bienes afectos sin deducir dos veces su
  base: `tax-reports generate-130` y sus ficheros salen con `[02]` ya sumada y
  sin campos nuevos; el desglose por amortizaciones solo está en la vista
  previa de la aplicación web. En el 303, las líneas de bien de inversión de las
  compras nacionales van a las casillas [30] y [31], y `tax-reports preview`
  publica `totals.baseInversion` y `totals.cuotaInversion`.
- **Excel de facturas de venta.** `invoices export-excel` añade al final de cada
  fila el país, el tipo de identificación, el identificador y la calificación
  del IVA de la contraparte, y los importes del `xlsx` pasan a ser celdas
  numéricas (en `csv` siguen siendo texto con formato español).
- **Campos de salida que llegan con este contrato.** La factura publica
  `document_language` (`es`, `en`, `ca` o `null`) y `recipient` (el destinatario
  de una factura completa emitida sin NIF, o `null`), y los eventos de
  integración admiten valores nuevos de `discard_reason`. No hay flags nuevas
  por ello.

## [0.12.0] - 2026-11-23

`internal/spec/openapi.json` embebe el contrato v1 de **736 operaciones** en
**585 paths** (sha256 `452552e0…c446`), el que sirve producción con la API en
v1.17.79, y `internal/cmd/resources_gen.go` se ha regenerado entero desde él:
**ningún comando nuevo, retirado, renombrado ni movido de ruta**. El árbol
conserva sus recuentos (651 operaciones del eje de empresa, 68 del eje de
cuenta, 6 de cuentas gestionadas, 6 rutas raíz de provisión e importación y 5
catálogos e identidad de raíz). Cambian dos comandos (una flag nueva) y la
forma de la factura y de las reglas de cobro que devuelven los existentes.

### Añadido

- **Causa de exención en las reglas de cobro de Stripe.** `stripe-autoinvoicing
  accounts charge-rules create` y `update` aceptan `--exemption-reason` (y
  `--null-exemption-reason` para enviarla como `null`): la causa de exención
  (`E1` a `E6`) o de no sujeción (`N1`, `N2`) que llevarán las líneas de la
  factura que genere la regla. Solo vale con `--outcome invoice` y `--vat-rate
  0`: con cualquier otro tipo de IVA, sin `--vat-rate`, con `do_not_invoice` o
  con un valor fuera de esa lista responde `422 charge_rule_invalid` con
  `exemption_reason` en `error.param`. Sin ella, las líneas salen a 0 % sin
  causa. `update` reemplaza la regla entera: omitir la flag borra la causa
  guardada. Las reglas que devuelven `charge-rules list`, `create`, `update` y
  `reorder` incluyen `exemption_reason` (`null` si no hay causa).

  ```bash
  factuarea stripe-autoinvoicing accounts charge-rules create acme_co <account> \
    --condition.type metadata_equals --condition.key tipo --condition.value formacion \
    --outcome invoice --concept "Formación" --vat-rate 0 --exemption-reason E1
  ```

### Cambiado

- **La factura publica su cadena de rectificación.** Las respuestas de
  `invoices show`, `list` y de las demás operaciones que devuelven una factura
  (23 en total) añaden tres campos: `superseded_by` (`{id, number}` de la factura rectificativa
  por sustitución que ha reemplazado a esta, o `null`), `credited_amount`
  (lo que las notas de abono de la cadena restan de lo que exige la factura) e
  `inherited_paid_amount` (los cobros registrados en la original que cuentan
  para la rectificativa que la sustituye; ya van incluidos en `paid_amount`).
  Son campos de salida: la CLI los imprime tal cual y no hay flags nuevas.
- **`paid_amount` y `pending_amount` se miden a lo largo de la cadena.** Una
  rectificativa que sustituye a la original suma los cobros de esa original, y
  una original sustituida publica `0.00` en ambos (ya no exige cobro ni vence).
  En una factura viva, `pending_amount = total_to_pay - credited_amount -
  paid_amount`; una nota de abono aplicada publica `0.00`, no un importe
  negativo. El `pending_amount` se mide contra `total_to_pay`, no contra
  `total`.
- **Errores 422 nuevos al registrar un cobro y al recordar.**
  `factuarea invoices payments-create` responde `422 business_rule_violation`
  con subcódigo `invoice_not_payable` (estado que no admite cobros) o
  `invoice_superseded_by_corrective` (original sustituida por una
  rectificativa: el cobro se registra en la rectificativa).
  `factuarea invoices reminder-preview` y `send-reminder` responden `422
  reminder_not_applicable` cuando no hay nada que recordar: la factura ha sido
  sustituida (se recuerda desde la rectificativa) o no queda importe pendiente
  tras sus rectificativas. La CLI los trata como cualquier 422 (código de salida
  y cuerpo del error sin cambios).

## [0.11.0] - 2026-11-23

`internal/spec/openapi.json` embebe el contrato v1 de **736 operaciones** en
**585 paths** (sha256 `cb196fec…45e7`), el que sirve producción, y
`internal/cmd/resources_gen.go` se ha regenerado entero desde él: **22 comandos
nuevos** y ninguno retirado, renombrado ni movido de ruta. El árbol queda en 651
operaciones del eje de empresa, 68 del eje de cuenta, 6 de cuentas gestionadas,
6 rutas raíz de provisión e importación y 5 catálogos e identidad de raíz. Los
eventos `client.*` salen del contrato: ver *Cambiado — rotura*.

### Cambiado — rotura

- **Los cuatro eventos `client.*` desaparecen.** `client.created`,
  `client.updated`, `client.deleted` y `client.metadata_changed` salen del
  enumerado `type` de `factuarea account webhooks test` y de `factuarea
  webhook-endpoints test-event`: `--type client.created` es ahora un error de
  uso (código de salida `2`, antes de enviar nada). Usa `contact.created`,
  `contact.updated` y `contact.deleted`. No hay `contact.metadata_changed`: un
  cambio de metadatos o notas de un contacto llega como `contact.updated`.
  `factuarea listen --events client.created` no falla, pero ya no llegará ningún
  evento así; `factuarea trigger contact.created` no cambia.
- **Identidad fiscal extranjera de un contacto.** La respuesta `alternative_id`
  no lleva `object` (el API nunca lo devolvió) y su `type` es uno de `nif_iva`,
  `passport`, `country_id`, `residence_certificate`, `other_document` y
  `not_registered`; `tax_id_foreign` y `national_id` solo se aceptan de entrada.

### Añadido

- **Packs, promociones, productos en la web y plazas de la cuenta.** Los 22
  comandos nuevos:

  | Grupo | Comandos |
  | --- | --- |
  | `packs` (11) | `list`, `create`, `show`, `update`, `archive`, `restore`, `delete`, `price-breakdown`, `images upload`, `images update`, `images delete` |
  | `promotions` (6) | `list`, `create`, `show`, `update`, `cancel`, `delete` |
  | `products` (1) | `bulk-channels` |
  | `additional-nif-seats` (3) | `status`, `preview`, `update` |
  | `employee-seats` (1) | `update` |

  ```bash
  factuarea packs list acme_co --json
  factuarea promotions show --company acme_co <promotion> --json
  factuarea products bulk-channels acme_co --ids <product>,<product> --channels.web --json
  factuarea additional-nif-seats status --json
  ```

  Los de `packs`, `promotions` y `products` cuelgan de
  `/v1/companies/{company}/…` y llevan la empresa como el resto del árbol;
  piden los scopes `packs:*`, `promotions:*` y `products:write`. Los de plazas
  son del eje de cuenta. `additional-nif-seats update` y `employee-seats update`
  fijan las plazas contratadas (`--contracted-seats`) y son irreversibles: la
  cuenta se escribe siempre como argumento y piden `--confirm`.
- **Identidad fiscal extranjera en la escritura de contactos.** `factuarea
  contacts create`, `update` y `bulk-create` aceptan `alternative_id` (`type`,
  `value`, `country_code`) en el cuerpo, la misma forma que devuelve la lectura,
  de modo que un contacto extranjero se lee y se reenvía tal cual; en `create` y
  `update` también como flags (`--alternative-id.type`, `--alternative-id.value`
  y `--alternative-id.country-code`). Los campos planos `alternative_id_type`,
  `alternative_id_value` y `alternative_id_country_code` siguen valiendo.
- **Productos en la web.** `products create` y `update` aceptan `--slug`,
  `--summary`, `--seo.title`, `--seo.description` y `--channels.web`.
  `products list` filtra por `--channel`, `--slug` y la ventana
  `--updated[gte]`/`--updated[lte]`, y con `--view storefront` devuelve solo lo
  que una tienda puede mostrar; `products show` acepta también `--view`. El
  día para el que se resuelve la promoción se elige con `--date` en `products
  list`, `show`, `search`, `find-by-sku`, `find-by-external-id` y en `variants
  list`, `presentations list` y `configurations list`.
- **Tarifas.** `price-lists list` y `price-lists items list` filtran por
  `--updated[gte]`/`--updated[lte]`. `price-lists resolve` y `resolve-many`
  aceptan `--channel` (`documents` o `web`), `--date` y `--client-id` (el
  contacto con rol de cliente cuya tarifa por defecto se aplica).
- **Plazas de empleados.** `employee-seats cancel` acepta `--deactivate` y
  `--accept-offer-package-loss`, y `employee-seats preview` el valor absoluto
  `--contracted_seats`.
- `stripe-autoinvoicing accounts update` acepta `--email-invoice-to-payer`.
- **Tipos de evento nuevos** en `--type` de `account webhooks test` y de
  `webhook-endpoints test-event`: `product.deleted`, `pack.*` (`created`,
  `updated`, `archived`, `restored`, `deleted`), `promotion.*` (`created`,
  `updated`, `started`, `ended`, `cancelled`, `deleted`) y `price_list.*`
  (`created`, `updated`, `deleted`, `item_updated`, `item_deleted`); en `account
  webhooks test`, además, `account.seats_updated` y
  `account.offer_package_ended`.

### Cambiado

- Máximos publicados de un contacto: `address.line_2` 100 (antes 255),
  `address.postal_code` 10 (20), `alternative_id_value` 50 (100) y
  `bank_accounts[].bic` 11 (20; 8 u 11 caracteres). El servidor ya los aplicaba
  y la CLI no valida longitudes. Un valor más largo responde `422
  invalid_param_value` con el campo en `error.param`: antes `address.line_2` y
  `address.postal_code` daban `500`, y `alternative_id_value` y el BIC daban
  `422` con otro `code` y `subcode` (`alternative_id_value_invalid`,
  `bank_account_bic_invalid`).
- `factuarea contacts find-by-tax-id` acepta el NIF con espacios, guiones o
  puntos; `contacts import` y su simulación normalizan el NIF antes de
  deduplicar e informan `value_too_long` con los máximos nuevos. La
  documentación de `factuarea quotes accept` dice ahora lo que el API ya hacía:
  un presupuesto con la validez vencida se puede aceptar.
- Nueve códigos de error salen del catálogo: `client_has_documents`,
  `client_import_too_large`, `client_requires_tax_identity` y
  `supplier_has_documents` (rutas retiradas el 2026-09-16) y
  `forge_webhook_signature_invalid`, `invalid_pdf_artifact_fingerprint`,
  `invalid_task_reference`, `quote_expired` y `webhook_endpoint_degraded`, que
  el API nunca devolvió. La CLI no los lleva en ningún sitio: nada cambia.

## [0.10.0] - 2026-10-26

`internal/spec/openapi.json` embebe el contrato v1 de **714 operaciones** en
**572 paths** (sha256 `0219a93b…bf14`), y `internal/cmd/resources_gen.go` se
ha regenerado entero desde él: **50 comandos nuevos**, todos en el eje de
empresa, y ninguno retirado, renombrado ni movido de ruta. El árbol queda en
633 operaciones del eje de empresa, 64 del eje de cuenta, 6 de cuentas
gestionadas, 6 rutas raíz de provisión e importación y 5 catálogos e identidad
de raíz.

### Añadido

- **Plantillas PDF y presentación de documentos.** Los 50 comandos nuevos
  cuelgan de `/v1/companies/{company}/…`, así que llevan la empresa como el
  resto del árbol (posicional, `--company` o resolución automática):

  | Grupo | Comandos |
  | --- | --- |
  | `pdf-templates` (16) | `list`, `create`, `find`, `update`, `duplicate`, `archive`, `restore`, `impact`, `publish-revision`, `revision`, `defaults-get`/`defaults-set`, `contact-default-get`/`contact-default-set`, `asset-upload`, `asset-get` |
  | `pdf-commercial-identities` (9) | `list`, `create`, `find`, `update`, `archive`, `restore`, `impact`, `publish-revision`, `revision` |
  | `pdf-template-previews` (1) | `create` |
  | `pdf-artifacts` (4) | `prepare`, `render`, `show`, `download` |
  | `invoices`, `quotes`, `proformas`, `delivery-notes` (16) | `get-presentation`, `assign-presentation`, `list-presentations`, `revise-presentation` |
  | `invoices administrative-revisions` (2) | `index`, `store` |
  | `series` (2) | `get-pdf-template`, `assign-pdf-template` |

  ```bash
  factuarea pdf-templates list acme_co --json
  factuarea invoices assign-presentation acme_co <invoice> --template-id <template> --expected-version 1 --json
  factuarea pdf-artifacts download --company acme_co <artifact> -o factura.pdf
  ```

  La marca de una identidad comercial (`pdf-commercial-identities create` y
  `publish-revision`) admite una versión para fondo oscuro y un tamaño:
  `--configuration.logo-dark-asset-id`,
  `--configuration.brand-image-dark-asset-id`,
  `--configuration.dark-background-fallback` (`silhouette`, por defecto, o
  `plate`) y `--configuration.brand-size` (`small`, `medium` o `large`). En la
  configuración de una plantilla, `branding.size` admite `inherit`, que toma el
  tamaño de la identidad; va en el cuerpo (`-d`/`--data-file`), igual que en la
  identidad sin guardar de `pdf-template-previews create`, que acepta los
  mismos campos.

  `series update` acepta además `--pdf-template-id` o `--null-pdf-template-id`,
  con `--pdf-template-expected-version`. La receta completa está en
  `examples/document-templates.sh`.

- **Aceptar con la presentación revisada.** `quotes accept` y `proformas accept`
  ganan `--presentation-precondition.<campo>` (los siete campos de una vista
  previa `persisted_draft`, obligatorios en la primera captura cuando la
  presentación con revisiones está activa; sin ellos, `428`) y
  `--expected-presentation-uuid` (opcional: cita la captura retenida que has
  revisado; si ya no es la vigente, `409 pdf_presentation_conflict` y nada
  cambia). Con la presentación con revisiones desactivada, se ignoran.

- **Comisiones de Stripe como gasto** (cambio del contrato que la API pública
  sirve desde su v1.17.2, posterior a la v0.9.0 de la CLI).
  `stripe-autoinvoicing accounts update` gana `--fee-expenses-enabled`,
  `--fee-expenses-tax-treatment` (`reverse_charge_eu` o `exempt`) y
  `--fee-expenses-since` (`YYYY-MM`). Activarlo exige el módulo de compras del
  plan y, en la misma petición o ya guardados, el tratamiento y el mes de
  inicio. La cuenta conectada informa además de esos campos y de
  `connection_method` `platform` (la cuenta de Stripe propia), y la composición
  de los payouts gana `refunds_total`, `standalone_fee_total` y `other_total`.

- **Cabeceras condicionales.** Las cabeceras que una operación declara en el
  contrato son flags literales: `--if-match` e `--if-none-match` (esta última
  también cuando la operación declara un `304`). El valor viaja tal cual, con
  sus comillas, y un valor vacío es un error de uso. `--show-etag` escribe
  `etag: <valor>` en stderr sin tocar stdout.

- **Null explícito.** `--null-<campo>` envía `null` en los campos que lo
  admiten. Omitido, `null`, `""`, `[]`, `0` y `false` se distinguen también en
  `-d`/`--data-file`, y los números conservan su literal.

- **Descargas con estado.** Un `200` escribe los bytes exactos en `-o`; un
  `202` imprime el JSON de estado y `retry-after` en stderr sin crear el
  fichero; un `304` es éxito sin salida y sin tocar el fichero existente.
  `pdf-templates asset-get` es dual: según el `Content-Type` de la respuesta
  escribe la imagen o imprime el JSON. Los errores `429`/`503` exponen
  `retry_after`.

### Cambiado

- **Contrato resincronizado con el tipo de plantilla.** Las mismas 714
  operaciones y 572 paths, sin comandos nuevos ni retirados. Las plantillas PDF
  ganan `document_kind` (`commercial` o `transport-document`): `pdf-templates
  create` lo acepta, `list` lo ofrece como filtro y las respuestas lo devuelven.
  Una plantilla nunca cambia de tipo. `duplicate` lo acepta opcional: omitido,
  la copia conserva el tipo, y con `transport-document` sobre una comercial crea
  una plantilla de control nueva que solo copia diseño, letra, colores y marca.
  De control a comercial, o un valor desconocido, es `422`
  `invalid_pdf_template_configuration` con `param` `document_kind`, y sin el
  módulo de documentos de transporte es `403` `feature_not_available_in_plan`.
  `pdf-templates defaults-set` solo admite plantillas
  de control (`transport-document`) en el valor por defecto de los documentos de
  transporte. Trece operaciones declaran ahora `503` reintentable
  (`pdf_engine_unreachable`, con `Retry-After` y sin nada escrito) cuando el
  motor de PDF no responde: `invoices issue`, `invoices send`,
  `quotes send`, `proformas send`, `delivery-notes send`, `quotes accept`,
  `proformas accept`, `invoices substitute-simplified`, `revise-presentation`
  de facturas, presupuestos, proformas y albaranes y la vista previa del
  borrador de factura. Las doce primeras lo necesitan solo para comprobar la
  presentación revisada o construir la revisión. Los fallos terminales del
  motor siguen siendo el `500` `pdf_engine_profile_unavailable`. Las
  descripciones de `tax_rate` y `retention_rate` de las líneas explican la
  elección por `tax_rate_id` o `retention_rate_id` y el `422`
  `parameter_invalid_value` con subcódigo `tax_rate_mismatch` cuando no
  coinciden.
- **FACe sin reintento automático.** `invoices face-submissions submit` y
  `face-submissions cancel` hacen una sola llamada: una transmisión incierta no
  se repite a ciegas. Consulta `invoices face-submissions list` antes de volver
  a enviar.
- Un campo que el contrato reserva (esquema `false`) ya no genera flag, y los
  cuerpos que referencian un esquema con ejemplos ganan sus flags tipados.

## [0.9.0] - 2026-10-17

El artefacto de este repositorio YA viaja con el contrato del eje: `internal/spec/openapi.json` embebe el documento de **664 operaciones** en **534 paths**, el mismo que sirve producción desde el despliegue del 2026-10-17, y `internal/cmd/resources_gen.go` se ha regenerado entero desde él.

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

[Unreleased]: https://github.com/factuarea/factuarea-cli/compare/v0.12.0...HEAD
[0.12.0]: https://github.com/factuarea/factuarea-cli/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/factuarea/factuarea-cli/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/factuarea/factuarea-cli/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/factuarea/factuarea-cli/compare/v0.8.0...v0.9.0
