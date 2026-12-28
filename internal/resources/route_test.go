package resources

import (
	"testing"

	"github.com/home-operations/gatus-sidecar/internal/config"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func makeOpenShiftRoute(host, path, termination string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{}
	u.SetAPIVersion("route.openshift.io/v1")
	u.SetKind("Route")
	u.SetName("r")
	u.SetNamespace("default")
	if host != "" {
		_ = unstructured.SetNestedField(u.Object, host, "spec", "host")
	}
	if path != "" {
		_ = unstructured.SetNestedField(u.Object, path, "spec", "path")
	}
	if termination != "" {
		_ = unstructured.SetNestedField(u.Object, termination, "spec", "tls", "termination")
	}
	return u
}

func makeOpenShiftRouteWithAdmittedHost(host string) *unstructured.Unstructured {
	u := makeOpenShiftRoute("", "", "edge")
	_ = unstructured.SetNestedSlice(u.Object, []any{
		map[string]any{"routerName": "default"},
		map[string]any{"host": host, "routerName": "default"},
	}, "status", "ingress")
	return u
}

// makeOpenShiftRouteWithIngressStatus builds a hostless Route whose routers
// reported the given host/admitted pairs, in order.
func makeOpenShiftRouteWithIngressStatus(entries ...[2]string) *unstructured.Unstructured {
	u := makeOpenShiftRoute("", "", "edge")
	ingress := make([]any, 0, len(entries))
	for _, e := range entries {
		ingress = append(ingress, map[string]any{
			"host": e[0],
			"conditions": []any{
				map[string]any{"type": "Admitted", "status": e[1]},
			},
		})
	}
	_ = unstructured.SetNestedSlice(u.Object, ingress, "status", "ingress")
	return u
}

func TestRoute_URL(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		obj  metav1.Object
		want string
	}{
		{"http", makeOpenShiftRoute("app.apps.example.com", "", ""), "http://app.apps.example.com"},
		{"edge", makeOpenShiftRoute("app.apps.example.com", "", "edge"), "https://app.apps.example.com"},
		{"passthrough", makeOpenShiftRoute("app.apps.example.com", "", "passthrough"), "https://app.apps.example.com"},
		{"reencrypt", makeOpenShiftRoute("app.apps.example.com", "", "reencrypt"), "https://app.apps.example.com"},
		{"with path", makeOpenShiftRoute("app.apps.example.com", "/api", "edge"), "https://app.apps.example.com/api"},
		{"root path skipped", makeOpenShiftRoute("app.apps.example.com", "/", "edge"), "https://app.apps.example.com"},
		{"host from status", makeOpenShiftRouteWithAdmittedHost("gen.apps.example.com"), "https://gen.apps.example.com"},
		{"admitted host beats an earlier rejected one", makeOpenShiftRouteWithIngressStatus(
			[2]string{"rejected.apps.example.com", "False"},
			[2]string{"admitted.apps.example.com", "True"},
		), "https://admitted.apps.example.com"},
		{"first host when none is admitted", makeOpenShiftRouteWithIngressStatus(
			[2]string{"a.apps.example.com", "False"},
			[2]string{"b.apps.example.com", "False"},
		), "https://a.apps.example.com"},
		{"no host", makeOpenShiftRoute("", "", "edge"), ""},
		{"empty unstructured", &unstructured.Unstructured{}, ""},
		{"wrong type", &corev1.Service{}, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := (Route{}).URL(tt.obj, nil); got != tt.want {
				t.Errorf("URL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRoute_DefaultConditionsAndGuardHost(t *testing.T) {
	t.Parallel()
	if got := (Route{}).DefaultConditions(); len(got) != 1 || got[0] != "[STATUS] == 200" {
		t.Errorf("DefaultConditions() = %v", got)
	}
	if got := (Route{}).GuardHost(makeOpenShiftRoute("guarded.example.com", "/x", "edge"), nil); got != "guarded.example.com" {
		t.Errorf("GuardHost() = %q", got)
	}
	if got := (Route{}).GuardHost(makeOpenShiftRouteWithIngressStatus(
		[2]string{"rejected.apps.example.com", "False"},
		[2]string{"admitted.apps.example.com", "True"},
	), nil); got != "admitted.apps.example.com" {
		t.Errorf("GuardHost(status) = %q", got)
	}
	if got := (Route{}).GuardHost(&unstructured.Unstructured{}, nil); got != "" {
		t.Errorf("GuardHost(empty) = %q, want \"\"", got)
	}
}

func TestRoute_Matches(t *testing.T) {
	t.Parallel()
	cfg := func(kinds map[string]*config.KindConfig) *config.Config {
		return &config.Config{
			Kinds:              kinds,
			EnabledAnnotation:  config.DefaultEnabledAnnotation,
			TemplateAnnotation: config.DefaultTemplateAnnotation,
		}
	}
	annotated := func(ann map[string]string) *unstructured.Unstructured {
		u := makeOpenShiftRoute("app.example.com", "", "edge")
		u.SetAnnotations(ann)
		return u
	}
	cases := []struct {
		name string
		obj  metav1.Object
		cfg  *config.Config
		want bool
	}{
		{"auto", makeOpenShiftRoute("app.example.com", "", ""), cfg(autoEnabled(config.KindRoute)), true},
		{"auto but disabled", annotated(map[string]string{config.DefaultEnabledAnnotation: "false"}), cfg(autoEnabled(config.KindRoute)), false},
		{"enable without annotation", makeOpenShiftRoute("app.example.com", "", ""), cfg(nil), false},
		{"enable with annotation", annotated(map[string]string{config.DefaultEnabledAnnotation: "true"}), cfg(nil), true},
		{"template annotation only", annotated(map[string]string{config.DefaultTemplateAnnotation: "group: apps"}), cfg(nil), true},
		{"wrong type", &corev1.Service{}, cfg(autoEnabled(config.KindRoute)), false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := (Route{}).Matches(tt.obj, tt.cfg); got != tt.want {
				t.Errorf("Matches() = %v, want %v", got, tt.want)
			}
		})
	}
}
