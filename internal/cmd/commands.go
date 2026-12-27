package cmd

import (
	"encoding/json"
	"strings"

	"github.com/spf13/cobra"
)

type flagInfo struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type manifestField struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Kind     string   `json:"kind"`
	Required bool     `json:"required"`
	Enum     []string `json:"enum,omitempty"`
}

type manifestEntry struct {
	Command     string   `json:"command"`
	OperationID string   `json:"operation_id"`
	Summary     string   `json:"summary"`
	Args        []string `json:"args"`
	// OptionalArgs enumera los argumentos posicionales que pueden OMITIRSE
	// porque una flag persistente aporta su valor, mapeando cada uno a la flag
	// que lo rellena (`company` → `--company`, `account` → `--account`). Va
	// aparte de `Args` para que el orden y los nombres de los posicionales que
	// un agente ya consume no cambien; un comando sin empresa ni cuenta
	// rellenables no lleva la clave.
	OptionalArgs   map[string]string `json:"optional_args,omitempty"`
	Flags          []flagInfo        `json:"flags"`
	Mutating       bool              `json:"mutating"`
	Deprecated     bool              `json:"deprecated"`
	Binary         bool              `json:"binary"`
	Paginated      bool              `json:"paginated"`
	Irreversible   bool              `json:"irreversible"`
	RequiredScope  string            `json:"required_scope,omitempty"`
	Example        string            `json:"example,omitempty"`
	BodyFields     []manifestField   `json:"body_fields,omitempty"`
	BodyHasObjects bool              `json:"body_has_object_array,omitempty"`
	FullReplace    bool              `json:"full_replace,omitempty"`
}

func newCommandsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "commands",
		Short: "Vuelca el manifiesto de todos los comandos (discovery para agentes)",
		Args:  UsageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ops := generatedOps()
			manifest := make([]manifestEntry, 0, len(ops))
			for _, op := range ops {
				e := manifestEntry{
					Command:       commandPath(op),
					OperationID:   op.OperationID,
					Summary:       op.Summary,
					Args:          []string{},
					Flags:         []flagInfo{},
					Mutating:      op.isMutating(),
					Deprecated:    op.Deprecated,
					Binary:        op.BinaryContentType != "",
					Paginated:     op.isPaginated(),
					Irreversible:  op.Irreversible,
					RequiredScope: op.RequiredScope,
				}
				for _, p := range op.PathParams {
					e.Args = append(e.Args, p.Name)
				}
				if idx := op.companyFillIndex(); idx >= 0 {
					e.OptionalArgs = map[string]string{op.PathParams[idx].Name: "--company"}
				} else if idx := op.accountFillIndex(); idx >= 0 {
					e.OptionalArgs = map[string]string{op.PathParams[idx].Name: "--account"}
				}
				for _, p := range op.QueryParams {
					e.Flags = append(e.Flags, flagInfo{Name: p.Name, Type: p.Type})
				}
				// Las cabeceras sin las que un agente no puede usar el comando: las
				// requeridas y la clave con la que se consulta una escritura.
				for _, p := range op.HeaderParams {
					if p.Required || headerFlagName(p) == "idempotency-key" {
						e.Flags = append(e.Flags, flagInfo{Name: headerFlagName(p), Type: p.Type})
					}
				}
				if op.Body != nil {
					e.Example = op.Body.Example
				}
				if op.typedBody() {
					e.BodyFields = manifestFields(op.Body.Fields, nil, true)
					e.BodyHasObjects = op.Body.HasObjectArray
					e.FullReplace = op.isUpdate()
				}
				manifest = append(manifest, e)
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetEscapeHTML(false)
			enc.SetIndent("", "  ")
			return enc.Encode(manifest)
		},
	}
}

// manifestFields aplana los campos del cuerpo. `ancestorsRequired` es true si todos
// los objetos que contienen `fields` son requeridos: un campo solo se anuncia como
// requerido si él y todos sus ancestros lo son (la misma regla que fieldRequired),
// de modo que el hijo requerido de un objeto opcional no figura como requerido.
func manifestFields(fields []genBodyField, parent []string, ancestorsRequired bool) []manifestField {
	var out []manifestField
	for _, f := range fields {
		path := append(append([]string{}, parent...), f.Name)
		switch f.Kind {
		case "scalar", "scalar_array", "map":
			out = append(out, manifestField{
				Name:     fieldFlagName(path),
				Type:     fieldHelpType(f),
				Kind:     f.Kind,
				Required: ancestorsRequired && f.Required,
				Enum:     f.Enum,
			})
		case "object":
			if len(parent) == 0 {
				out = append(out, manifestFields(f.Children, path, ancestorsRequired && f.Required)...)
			}
		}
	}
	return out
}

func commandPath(op genOp) string {
	parts := append([]string{"factuarea"}, op.Groups...)
	parts = append(parts, op.Action)
	return strings.Join(parts, " ")
}
