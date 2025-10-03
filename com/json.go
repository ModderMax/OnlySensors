package com

import (
	"fmt"
	"strconv"
)

func Flatten(v any) map[string]string {
	out := make(map[string]string)
	flattenInto(out, "", v)
	return out
}

func flattenInto(out map[string]string, prefix string, v any) {
	write := func(key string, val string) {
		if prefix == "" {
			out[key] = val
		} else if key == "" {
			out[prefix] = val
		} else {
			out[prefix+"."+key] = val
		}
	}

	switch t := v.(type) {
	case map[string]any:
		if len(t) == 0 {
			write("", "")
			return
		}
		for k, val := range t {
			if prefix == "" {
				flattenInto(out, k, val)
			} else {
				flattenInto(out, prefix+"."+k, val)
			}
		}
	case []any:
		for i, val := range t {
			idx := strconv.Itoa(i)
			if prefix == "" {
				flattenInto(out, idx, val)
			} else {
				flattenInto(out, prefix+"."+idx, val)
			}
		}
	case string:
		write("", t)
	case float64:
		write("", trimFloat(t))
	case bool:
		if t {
			write("", "true")
		} else {
			write("", "false")
		}
	case nil:
		write("", "null")
	default:
		write("", fmt.Sprintf("%v", t))
	}
}

func trimFloat(f float64) string {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	return s
}
