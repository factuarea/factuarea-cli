package cmd

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"

	"github.com/factuarea/factuarea-cli/internal/apierr"
	"github.com/spf13/cobra"
)

type fieldFlag struct {
	flagName string
	jsonPath []string
	kind     string
	jsonType string
	// nullable: el esquema admite `null` para este campo; entonces hay un flag
	// `--null-<campo>` que lo envía como null explícito.
	nullable bool
}

// nullFlagPrefix prefija el flag que envía un campo nullable a null explícito.
// Un flag de campo omitido no viaja, uno con valor vacío/cero/false viaja tal cual
// y `--null-<campo>` es la única vía de mandar null por flags.
const nullFlagPrefix = "null-"

func (ff fieldFlag) nullFlagName() string { return nullFlagPrefix + ff.flagName }

func nullFlagSet(cmd *cobra.Command, ff fieldFlag) bool {
	if !ff.nullable {
		return false
	}
	v, err := cmd.Flags().GetBool(ff.nullFlagName())
	return err == nil && v
}

func (op genOp) typedBody() bool {
	return op.Body != nil && op.Body.Kind == "json" && len(op.Body.Fields) > 0
}

func (op genOp) isUpdate() bool {
	return op.Method == "PUT" || op.Method == "PATCH"
}

var reservedBuiltinFlagNames = map[string]struct{}{
	"data":             {},
	"data-file":        {},
	"dry-run":          {},
	"skeleton":         {},
	"paginate":         {},
	"confirm":          {},
	"output":           {},
	"skip-scope-check": {},
	"show-etag":        {},
	"if-match":         {},
	"if-none-match":    {},
	"idempotency-key":  {},
}

func fieldFlagName(path []string) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = strings.ReplaceAll(p, "_", "-")
	}
	name := strings.Join(parts, ".")
	if _, reserved := reservedBuiltinFlagNames[name]; reserved {
		return "body-" + name
	}
	return name
}

func collectFieldFlags(fields []genBodyField, parent []string) []fieldFlag {
	var flags []fieldFlag
	for _, f := range fields {
		path := append(append([]string{}, parent...), f.Name)
		switch f.Kind {
		case "scalar":
			flags = append(flags, fieldFlag{flagName: fieldFlagName(path), jsonPath: path, kind: "scalar", jsonType: f.Type, nullable: f.Nullable})
		case "scalar_array":
			flags = append(flags, fieldFlag{flagName: fieldFlagName(path), jsonPath: path, kind: "scalar_array", jsonType: f.Type, nullable: f.Nullable})
		case "map":
			flags = append(flags, fieldFlag{flagName: fieldFlagName(path), jsonPath: path, kind: "map", nullable: f.Nullable})
		case "object":
			if len(parent) == 0 {
				flags = append(flags, collectFieldFlags(f.Children, path)...)
			}
		}
	}
	return flags
}

func registerFieldFlags(c *cobra.Command, op genOp) {
	if !op.typedBody() {
		return
	}
	for _, ff := range collectFieldFlags(op.Body.Fields, nil) {
		desc := flagUsage(fieldFlagDescription(op, ff))
		switch ff.kind {
		case "scalar":
			switch ff.jsonType {
			case "integer":
				c.Flags().Int64(ff.flagName, 0, desc)
			case "number":
				c.Flags().Float64(ff.flagName, 0, desc)
			case "boolean":
				c.Flags().Bool(ff.flagName, false, desc)
			default:
				c.Flags().String(ff.flagName, "", desc)
			}
		case "scalar_array":
			c.Flags().StringSlice(ff.flagName, nil, desc)
		case "map":
			c.Flags().StringToString(ff.flagName, nil, desc)
		}
		if ff.nullable {
			c.Flags().Bool(ff.nullFlagName(), false, "envía "+ff.flagName+" como null explícito (borra el valor)")
		}
	}
	registerEnumCompletions(c, op)
}

func fieldFlagDescription(op genOp, ff fieldFlag) string {
	f := findField(op.Body.Fields, ff.jsonPath)
	if f == nil {
		return ""
	}
	parts := []string{}
	if fieldRequired(op.Body.Fields, ff.jsonPath) {
		parts = append(parts, "(requerido)")
	}
	if f.isUnionType() {
		parts = append(parts, unionFlagHint)
	}
	if len(f.Enum) > 0 {
		parts = append(parts, "valores: "+strings.Join(f.Enum, ", "))
	}
	switch ff.kind {
	case "scalar_array":
		parts = append(parts, "lista separada por comas")
	case "map":
		parts = append(parts, "pares clave=valor")
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

// unionTypeSeparator une los tipos de un campo de tipo unión en el manifiesto y en
// la ayuda (`string|number|boolean|array|null`).
const unionTypeSeparator = "|"

// unionFlagHint es lo que dice la ayuda de un flag cuyo campo admite varios tipos:
// el flag es de texto, y lo que no es texto va en el cuerpo completo.
const unionFlagHint = "envía texto; los valores tipados, las listas y null van por -d/--data-file"

// isUnionType dice si el campo admite varios tipos JSON (`anyOf`, `oneOf` o `type`
// como lista de tipos distintos). Su flag envía texto.
func (f genBodyField) isUnionType() bool {
	return f.Kind == "scalar" && strings.Contains(f.Type, unionTypeSeparator)
}

// unionFieldFlags devuelve los flags (`--value`) de los campos de tipo unión.
func unionFieldFlags(op genOp) []string {
	var names []string
	for _, ff := range collectFieldFlags(op.Body.Fields, nil) {
		if f := findField(op.Body.Fields, ff.jsonPath); f != nil && f.isUnionType() {
			names = append(names, "--"+ff.flagName)
		}
	}
	return names
}

func registerEnumCompletions(c *cobra.Command, op genOp) {
	for _, ff := range collectFieldFlags(op.Body.Fields, nil) {
		f := findField(op.Body.Fields, ff.jsonPath)
		if f == nil || len(f.Enum) == 0 {
			continue
		}
		enum := append([]string{}, f.Enum...)
		_ = c.RegisterFlagCompletionFunc(ff.flagName, func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
			return enum, cobra.ShellCompDirectiveNoFileComp
		})
	}
}

type enumConstraint struct {
	flagName string
	values   []string
}

func enumConstraints(op genOp) []enumConstraint {
	var out []enumConstraint
	if op.typedBody() {
		for _, ff := range collectFieldFlags(op.Body.Fields, nil) {
			f := findField(op.Body.Fields, ff.jsonPath)
			if f == nil || len(f.Enum) == 0 || ff.kind != "scalar" {
				continue
			}
			out = append(out, enumConstraint{flagName: ff.flagName, values: append([]string{}, f.Enum...)})
		}
	}
	return out
}

func validateEnumFlags(cmd *cobra.Command, op genOp) error {
	for _, ec := range enumConstraints(op) {
		if !cmd.Flags().Changed(ec.flagName) {
			continue
		}
		v, err := cmd.Flags().GetString(ec.flagName)
		if err != nil || v == "" {
			continue
		}
		if !contains(ec.values, v) {
			return apierr.Usagef("--%s sólo acepta %s (recibido %q)", ec.flagName, strings.Join(ec.values, ", "), v)
		}
	}
	return nil
}

func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

func validateRequiredQueryFlags(cmd *cobra.Command, op genOp) error {
	var missing []string
	for _, p := range op.QueryParams {
		if !p.Required {
			continue
		}
		if strings.HasSuffix(p.Name, "[]") {
			values, _ := cmd.Flags().GetStringSlice(op.arrayQueryFlag(p.Name))
			if len(values) > 0 {
				continue
			}
		}
		if p.DeepObject && cmd.Flags().Changed(p.Name) {
			continue
		}
		v, _ := cmd.Flags().GetString(p.Name)
		if !cmd.Flags().Changed(p.Name) || strings.TrimSpace(v) == "" {
			missing = append(missing, "--"+p.Name)
		}
	}
	if len(missing) > 0 {
		return apierr.Usagef("faltan flags requeridos: %s", strings.Join(missing, ", "))
	}
	return nil
}

func requiredBodyFlags(op genOp) []fieldFlag {
	if !op.typedBody() {
		return nil
	}
	var out []fieldFlag
	for _, ff := range collectFieldFlags(op.Body.Fields, nil) {
		if ff.kind != "scalar" && ff.kind != "scalar_array" {
			continue
		}
		if fieldRequired(op.Body.Fields, ff.jsonPath) {
			out = append(out, ff)
		}
	}
	return out
}

// fieldRequired dice si el campo de `path` es requerido de verdad: él y todos sus
// ancestros. Un hijo requerido de un objeto opcional solo se exige cuando se envía
// ese objeto (ver requiredChildFlagsOfUsedObjects), no en cada petición.
func fieldRequired(fields []genBodyField, path []string) bool {
	if len(path) == 0 {
		return false
	}
	for i := range fields {
		if fields[i].Name != path[0] {
			continue
		}
		if !fields[i].Required {
			return false
		}
		if len(path) == 1 {
			return true
		}
		return fieldRequired(fields[i].Children, path[1:])
	}
	return false
}

// requiredChildFlagsOfUsedObjects devuelve los hijos requeridos de cada objeto
// OPCIONAL del que se ha usado algún flag. Es el contrato del esquema: el objeto
// se omite entero o se envía completo, y enviarlo a medias lo rechaza el servidor
// con 422 (p. ej. `entity_link` sin `id`). Fallarlo aquí evita el viaje y dice
// qué falta.
func requiredChildFlagsOfUsedObjects(cmd *cobra.Command, op genOp) []fieldFlag {
	if !op.typedBody() {
		return nil
	}
	var out []fieldFlag
	flags := collectFieldFlags(op.Body.Fields, nil)
	for _, obj := range op.Body.Fields {
		if obj.Kind != "object" || obj.Required {
			continue
		}
		var group []fieldFlag
		used := false
		for _, ff := range flags {
			if len(ff.jsonPath) < 2 || ff.jsonPath[0] != obj.Name {
				continue
			}
			group = append(group, ff)
			if cmd.Flags().Changed(ff.flagName) {
				used = true
			}
		}
		if !used {
			continue
		}
		for _, ff := range group {
			if ff.kind != "scalar" && ff.kind != "scalar_array" {
				continue
			}
			if fieldRequired(obj.Children, ff.jsonPath[1:]) {
				out = append(out, ff)
			}
		}
	}
	return out
}

func singlePositionalField(op genOp) (fieldFlag, bool) {
	if !op.typedBody() || op.isUpdate() || len(op.PathParams) > 0 {
		return fieldFlag{}, false
	}
	var found fieldFlag
	count := 0
	requiredScalars := 0
	for _, ff := range collectFieldFlags(op.Body.Fields, nil) {
		if ff.kind != "scalar" {
			return fieldFlag{}, false
		}
		count++
		if fieldRequired(op.Body.Fields, ff.jsonPath) {
			requiredScalars++
			found = ff
		}
	}
	if count == 1 && requiredScalars == 1 {
		return found, true
	}
	return fieldFlag{}, false
}

func validateRequiredBodyFlags(cmd *cobra.Command, op genOp) error {
	var missing []string
	required := append(requiredBodyFlags(op), requiredChildFlagsOfUsedObjects(cmd, op)...)
	for _, ff := range required {
		if nullFlagSet(cmd, ff) && !cmd.Flags().Changed(ff.flagName) {
			continue
		}
		if !cmd.Flags().Changed(ff.flagName) || flagIsEmpty(cmd, ff) {
			missing = append(missing, "--"+ff.flagName)
		}
	}
	if len(missing) > 0 {
		return apierr.Usagef("faltan campos requeridos: %s (o usa -d/--data-file con el cuerpo completo)", strings.Join(missing, ", "))
	}
	return nil
}

func flagIsEmpty(cmd *cobra.Command, ff fieldFlag) bool {
	switch ff.kind {
	case "scalar_array":
		v, err := cmd.Flags().GetStringSlice(ff.flagName)
		return err == nil && len(v) == 0
	case "scalar":
		if ff.jsonType == "integer" || ff.jsonType == "number" || ff.jsonType == "boolean" {
			return false
		}
		v, err := cmd.Flags().GetString(ff.flagName)
		return err == nil && strings.TrimSpace(v) == ""
	}
	return false
}

func findField(fields []genBodyField, path []string) *genBodyField {
	if len(path) == 0 {
		return nil
	}
	for i := range fields {
		if fields[i].Name != path[0] {
			continue
		}
		if len(path) == 1 {
			return &fields[i]
		}
		return findField(fields[i].Children, path[1:])
	}
	return nil
}

func anyFieldFlagChanged(cmd *cobra.Command, op genOp) bool {
	for _, ff := range collectFieldFlags(op.Body.Fields, nil) {
		if cmd.Flags().Changed(ff.flagName) || nullFlagSet(cmd, ff) {
			return true
		}
	}
	return false
}

func bodyFromFieldFlags(cmd *cobra.Command, op genOp) (map[string]any, error) {
	root := map[string]any{}
	for _, ff := range collectFieldFlags(op.Body.Fields, nil) {
		if nullFlagSet(cmd, ff) {
			if cmd.Flags().Changed(ff.flagName) {
				return nil, apierr.Usagef("no pases --%s y --%s a la vez: o das un valor o lo envías como null", ff.flagName, ff.nullFlagName())
			}
			setPath(root, ff.jsonPath, nil)
			continue
		}
		if !cmd.Flags().Changed(ff.flagName) {
			continue
		}
		val, err := fieldFlagValue(cmd, ff)
		if err != nil {
			return nil, err
		}
		setPath(root, ff.jsonPath, val)
	}
	return root, nil
}

func fieldFlagValue(cmd *cobra.Command, ff fieldFlag) (any, error) {
	switch ff.kind {
	case "scalar":
		switch ff.jsonType {
		case "integer":
			return cmd.Flags().GetInt64(ff.flagName)
		case "number":
			return cmd.Flags().GetFloat64(ff.flagName)
		case "boolean":
			return cmd.Flags().GetBool(ff.flagName)
		default:
			return cmd.Flags().GetString(ff.flagName)
		}
	case "scalar_array":
		raw, err := cmd.Flags().GetStringSlice(ff.flagName)
		if err != nil {
			return nil, err
		}
		return castScalarSlice(raw, ff.jsonType), nil
	case "map":
		m, err := cmd.Flags().GetStringToString(ff.flagName)
		if err != nil {
			return nil, err
		}
		out := map[string]any{}
		for k, v := range m {
			out[k] = v
		}
		return out, nil
	}
	return nil, nil
}

func castScalarSlice(raw []string, jsonType string) any {
	switch jsonType {
	case "integer":
		out := make([]any, 0, len(raw))
		for _, v := range raw {
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				out = append(out, n)
			} else {
				out = append(out, v)
			}
		}
		return out
	case "number":
		out := make([]any, 0, len(raw))
		for _, v := range raw {
			if n, err := strconv.ParseFloat(v, 64); err == nil {
				out = append(out, n)
			} else {
				out = append(out, v)
			}
		}
		return out
	case "boolean":
		out := make([]any, 0, len(raw))
		for _, v := range raw {
			if b, err := strconv.ParseBool(v); err == nil {
				out = append(out, b)
			} else {
				out = append(out, v)
			}
		}
		return out
	default:
		out := make([]any, 0, len(raw))
		for _, v := range raw {
			out = append(out, v)
		}
		return out
	}
}

func setPath(root map[string]any, path []string, val any) {
	cur := root
	for i, key := range path {
		if i == len(path)-1 {
			cur[key] = val
			return
		}
		next, ok := cur[key].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[key] = next
		}
		cur = next
	}
}

func readDataArg(data string, stdin io.Reader) ([]byte, error) {
	switch {
	case data == "-":
		return readInputStream(stdin, "el cuerpo desde stdin")
	case strings.HasPrefix(data, "@"):
		return readInputFile(strings.TrimPrefix(data, "@"))
	default:
		return []byte(data), nil
	}
}

func skeletonBody(op genOp) ([]byte, error) {
	obj := skeletonObject(op.Body.Fields)
	return marshalNoEscape(obj, true)
}

func marshalNoEscape(v any, indent bool) ([]byte, error) {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if indent {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return []byte(strings.TrimRight(b.String(), "\n")), nil
}

func skeletonObject(fields []genBodyField) map[string]any {
	ordered := append([]genBodyField{}, fields...)
	required := []genBodyField{}
	optional := []genBodyField{}
	for _, f := range ordered {
		if f.Required {
			required = append(required, f)
		} else {
			optional = append(optional, f)
		}
	}
	out := map[string]any{}
	for _, f := range append(required, optional...) {
		out[f.Name] = skeletonValue(f)
	}
	return out
}

func skeletonValue(f genBodyField) any {
	switch f.Kind {
	case "scalar":
		if len(f.Enum) > 0 {
			return "<" + strings.Join(f.Enum, "|") + ">"
		}
		return "<" + f.Type + ">"
	case "scalar_array":
		return []any{"<" + f.Type + ">"}
	case "object_array":
		return []any{}
	case "map":
		return map[string]any{"<key>": "<string>"}
	case "object":
		return skeletonObject(f.Children)
	}
	return nil
}

func bodyFieldsHelp(op genOp) string {
	if !op.typedBody() {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nCampos del cuerpo (flags tipados):")
	writeFieldsHelp(&b, op.Body.Fields, nil, true)
	if op.HasObjectArrayBody() {
		b.WriteString("\n\nEsta operación incluye una lista de objetos: pásala con --data-file/-d (JSON).")
	}
	if flags := unionFieldFlags(op); len(flags) > 0 {
		b.WriteString("\n\nLos flags de tipo unión (" + strings.Join(flags, ", ") + ") envían texto; para un número, un booleano, una lista o null pasa el cuerpo con -d/--data-file (JSON).")
	}
	if op.isUpdate() {
		b.WriteString("\n\nEdición parcial: solo se actualizan los campos que envíes; los omitidos se conservan. Un valor vacío, 0, false o [] se envía tal cual; para borrar un campo que admite null usa su flag --null-<campo> (o null en -d/--data-file).")
	}
	return b.String()
}

// writeFieldsHelp escribe la ayuda de los flags de cuerpo. `ancestorsRequired` es
// true si todos los objetos que contienen `fields` son requeridos: solo entonces
// un campo requerido se presenta como «requerido».
func writeFieldsHelp(b *strings.Builder, fields []genBodyField, parent []string, ancestorsRequired bool) {
	for _, f := range fields {
		path := append(append([]string{}, parent...), f.Name)
		switch f.Kind {
		case "scalar", "scalar_array", "map":
			b.WriteString("\n  --" + fieldFlagName(path))
			b.WriteString(" (" + fieldHelpType(f) + ")")
			if ancestorsRequired && f.Required {
				b.WriteString(" requerido")
			}
			if len(f.Enum) > 0 {
				b.WriteString(" [" + strings.Join(f.Enum, ", ") + "]")
			}
		case "object":
			if len(parent) == 0 {
				writeFieldsHelp(b, f.Children, path, ancestorsRequired && f.Required)
			}
		}
	}
}

func fieldHelpType(f genBodyField) string {
	switch f.Kind {
	case "scalar_array":
		return f.Type + "[]"
	case "map":
		return "clave=valor"
	default:
		return f.Type
	}
}

func (op genOp) HasObjectArrayBody() bool {
	return op.Body != nil && op.Body.HasObjectArray
}

func compileTypedBody(cmd *cobra.Command, op genOp, data, dataFile string) ([]byte, error) {
	rawData := strings.TrimSpace(data) != "" || dataFile != ""
	flagsUsed := anyFieldFlagChanged(cmd, op)
	if rawData && flagsUsed {
		return nil, apierr.Usagef("no mezcles flags de campo con -d/--data-file: usa uno u otro")
	}
	if rawData {
		if dataFile != "" {
			return readInputFile(dataFile)
		}
		return readDataArg(data, cmd.InOrStdin())
	}
	obj, err := bodyFromFieldFlags(cmd, op)
	if err != nil {
		return nil, err
	}
	return marshalNoEscape(obj, false)
}
