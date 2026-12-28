package resources

import (
	"context"

	"github.com/home-operations/gatus-sidecar/internal/config"
	"github.com/home-operations/gatus-sidecar/internal/k8s"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var routeGVR = schema.GroupVersionResource{
	Group:    "route.openshift.io",
	Version:  "v1",
	Resource: "routes",
}

// Route keeps OpenShift's Route as unstructured — the typed definitions live
// in github.com/openshift/api and aren't worth the dependency for three fields.
type Route struct{}

func (Route) GVR() schema.GroupVersionResource { return routeGVR }

func (Route) Prefix(cfg *config.Config) string { return cfg.Prefix(config.KindRoute) }

func (Route) Convert(u *unstructured.Unstructured) (metav1.Object, error) {
	return u, nil
}

func (Route) Matches(obj metav1.Object, cfg *config.Config) bool {
	if _, ok := obj.(*unstructured.Unstructured); !ok {
		return false
	}
	return matchesAnnotation(obj, cfg.AutoEnabled(config.KindRoute), cfg)
}

func (Route) URL(obj metav1.Object, _ *config.Config) string {
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		return ""
	}
	host := routeHost(u)
	if host == "" {
		return ""
	}
	path, _, _ := unstructured.NestedString(u.Object, "spec", "path")
	if !isProbablePath(path) {
		path = ""
	}
	return formatURL(host, path, routeHasTLS(u))
}

func (Route) DefaultConditions() []string { return httpDefaultConditions }

func (Route) GuardHost(obj metav1.Object, _ *config.Config) string {
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		return ""
	}
	return routeHost(u)
}

func (Route) ParentAnnotations(context.Context, metav1.Object, k8s.Fetcher) map[string]string {
	return nil
}

// routeHost returns spec.host, falling back to a host a router reported in
// status.ingress[].host: the API server leaves spec.host empty when the Route
// sets spec.subdomain, and each router then picks the host. A host a router
// admitted wins; with none admitted, the first reported host keeps the Route
// visible as a failing endpoint.
func routeHost(u *unstructured.Unstructured) string {
	if host, _, _ := unstructured.NestedString(u.Object, "spec", "host"); host != "" {
		return host
	}
	ingress, _, _ := unstructured.NestedSlice(u.Object, "status", "ingress")
	first := ""
	for _, raw := range ingress {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		host, _ := entry["host"].(string)
		if host == "" {
			continue
		}
		if routeIngressAdmitted(entry) {
			return host
		}
		if first == "" {
			first = host
		}
	}
	return first
}

func routeIngressAdmitted(entry map[string]any) bool {
	conditions, _ := entry["conditions"].([]any)
	for _, raw := range conditions {
		c, ok := raw.(map[string]any)
		if ok && c["type"] == "Admitted" && c["status"] == "True" {
			return true
		}
	}
	return false
}

// routeHasTLS reports whether the router serves the Route over TLS. Any
// termination (edge, passthrough, reencrypt) means https on the router.
func routeHasTLS(u *unstructured.Unstructured) bool {
	termination, _, _ := unstructured.NestedString(u.Object, "spec", "tls", "termination")
	return termination != ""
}
