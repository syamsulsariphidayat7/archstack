package tui

import (
	"github.com/syamsulsariphidayat7/archstack/internal/registry"
	"github.com/syamsulsariphidayat7/archstack/internal/system"
)

type toolState struct {
	installed bool
	svc       system.ServiceState
}

func snapshotStates(tools []registry.Tool) map[string]toolState {
	installed := installedPkgs()
	states := make(map[string]toolState, len(tools))
	for _, t := range tools {
		st := toolState{installed: system.InstalledStatusWith(&t, installed[t.Pkg])}
		if t.Service != "" {
			st.svc, _ = system.ServiceStatusFor(&t)
		}
		states[t.Name] = st
	}
	return states
}

func installedPkgs() map[string]bool {
	set := make(map[string]bool)
	for pkg := range system.InstalledVersions() {
		set[pkg] = true
	}
	return set
}
