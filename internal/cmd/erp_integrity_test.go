package cmd

import (
	"slices"
	"testing"
)

// Gate de la superficie de la segunda ronda del ERP (integridad): los filtros y
// campos que el contrato añadió sobre recursos que ya existían, más el listado de
// movimientos de stock de la empresa.
//
// Cada comprobación sale de lo que el generador deriva del spec embebido, sin
// ningún override escrito a mano, y sigue la regla de la CLI:
//   - lo que es un escalar (o lista de escalares) de primer nivel del cuerpo es
//     una opción tipada y se lee en `commands --json` (`body_fields`/`flags`);
//   - lo que vive en una lista de objetos (`contents` del bulto, líneas de la
//     recepción) viaja por `-d/--data-file`: la prueba lee el esquema del cuerpo
//     en `spec.Raw` y exige el campo, sin inventar opciones.
//
// Los ayudantes (`erpManifestByCommand`, `erpRequestBody`…) viven en
// `erp_imports_test.go`.

// erpWaveOperations es el número de operaciones del contrato congelado de la ola
// (851 operaciones en 687 paths): el binario publica un comando por operación.
const erpWaveOperations = 851

// TestERPStockMovementsListIsACompanyCommand — el listado de movimientos de stock
// de la empresa es un grupo propio, con scope fino de lectura de productos y los
// filtros del contrato.
func TestERPStockMovementsListIsACompanyCommand(t *testing.T) {
	got := erpManifestByCommand(t)

	e, ok := got["factuarea stock-movements list"]
	if !ok {
		t.Fatal("factuarea stock-movements list: no está en el manifiesto")
	}
	if opID, _ := e["operation_id"].(string); opID != "public-api.v1.stock_movements.list" {
		t.Errorf("stock-movements list: operation_id = %q", opID)
	}
	if scope, _ := e["required_scope"].(string); scope != "products:read" {
		t.Errorf("stock-movements list: required_scope = %q, quiero products:read", scope)
	}
	if paginated, _ := e["paginated"].(bool); !paginated {
		t.Error("stock-movements list debe ser un listado paginado")
	}
	if mutating, _ := e["mutating"].(bool); mutating {
		t.Error("stock-movements list no debe ser mutador")
	}

	have := manifestFlagNames(e)
	for _, flag := range []string{
		"limit", "starting_after", "direction", "product_id", "warehouse_id",
		"reason", "reason[in]", "source_type", "source_type[in]",
		"occurred_at[gte]", "occurred_at[lte]",
	} {
		if !slices.Contains(have, flag) {
			t.Errorf("stock-movements list: falta el parámetro de consulta --%s", flag)
		}
	}

	// No sustituye al listado por producto: son dos comandos distintos.
	if _, ok := got["factuarea products stock-movements list"]; !ok {
		t.Error("factuarea products stock-movements list: el listado por producto desapareció")
	}
}

// TestERPCarriersExposeTaxIDAndAddress — crear y actualizar un transportista
// llevan el NIF y el domicilio como opciones tipadas de primer nivel.
func TestERPCarriersExposeTaxIDAndAddress(t *testing.T) {
	got := erpManifestByCommand(t)

	for _, command := range []string{"factuarea carriers create", "factuarea carriers update"} {
		e, ok := got[command]
		if !ok {
			t.Errorf("%s: no está en el manifiesto", command)
			continue
		}
		for _, name := range []string{
			"tax-id", "address.line", "address.postal-code", "address.city", "address.province", "address.country",
		} {
			if manifestBodyField(e, name) == nil {
				t.Errorf("%s: el cuerpo ya no expone `--%s`", command, name)
			}
		}
	}
}

// TestERPPurchaseOrderCloseExposesTheReason — cerrar un pedido de compra lleva el
// motivo.
func TestERPPurchaseOrderCloseExposesTheReason(t *testing.T) {
	e, ok := erpManifestByCommand(t)["factuarea purchase-orders close"]
	if !ok {
		t.Fatal("factuarea purchase-orders close: no está en el manifiesto")
	}
	if manifestBodyField(e, "reason") == nil {
		t.Error("purchase-orders close ya no expone `--reason`")
	}
	if scope, _ := e["required_scope"].(string); scope != "purchase_orders:transition" {
		t.Errorf("purchase-orders close: required_scope = %q, quiero purchase_orders:transition", scope)
	}
}

// TestERPProductsExposeTheDefaultWarehouse — crear y actualizar un producto
// llevan el almacén por defecto.
func TestERPProductsExposeTheDefaultWarehouse(t *testing.T) {
	got := erpManifestByCommand(t)
	for _, command := range []string{"factuarea products create", "factuarea products update"} {
		e, ok := got[command]
		if !ok {
			t.Errorf("%s: no está en el manifiesto", command)
			continue
		}
		if manifestBodyField(e, "default-warehouse-id") == nil {
			t.Errorf("%s: el cuerpo ya no expone `--default-warehouse-id`", command)
		}
	}
}

// TestERPStockTransfersListFiltersByWarehouse — el listado de traspasos filtra por
// el almacén, sea de origen o de destino.
func TestERPStockTransfersListFiltersByWarehouse(t *testing.T) {
	e, ok := erpManifestByCommand(t)["factuarea stock-transfers list"]
	if !ok {
		t.Fatal("factuarea stock-transfers list: no está en el manifiesto")
	}
	have := manifestFlagNames(e)
	for _, flag := range []string{"warehouse_id", "warehouse_id[in]", "origin_warehouse_id", "destination_warehouse_id"} {
		if !slices.Contains(have, flag) {
			t.Errorf("stock-transfers list: falta el parámetro de consulta --%s", flag)
		}
	}
}

// TestERPObjectListsTravelInTheRequestBody — lo que vive en listas de objetos no
// es una opción tipada: el campo debe estar en el esquema del cuerpo embebido y
// viaja por `-d/--data-file`.
func TestERPObjectListsTravelInTheRequestBody(t *testing.T) {
	got := erpManifestByCommand(t)

	cases := []struct {
		command   string
		operation string
		list      string
		fields    []string
	}{
		{"factuarea delivery-notes packages create", "delivery_notes.packages.create", "contents", []string{"picking_line_id", "quantity"}},
		{"factuarea delivery-notes packages update", "delivery_notes.packages.update", "contents", []string{"picking_line_id", "quantity"}},
		{"factuarea goods-receipts create", "goods_receipts.create", "lines",
			[]string{"purchase_order_line_id", "quantity", "rejected_quantity", "rejection_reason", "rejection_note"}},
		{"factuarea stock-transfers receive", "stock_transfers.receive", "lines",
			[]string{"stock_transfer_line_id", "quantity", "destination_location_id"}},
	}

	for _, tc := range cases {
		_, schema := erpRequestBody(t, tc.operation)
		if erpProperty(t, schema, tc.list) == nil {
			t.Errorf("%s: el cuerpo ya no declara `%s`", tc.command, tc.list)
			continue
		}
		have := erpItemProperties(t, schema, tc.list)
		for _, field := range tc.fields {
			if !slices.Contains(have, field) {
				t.Errorf("%s: %s[] no declara `%s` (declara %v)", tc.command, tc.list, field, have)
			}
		}

		// La lista de objetos no genera una opción tipada propia.
		e, ok := got[tc.command]
		if !ok {
			t.Errorf("%s: no está en el manifiesto", tc.command)
			continue
		}
		if manifestBodyField(e, tc.list) != nil {
			t.Errorf("%s expone `%s` como opción tipada, y es una lista de objetos", tc.command, tc.list)
		}
	}
}

// TestERPStoresKeepTheirShape — `stores` conserva su forma: el estado `paused` es
// un valor del esquema `Store.status` y no una opción, y el listado no gana un
// filtro de estado que el contrato no publica.
func TestERPStoresKeepTheirShape(t *testing.T) {
	got := erpManifestByCommand(t)

	index, ok := got["factuarea stores index"]
	if !ok {
		t.Fatal("factuarea stores index: no está en el manifiesto")
	}
	flags := manifestFlagNames(index)
	slices.Sort(flags)
	if want := []string{"ending_before", "limit", "starting_after"}; !slices.Equal(flags, want) {
		t.Errorf("stores index: parámetros = %v, quiero %v (sin filtro de estado)", flags, want)
	}

	for _, command := range []string{"factuarea stores create", "factuarea stores update"} {
		e, ok := got[command]
		if !ok {
			t.Errorf("%s: no está en el manifiesto", command)
			continue
		}
		if manifestBodyField(e, "status") != nil {
			t.Errorf("%s expone `--status`: el estado de la tienda no es una opción de la CLI", command)
		}
	}

	store := erpDeref(t, map[string]any{"$ref": "#/components/schemas/Store"})
	status := erpProperty(t, store, "status")
	if status == nil {
		t.Fatal("Store ya no declara `status`")
	}
	have := stringSliceOf(status["enum"])
	if want := []string{"active", "paused", "disconnected"}; !slices.Equal(have, want) {
		t.Errorf("Store.status.enum = %v, quiero %v", have, want)
	}
}

// TestERPTreeKeepsEveryWaveOperation — el árbol publica una operación por comando
// y el recuento es el del registro de la ola: una operación de la segunda ronda
// que desaparezca del árbol rompe esta prueba.
func TestERPTreeKeepsEveryWaveOperation(t *testing.T) {
	got := erpManifestByCommand(t)
	if len(got) != erpWaveOperations {
		t.Errorf("el árbol publica %d comandos, y el registro de la ola declara %d operaciones", len(got), erpWaveOperations)
	}

	operations := map[string]bool{}
	for _, e := range got {
		opID, _ := e["operation_id"].(string)
		if operations[opID] {
			t.Errorf("operation_id repetido en el árbol: %s", opID)
		}
		operations[opID] = true
	}
	if len(operations) != erpWaveOperations {
		t.Errorf("el árbol publica %d operation_id distintos, quiero %d", len(operations), erpWaveOperations)
	}

	// Las operaciones de la segunda ronda, una por una.
	for _, opID := range []string{
		"stock_movements.list",
		"carriers.create", "carriers.update",
		"purchase_orders.close",
		"products.create", "products.update",
		"stock_transfers.list", "stock_transfers.receive",
		"goods_receipts.create", "goods_receipts.list",
		"delivery_notes.packages.create", "delivery_notes.packages.update",
		"stores.index",
	} {
		if !operations["public-api.v1."+opID] {
			t.Errorf("la operación %s desapareció del árbol", opID)
		}
	}
}
