package container

import "sync"

type Binding struct {
	Name      string
	Interface string
	Target    string
	Tags      []string
}

type BindingSet struct {
	bindings map[string]Binding
	mutex    sync.RWMutex
}
