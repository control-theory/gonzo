package k8s

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// fakeCluster serves two running pods and reports each log request it gets.
func fakeCluster(t *testing.T) (kubeconfig string, logRequests chan *url.URL) {
	t.Helper()
	logRequests = make(chan *url.URL, 20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/log"):
			logRequests <- r.URL
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		case r.URL.Query().Get("sendInitialEvents") != "":
			http.Error(w, "streaming lists not supported", http.StatusBadRequest)
		case r.URL.Query().Get("watch") != "":
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		default:
			list := corev1.PodList{TypeMeta: metav1.TypeMeta{Kind: "PodList", APIVersion: "v1"}}
			list.ResourceVersion = "1"
			for ns, name := range map[string]string{"shop": "pay-1", "infra": "cache-1"} {
				if strings.Contains(r.URL.Path, "/namespaces/") && !strings.Contains(r.URL.Path, "/namespaces/"+ns+"/") {
					continue
				}
				list.Items = append(list.Items, corev1.Pod{
					ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
					Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "main"}}},
					Status:     corev1.PodStatus{Phase: corev1.PodRunning},
				})
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(list)
		}
	}))
	t.Cleanup(srv.Close)

	kubeconfig = filepath.Join(t.TempDir(), "config")
	content := fmt.Sprintf(`{"apiVersion":"v1","kind":"Config","current-context":"c",
"clusters":[{"name":"c","cluster":{"server":%q}}],
"contexts":[{"name":"c","context":{"cluster":"c","user":"u"}}],
"users":[{"name":"u","user":{}}]}`, srv.URL)
	if err := os.WriteFile(kubeconfig, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return kubeconfig, logRequests
}

func TestFilterChangesAgainstCluster(t *testing.T) {
	config := NewDefaultConfig()
	var requests chan *url.URL
	config.Kubeconfig, requests = fakeCluster(t)
	s, err := NewKubernetesLogSource(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Stop)

	// streams waits for n log streams and returns pod path -> sinceTime.
	streams := func(n int) map[string]string {
		t.Helper()
		got := map[string]string{}
		for range n {
			select {
			case u := <-requests:
				got[strings.TrimPrefix(u.Path, "/api/v1/namespaces/")] = u.Query().Get("sinceTime")
			case <-time.After(10 * time.Second):
				t.Fatalf("got %d of %d log streams: %v", len(got), n, got)
			}
		}
		return got
	}
	const pay, cache = "shop/pods/pay-1/log", "infra/pods/cache-1/log"

	first := streams(2)
	if first[pay] != "" || first[cache] != "" {
		t.Errorf("first streams should use the tail settings only: %v", first)
	}

	// Already at the startup scope: no restart
	watcher := s.watcher
	if err := s.ResetFilter(); err != nil || s.watcher != watcher {
		t.Errorf("reset without a filter restarted the watcher (err %v)", err)
	}

	if err := s.UpdateFilter([]string{"infra"}, "", []string{"infra/cache-1"}); err != nil {
		t.Fatal(err)
	}
	if got := streams(1); got[cache] == "" {
		t.Errorf("filtered stream replays old lines: %v", got)
	}

	// A change that cannot be applied leaves the current watcher streaming
	watcher = s.watcher
	good := s.config.Kubeconfig
	s.config.Kubeconfig = "/nonexistent"
	if err := s.ResetFilter(); err == nil {
		t.Error("reset with a broken kubeconfig returned no error")
	}
	if s.watcher != watcher || watcher.ctx.Err() != nil || !slices.Equal(s.config.Namespaces, []string{"infra"}) {
		t.Error("failed reset stopped or changed the current watcher")
	}
	s.config.Kubeconfig = good

	if err := s.ResetFilter(); err != nil {
		t.Fatal(err)
	}
	if got := streams(2); got[pay] == "" || got[cache] == "" {
		t.Errorf("reset replays old lines: %v", got)
	}
	if len(s.watcher.podNames) != 0 || !slices.Equal(s.config.Namespaces, []string{""}) {
		t.Errorf("scope after reset = %v, pods %v", s.config.Namespaces, s.watcher.podNames)
	}
}
