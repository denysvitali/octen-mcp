package octen

// noisyKeys bloat LLM context without adding signal.
var noisyKeys = map[string]struct{}{
	"favicon": {},
}

// Shape reduces an API envelope to what a model needs: the `data` payload,
// plus `warning` when the API reported one. Nulls and noisy keys are dropped.
func Shape(resp map[string]any) map[string]any {
	data, ok := resp["data"].(map[string]any)
	if !ok {
		data = map[string]any{}
	}
	if meta, ok := resp["meta"].(map[string]any); ok {
		if w := str(meta["warning"]); w != "" {
			data["warning"] = w
		}
	}
	prune(data)
	return data
}

// prune drops noisy keys and null values recursively, in place.
func prune(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if _, noisy := noisyKeys[k]; noisy || val == nil {
				delete(t, k)
				continue
			}
			prune(val)
		}
	case []any:
		for _, e := range t {
			prune(e)
		}
	}
}
