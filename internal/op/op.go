package op

// Backend is the system an operation talks to.
type Backend string

// The backends Podtalk supports.
const (
	Kubernetes Backend = "kubernetes"
	Docker     Backend = "docker"
)

// Operation describes one Kubernetes or Docker API call. It performs nothing:
// the safety gate classifies it, and only internal/runner carries it out.
//
// Copies share the same Options and Body, so do not change those after building
// an operation. To remember what was approved, keep the Hash, not a copy.
type Operation struct {
	Backend   Backend
	Verb      string            // "get", "list", "patch", "delete", "container.stop"
	Group     string            // "apps"; empty for the core group and for Docker
	Version   string            // "v1"; empty for Docker
	Resource  string            // "pods", "deployments", "containers"
	Namespace string            // empty for cluster-wide resources and for Docker
	Name      string            // empty when listing
	Options   map[string]string // validated settings such as "tailLines" or "replicas"
	Body      []byte            // a patch or manifest; nil for reads
}
