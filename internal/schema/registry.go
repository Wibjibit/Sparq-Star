package schema

import (
	"fmt"
	"sort"
	"sync"
)

var (
	regMu sync.RWMutex
	reg   = map[string]Daemon{}
)

func Register(d Daemon) {
	regMu.Lock()
	defer regMu.Unlock()
	name := d.Descriptor().Name
	if name == "" {
		panic("schema: daemon registered with empty Name")
	}
	if _, dup := reg[name]; dup {
		panic(fmt.Sprintf("schema: daemon %q already registered", name))
	}
	reg[name] = d
}

func Get(name string) (Daemon, bool) {
	regMu.RLock()
	defer regMu.RUnlock()
	d, ok := reg[name]
	return d, ok
}

func All() []Daemon {
	regMu.RLock()
	defer regMu.RUnlock()
	out := make([]Daemon, 0, len(reg))
	for _, d := range reg {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Descriptor().Name < out[j].Descriptor().Name
	})
	return out
}

// SharedFieldMap returns shared-alias → []daemon-name, computed by walking
// every registered daemon's descriptor. Used by Agent E's helper cascade and
// by the form renderer's cross-daemon "this field is shared" affordance.
func SharedFieldMap() map[string][]string {
	regMu.RLock()
	defer regMu.RUnlock()
	out := map[string][]string{}
	for name, d := range reg {
		for _, sec := range d.Descriptor().Sections {
			for _, f := range sec.Fields {
				if f.Shared == "" {
					continue
				}
				out[f.Shared] = append(out[f.Shared], name)
			}
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out
}
