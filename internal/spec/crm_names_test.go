package spec

import (
	"strings"
	"testing"
)

func TestCommandName(t *testing.T) {
	for _, c := range []struct{ operationID, routeName, want string }{
		{"public-api.v1.invoices.show", "", "invoices show"},
		{"public-api.v1.automations.stats", "public-api.v1.otra.cosa", "automations stats"},
		{"crmListOpportunities", "public-api.v1.crm-opportunities.list", "crm opportunities list"},
		{"listPipelines", "public-api.v1.crm-pipelines.list-pipelines", "crm pipelines list"},
		{"crmGetLeadHistory", "public-api.v1.crm-leads.history", "contacts lead history"},
		{"crmListSalesTeams", "public-api.v1.crm.teams.index", "crm sales-teams list"},
		{"GetCrmForecast", "public-api.v1.crm-insights.forecast", "crm forecast show"},
		{"crmListCrmTaxonomies", "public-api.v1.crm.configuration.index", "crm configuration list"},
		{"crmGetX", "public-api.v1.crm-nuevo-grupo.index", "crm nuevo-grupo list"},
		{"sinNombre", "", ""},
		{"sinNombre", "api.v2.otra.cosa", ""},
	} {
		groups, action, ok := CommandName(c.operationID, c.routeName)
		got := strings.TrimSpace(strings.Join(groups, " ") + " " + action)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("CommandName(%q, %q) = %q, %v; quiero %q", c.operationID, c.routeName, got, ok, c.want)
		}
	}
}

// Una fila que ya no corresponde a ninguna operación es un nombre muerto: o la
// ruta se ha renombrado y el comando ha cambiado sin querer, o sobra.
func TestCRMNameTablesOnlyNameRealRoutes(t *testing.T) {
	ops, _ := loadEmbedded(t)
	commands := map[string]bool{}
	groups := map[string]bool{}
	for _, op := range ops {
		commands[strings.Join(append(append([]string{}, op.Groups...), op.Action), " ")] = true
		groups[strings.Join(op.Groups, " ")] = true
	}
	for route, command := range crmCommands {
		if !commands[command] {
			t.Errorf("%s: ninguna operación da %q", route, command)
		}
	}
	for route, group := range crmGroups {
		if !groups[group] {
			t.Errorf("%s: ningún comando cuelga de %q", route, group)
		}
	}
}
