package resources

import (
	"context"
	"testing"

	"github.com/home-operations/gatus-sidecar/internal/config"
	"github.com/home-operations/gatus-sidecar/internal/k8s"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic/fake"
)

// makeVirtualService builds a VirtualService in namespace "apps" whose spec
// holds one HTTP route without matches. Fields in spec replace the defaults.
func makeVirtualService(gateways, hosts []any, spec map[string]any) *unstructured.Unstructured {
	merged := map[string]any{
		"http": []any{map[string]any{"route": []any{}}},
	}
	if gateways != nil {
		merged["gateways"] = gateways
	}
	if hosts != nil {
		merged["hosts"] = hosts
	}
	for k, v := range spec {
		if v == nil {
			delete(merged, k)
			continue
		}
		merged[k] = v
	}
	u := &unstructured.Unstructured{Object: map[string]any{"spec": merged}}
	u.SetAPIVersion("networking.istio.io/v1")
	u.SetKind("VirtualService")
	u.SetName("vs")
	u.SetNamespace("apps")
	return u
}

func httpMatches(matches ...any) map[string]any {
	return map[string]any{"http": []any{map[string]any{"match": matches}}}
}

func uriMatch(matchType, value string) map[string]any {
	return map[string]any{"uri": map[string]any{matchType: value}}
}

func virtualServiceConfig(kinds map[string]*config.KindConfig, gatewayNames ...string) *config.Config {
	return &config.Config{
		Kinds:              kinds,
		GatewayNames:       gatewayNames,
		ClusterDomain:      config.DefaultClusterDomain,
		EnabledAnnotation:  config.DefaultEnabledAnnotation,
		TemplateAnnotation: config.DefaultTemplateAnnotation,
	}
}

func TestVirtualService_URL(t *testing.T) {
	t.Parallel()
	gw := []any{"public"}
	host := []any{"app.example.com"}
	meshMatch := uriMatch("prefix", "/internal")
	meshMatch["gateways"] = []any{"mesh"}
	bothMatch := uriMatch("prefix", "/both")
	bothMatch["gateways"] = []any{"mesh", "public"}

	cases := []struct {
		name string
		obj  metav1.Object
		want string
	}{
		{"host", makeVirtualService(gw, host, nil), "https://app.example.com"},
		{"first of several hosts", makeVirtualService(gw, []any{"a.example.com", "b.example.com"}, nil), "https://a.example.com"},
		{"cluster FQDN before public host", makeVirtualService(gw, []any{"app.apps.svc.cluster.local", "app.example.com"}, nil), "https://app.example.com"},
		{"short name before public host", makeVirtualService(gw, []any{"app", "app.example.com"}, nil), "https://app.example.com"},
		{"svc name before public host", makeVirtualService(gw, []any{"app.apps.svc", "app.example.com"}, nil), "https://app.example.com"},
		{"public domain with an svc label", makeVirtualService(gw, []any{"app.prod.svc.example.com"}, nil), "https://app.prod.svc.example.com"},
		{"wildcard skipped", makeVirtualService(gw, []any{"*.example.com", "app.example.com"}, nil), "https://app.example.com"},
		{"only wildcards", makeVirtualService(gw, []any{"*", "*.example.com"}, nil), ""},
		{"only cluster hosts", makeVirtualService(gw, []any{"app", "app.apps.svc.cluster.local"}, nil), ""},
		{"delegate without hosts", makeVirtualService(nil, nil, nil), ""},
		{"prefix path", makeVirtualService(gw, host, httpMatches(uriMatch("prefix", "/api"))), "https://app.example.com/api"},
		{"exact path", makeVirtualService(gw, host, httpMatches(uriMatch("exact", "/healthz"))), "https://app.example.com/healthz"},
		{"regex path skipped", makeVirtualService(gw, host, httpMatches(uriMatch("regex", "/v[0-9]+"), uriMatch("prefix", "/api"))), "https://app.example.com/api"},
		{"root path skipped", makeVirtualService(gw, host, httpMatches(uriMatch("prefix", "/"))), "https://app.example.com"},
		{"mesh-only match skipped", makeVirtualService(gw, host, httpMatches(meshMatch, uriMatch("prefix", "/api"))), "https://app.example.com/api"},
		{"match for mesh and gateway kept", makeVirtualService(gw, host, httpMatches(bothMatch)), "https://app.example.com/both"},
		{"tls passthrough", makeVirtualService(gw, host, map[string]any{"http": nil, "tls": []any{map[string]any{}}}), "https://app.example.com"},
		{"tcp only", makeVirtualService(gw, host, map[string]any{"http": nil, "tcp": []any{map[string]any{}}}), ""},
		{"tcp next to http", makeVirtualService(gw, host, map[string]any{"tcp": []any{map[string]any{}}}), "https://app.example.com"},
		{"empty unstructured", &unstructured.Unstructured{}, ""},
		{"wrong type", &corev1.Service{}, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := (VirtualService{}).URL(tt.obj, virtualServiceConfig(nil)); got != tt.want {
				t.Errorf("URL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVirtualService_CustomClusterDomain(t *testing.T) {
	t.Parallel()
	cfg := virtualServiceConfig(nil)
	cfg.ClusterDomain = "k8s.example"
	vs := makeVirtualService([]any{"public"}, []any{"app.apps.svc.k8s.example", "app.example.com"}, nil)
	if got := (VirtualService{}).URL(vs, cfg); got != "https://app.example.com" {
		t.Errorf("URL() = %q", got)
	}
	if got := (VirtualService{}).GuardHost(vs, cfg); got != "app.example.com" {
		t.Errorf("GuardHost() = %q", got)
	}
}

func TestVirtualService_DefaultConditionsAndGuardHost(t *testing.T) {
	t.Parallel()
	cfg := virtualServiceConfig(nil)
	if got := (VirtualService{}).DefaultConditions(); len(got) != 1 || got[0] != "[STATUS] == 200" {
		t.Errorf("DefaultConditions() = %v", got)
	}
	vs := makeVirtualService([]any{"public"}, []any{"app", "guarded.example.com"}, nil)
	if got := (VirtualService{}).GuardHost(vs, cfg); got != "guarded.example.com" {
		t.Errorf("GuardHost() = %q", got)
	}
	if got := (VirtualService{}).GuardHost(&corev1.Pod{}, cfg); got != "" {
		t.Errorf("GuardHost(wrong type) = %q, want \"\"", got)
	}
}

func TestVirtualService_Matches(t *testing.T) {
	t.Parallel()
	auto := autoEnabled(config.KindVirtualService)
	withGateways := func(gateways ...any) *unstructured.Unstructured {
		return makeVirtualService(gateways, []any{"app.example.com"}, nil)
	}
	annotated := func(ann map[string]string) *unstructured.Unstructured {
		u := withGateways("public")
		u.SetAnnotations(ann)
		return u
	}
	cases := []struct {
		name string
		obj  metav1.Object
		cfg  *config.Config
		want bool
	}{
		{"auto", withGateways("public"), virtualServiceConfig(auto), true},
		{"auto but disabled", annotated(map[string]string{config.DefaultEnabledAnnotation: "false"}), virtualServiceConfig(auto), false},
		{"enable without annotation", withGateways("public"), virtualServiceConfig(nil), false},
		{"enable with annotation", annotated(map[string]string{config.DefaultEnabledAnnotation: "true"}), virtualServiceConfig(nil), true},
		{"template annotation only", annotated(map[string]string{config.DefaultTemplateAnnotation: "group: apps"}), virtualServiceConfig(nil), true},
		{"no gateways means mesh", withGateways(), virtualServiceConfig(auto), false},
		{"mesh only", withGateways("mesh"), virtualServiceConfig(auto), false},
		{"mesh and gateway", withGateways("mesh", "public"), virtualServiceConfig(auto), true},
		{"filter by short name", withGateways("public"), virtualServiceConfig(auto, "public"), true},
		{"filter by namespaced name", withGateways("istio-gateways/public"), virtualServiceConfig(auto, "public"), true},
		{"filter by any gateway", withGateways("internal", "public"), virtualServiceConfig(auto, "public"), true},
		{"filter without match", withGateways("istio-gateways/internal"), virtualServiceConfig(auto, "public"), false},
		{"filter ignores the namespace part", withGateways("public/internal"), virtualServiceConfig(auto, "public"), false},
		{"wrong type", &corev1.Service{}, virtualServiceConfig(auto), false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := (VirtualService{}).Matches(tt.obj, tt.cfg); got != tt.want {
				t.Errorf("Matches() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVirtualService_ParentAnnotations(t *testing.T) {
	t.Parallel()
	client := fake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{istioGatewayGVR: "GatewayList"})
	for _, gw := range [][2]string{{"apps", "local"}, {"istio-gateways", "public"}} {
		namespace, name := gw[0], gw[1]
		u := &unstructured.Unstructured{}
		u.SetAPIVersion("networking.istio.io/v1")
		u.SetKind("Gateway")
		u.SetNamespace(namespace)
		u.SetName(name)
		u.SetAnnotations(map[string]string{"from": namespace + "/" + name})
		if _, err := client.Resource(istioGatewayGVR).Namespace(namespace).Create(context.Background(), u, metav1.CreateOptions{}); err != nil {
			t.Fatalf("seed gateway: %v", err)
		}
	}

	cases := []struct {
		name     string
		gateways []any
		want     string
	}{
		{"own namespace", []any{"local"}, "apps/local"},
		{"dot namespace", []any{"./local"}, "apps/local"},
		{"other namespace", []any{"istio-gateways/public"}, "istio-gateways/public"},
		{"mesh skipped", []any{"mesh", "istio-gateways/public"}, "istio-gateways/public"},
		{"first gateway wins", []any{"local", "istio-gateways/public"}, "apps/local"},
		{"missing gateway", []any{"absent"}, ""},
		{"mesh only", []any{"mesh"}, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			vs := makeVirtualService(tt.gateways, []any{"app.example.com"}, nil)
			ann := (VirtualService{}).ParentAnnotations(context.Background(), vs, k8s.NewFetcher(client))
			if ann["from"] != tt.want {
				t.Errorf("ParentAnnotations() = %v, want from=%q", ann, tt.want)
			}
		})
	}
	if ann := (VirtualService{}).ParentAnnotations(context.Background(), &corev1.Pod{}, k8s.NewFetcher(client)); ann != nil {
		t.Errorf("ParentAnnotations(wrong type) = %v, want nil", ann)
	}
}
