package spec

import "strings"

// Los nombres de los comandos del CRM. El contrato nombra sus rutas en grupos
// sueltos (`crm-leads`, `crm.teams`, `crm-opportunitydocuments`…): aquí cuelgan
// todos de `crm`, salvo el rol lead, que es de `contacts`, y `index` es `list`.
// Las dos tablas recogen lo demás. Un nombre publicado no se puede cambiar.

// crmGroups: grupo de la ruta, sin su prefijo `crm`, → grupos del comando.
var crmGroups = map[string]string{
	"crmactivity":            "crm activities",
	"leads":                  "contacts lead",
	"opportunity":            "crm opportunities",
	"opportunity-line-items": "crm opportunities lines",
	"opportunitydocuments":   "crm opportunities documents",
	"policies":               "crm access-policies",
	"spreadsheet-imports":    "crm imports",
	"teams":                  "crm sales-teams",
}

// crmCommands: nombre de ruta, sin el prefijo canónico, → comando entero.
var crmCommands = map[string]string{
	"crm.configuration.get_field_values":            "crm configuration show-field-values",
	"crm.contact-people.normalize":                  "crm contact-people normalization-preview",
	"crm.contact-people.relationships":              "crm contact-people set-relationships",
	"crm.context.show":                              "crm access context",
	"crm.teams.member":                              "crm sales-teams set-member",
	"crm-activities.delete-attachment":              "crm activities attachments delete",
	"crm-activities.download-attachment":            "crm activities attachments show",
	"crm-activities.transition":                     "crm activities change-status",
	"crm-activities.upload-attachment":              "crm activities attachments upload",
	"crm-capture-forms.rotate":                      "crm capture-forms rotate-access",
	"crm-capture-forms.save-attempt":                "crm capture-forms prepare-save",
	"crm-credential-context.get":                    "crm access credential-context",
	"crm-documents.get":                             "crm documents show",
	"crm-entity-exports.request":                    "crm entity-exports create",
	"crm-insights.export":                           "crm insights exports create",
	"crm-insights.export-download":                  "crm insights exports download",
	"crm-insights.export-status":                    "crm insights exports show",
	"crm-insights.forecast":                         "crm forecast show",
	"crm-insights.forecast-series":                  "crm forecast series",
	"crm-insights.sales-insights":                   "crm insights funnel",
	"crm-leads.consent":                             "contacts lead record-consent",
	"crm-leads.stage":                               "contacts lead change-stage",
	"crm-make-webhooks.original":                    "crm make-webhooks show-delivery",
	"crm-opportunitydocuments.link-document":        "crm opportunities documents link",
	"crm-opportunitydocuments.unlink-document":      "crm opportunities documents unlink",
	"crm-pipelines.archive-pipeline":                "crm pipelines archive",
	"crm-pipelines.archive-pipeline-stage":          "crm pipelines stages archive",
	"crm-pipelines.create-crm-stage-playbook":       "crm stage-playbooks create",
	"crm-pipelines.create-pipeline":                 "crm pipelines create",
	"crm-pipelines.find-crm-stage-playbook":         "crm stage-playbooks show",
	"crm-pipelines.get-pipeline":                    "crm pipelines show",
	"crm-pipelines.list-pipelines":                  "crm pipelines list",
	"crm-pipelines.preview-stage-remap":             "crm pipelines archive-preview",
	"crm-pipelines.publish-crm-stage-playbook":      "crm stage-playbooks publish",
	"crm-pipelines.reorder-pipeline-stages":         "crm pipelines stages reorder",
	"crm-pipelines.save-crm-stage-playbook":         "crm stage-playbooks update",
	"crm-pipelines.save-loss-reason":                "crm pipelines loss-reasons save",
	"crm-pipelines.save-pipeline-stage":             "crm pipelines stages save",
	"crm-pipelines.save-stage-health-configuration": "crm pipelines stages save-health-configuration",
	"crm-pipelines.update-pipeline":                 "crm pipelines update",
	"crm-sales-goals.opportunity-health":            "crm opportunities health",
	"crm-saved-views.evaluate":                      "crm saved-views records",
	"crm-saved-views.export.receipt":                "crm saved-views export-receipt",
	"crm-saved-views.export.status":                 "crm saved-views show-export",
	"crm-saved-views.receipt.create":                "crm saved-views create-receipt",
	"crm-saved-views.receipt.delete":                "crm saved-views delete-receipt",
	"crm-saved-views.receipt.update":                "crm saved-views update-receipt",
}

// CommandName da los grupos y la acción del comando de una operación. Manda el
// operationId canónico y, si no lo es (el CRM), `x-route-name`. Sin ninguno de
// los dos la operación no tiene nombre y el generador falla.
func CommandName(operationID, routeName string) (groups []string, action string, ok bool) {
	name := operationID
	if !strings.HasPrefix(name, OperationIDPrefix) {
		name = routeName
	}
	groups, action, ok = Resolve(name)
	if !ok {
		return nil, "", false
	}
	area := groups[0]
	if rest, found := strings.CutPrefix(area, "crm-"); found {
		groups = append([]string{"crm", rest}, groups[1:]...)
	} else if area != "crm" {
		return groups, action, true
	}
	if command, found := crmCommands[strings.TrimPrefix(name, OperationIDPrefix)]; found {
		words := strings.Fields(command)
		return words[:len(words)-1], words[len(words)-1], true
	}
	if renamed, found := crmGroups[strings.Join(groups[1:], " ")]; found {
		groups = strings.Fields(renamed)
	}
	if action == "index" {
		action = "list"
	}
	return groups, action, true
}
