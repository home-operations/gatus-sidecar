package resources

import (
	"context"
	"slices"
	"strings"

	"github.com/home-operations/gatus-sidecar/internal/config"
	"github.com/home-operations/gatus-sidecar/internal/k8s"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// istioMeshGateway is the reserved gateway name for "every sidecar in the
// mesh". It names no Gateway object, and nothing outside the mesh can reach it.
const istioMeshGateway = "mesh"

var (
	virtualServiceGVR = schema.GroupVersionResource{
		Group:    "networking.istio.io",
		Version:  "v1",
		Resource: "virtualservices",
	}
	istioGatewayGVR = schema.GroupVersionResource{
		Group:    "networking.istio.io",
		Version:  "v1",
		Resource: "gateways",
	}
)

// VirtualService keeps Istio's CRD as unstructured — the typed definitions live
// in istio.io/client-go and aren't worth the dependency for a few fields.
type VirtualService struct{}

func (VirtualService) GVR() schema.GroupVersionResource { return virtualServiceGVR }

func (VirtualService) Prefix(cfg *config.Config) string {
	return cfg.Prefix(config.KindVirtualService)
}

func (VirtualService) Convert(u *unstructured.Unstructured) (metav1.Object, error) {
	return u, nil
}

func (VirtualService) Matches(obj metav1.Object, cfg *config.Config) bool {
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		return false
	}
	gateways := virtualServiceGateways(u)
	if len(gateways) == 0 {
		return false
	}
	if len(cfg.GatewayNames) > 0 && !referencesAnyIstioGateway(gateways, cfg.GatewayNames) {
		return false
	}
	return matchesAnnotation(obj, cfg.AutoEnabled(config.KindVirtualService), cfg)
}

func (VirtualService) URL(obj metav1.Object, _ *config.Config) string {
	u, ok := obj.(*unstructured.Unstructured)
	if !ok || virtualServiceIsTCPOnly(u) {
		return ""
	}
	host := virtualServiceHost(u)
	if host == "" {
		return ""
	}
	return formatURL(host, virtualServicePath(u), true)
}

func (VirtualService) DefaultConditions() []string { return httpDefaultConditions }

func (VirtualService) GuardHost(obj metav1.Object) string {
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		return ""
	}
	return virtualServiceHost(u)
}

func (VirtualService) ParentAnnotations(ctx context.Context, obj metav1.Object, fetcher k8s.Fetcher) map[string]string {
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		return nil
	}
	gateways := virtualServiceGateways(u)
	if len(gateways) == 0 {
		return nil
	}
	namespace, name := splitIstioGatewayRef(gateways[0], u.GetNamespace())
	return fetcher.GetAnnotations(ctx, istioGatewayGVR, namespace, name)
}

func virtualServiceGateways(u *unstructured.Unstructured) []string {
	refs, _, _ := unstructured.NestedStringSlice(u.Object, "spec", "gateways")
	return slices.DeleteFunc(refs, func(ref string) bool { return ref == istioMeshGateway })
}

func splitIstioGatewayRef(ref, ownNamespace string) (namespace, name string) {
	namespace, name, found := strings.Cut(ref, "/")
	if !found {
		return ownNamespace, ref
	}
	if namespace == "." {
		return ownNamespace, name
	}
	return namespace, name
}

func referencesAnyIstioGateway(refs, names []string) bool {
	return slices.ContainsFunc(refs, func(ref string) bool {
		_, name := splitIstioGatewayRef(ref, "")
		return slices.Contains(names, name)
	})
}

// virtualServiceHost returns the first public host. spec.hosts may also list
// wildcards and in-cluster Service names, in any order.
func virtualServiceHost(u *unstructured.Unstructured) string {
	hosts, _, _ := unstructured.NestedStringSlice(u.Object, "spec", "hosts")
	for _, host := range hosts {
		if host != "" && !strings.Contains(host, "*") && !isClusterServiceHost(host) {
			return host
		}
	}
	return ""
}

func isClusterServiceHost(host string) bool {
	labels := strings.Split(host, ".")
	return len(labels) == 1 || len(labels) > 2 && labels[2] == "svc"
}

func virtualServiceIsTCPOnly(u *unstructured.Unstructured) bool {
	routes := func(protocol string) int {
		r, _, _ := unstructured.NestedSlice(u.Object, "spec", protocol)
		return len(r)
	}
	return routes("tcp") > 0 && routes("http") == 0 && routes("tls") == 0
}

func virtualServicePath(u *unstructured.Unstructured) string {
	routes, _, _ := unstructured.NestedSlice(u.Object, "spec", "http")
	for _, raw := range routes {
		route, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		matches, _, _ := unstructured.NestedSlice(route, "match")
		for _, rawMatch := range matches {
			match, ok := rawMatch.(map[string]any)
			if !ok || isMeshOnlyMatch(match) {
				continue
			}
			for _, matchType := range []string{"exact", "prefix"} {
				if value, _, _ := unstructured.NestedString(match, "uri", matchType); isProbablePath(value) {
					return value
				}
			}
		}
	}
	return ""
}

func isMeshOnlyMatch(match map[string]any) bool {
	gateways, _, _ := unstructured.NestedStringSlice(match, "gateways")
	return len(gateways) > 0 && !slices.ContainsFunc(gateways, func(ref string) bool {
		return ref != istioMeshGateway
	})
}
