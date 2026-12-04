package cli

import "strings"

type flagSpec struct {
	name     string
	hasValue bool
}

type parsedArgs struct {
	positional []string
	values     map[string][]string
}

func (p *parsedArgs) get(name, def string) string {
	if vs, ok := p.values[name]; ok && len(vs) > 0 {
		return vs[len(vs)-1]
	}
	return def
}

func (p *parsedArgs) getAll(name string) []string { return p.values[name] }

func (p *parsedArgs) has(name string) bool {
	_, ok := p.values[name]
	return ok
}

// parseArgs recognises flags anywhere in args (Go's flag package stops at the
// first positional). "--" ends flag parsing; "-" alone is a positional.
func parseArgs(args []string, specs []flagSpec) (*parsedArgs, error) {
	byName := make(map[string]flagSpec, len(specs))
	for _, s := range specs {
		byName[s.name] = s
	}
	out := &parsedArgs{values: map[string][]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			out.positional = append(out.positional, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			out.positional = append(out.positional, a)
			continue
		}
		name := strings.TrimLeft(a, "-")
		val, inline := "", false
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			val, name, inline = name[eq+1:], name[:eq], true
		}
		spec, known := byName[name]
		if !known {
			return nil, &usageError{msg: "unknown flag -" + name + " (use -- before text that starts with -)"}
		}
		if spec.hasValue && !inline {
			if i+1 >= len(args) {
				return nil, &usageError{msg: "flag -" + name + " needs a value"}
			}
			i++
			val = args[i]
		} else if !spec.hasValue && inline {
			return nil, &usageError{msg: "flag -" + name + " takes no value"}
		}
		out.values[name] = append(out.values[name], val)
	}
	return out, nil
}
