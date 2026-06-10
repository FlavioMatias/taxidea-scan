package param

type PayloadFactory struct {
	schemas map[string]any
}

func NewPayloadFactory(schemas map[string]any) *PayloadFactory {
	return &PayloadFactory{schemas: schemas}
}

func (f *PayloadFactory) Build(schema map[string]any) any {
	if schema == nil {
		return nil
	}

	if ref, ok := schema["$ref"].(string); ok {
		name := ref
		for i := len(ref) - 1; i >= 0; i-- {
			if ref[i] == '/' {
				name = ref[i+1:]
				break
			}
		}
		resolved, _ := f.schemas[name].(map[string]any)
		return f.Build(resolved)
	}

	switch schema["type"] {
	case "object":
		obj := map[string]any{}
		props, _ := schema["properties"].(map[string]any)
		for k, vRaw := range props {
			v, _ := vRaw.(map[string]any)
			obj[k] = f.Build(v)
		}
		return obj
	case "array":
		items, _ := schema["items"].(map[string]any)
		return []any{f.Build(items)}
	case "string":
		return "string"
	case "integer":
		return 1
	case "number":
		return 1.0
	case "boolean":
		return true
	}

	return nil
}