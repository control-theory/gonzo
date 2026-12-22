package k8s

import (
	"slices"
	"testing"
)

func TestResetFilterRestoresStartupScope(t *testing.T) {
	config := NewDefaultConfig()
	config.Kubeconfig = "/nonexistent" // the scope is set before the client is built
	config.Namespaces = []string{"shop"}
	config.Selector = "app=pay"
	s, err := NewKubernetesLogSource(config)
	if err != nil {
		t.Fatal(err)
	}

	_ = s.UpdateFilter([]string{"infra"}, "", []string{"infra/cache-1"})
	_ = s.ResetFilter()

	if !slices.Equal(s.config.Namespaces, []string{"shop"}) || s.config.Selector != "app=pay" {
		t.Errorf("scope after reset = %v %q, want the startup scope", s.config.Namespaces, s.config.Selector)
	}
}
