package param

import (
	"fmt"
	"strings"
)

type Resolver struct {
	defaults map[string]any
}

func NewResolver(defaults map[string]any) *Resolver {
	return &Resolver{defaults: defaults}
}

func (r *Resolver) Resolve(path string) string {
	for k, v := range r.defaults {
		path = strings.ReplaceAll(path, fmt.Sprintf("{%s}", k), fmt.Sprintf("%v", v))
	}
	return path
}