package tools

// body is a JSON request body that omits zero-valued fields, so API defaults apply.
type body map[string]any

func (b body) set(k string, v any) {
	switch t := v.(type) {
	case string:
		if t == "" {
			return
		}
	case int:
		if t <= 0 {
			return
		}
	case *float64:
		if t == nil {
			return
		}
	case []string:
		if len(t) == 0 {
			return
		}
	case body:
		if len(t) == 0 {
			return
		}
	}
	b[k] = v
}
