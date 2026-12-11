package clusterspec

import (
	"fmt"
	"regexp"
)

const (
	WorkerModeNone   = "none"
	WorkerModeStatic = "static"
	WorkerModeKEDA   = "keda"
)

var validWorkerModes = map[string]bool{"": true, WorkerModeNone: true, WorkerModeStatic: true, WorkerModeKEDA: true}

var (
	trinoDataSize   = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?(B|kB|MB|GB|TB|PB)$`)
	sparkByteString = regexp.MustCompile(`^[0-9]+([kKmMgGtTpP][bB]?|[bB])?$`)
	mavenCoordinate = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*:[A-Za-z0-9][A-Za-z0-9._-]*:[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

func checkSize(field, value string, pattern *regexp.Regexp, want string) error {
	if value == "" || pattern.MatchString(value) {
		return nil
	}
	return fmt.Errorf("%s %q is not %s", field, value, want)
}

type ClusterSpec struct {
	Warehouses      []WarehouseSpec      `json:"warehouses,omitempty"`
	SparkClusters   []SparkClusterSpec   `json:"sparkClusters,omitempty"`
	ToolSessions    []ToolSessionSpec    `json:"toolSessions,omitempty"`
	ServiceAccounts []ServiceAccountSpec `json:"serviceAccounts,omitempty"`
}

type WarehouseSpec struct {
	ID                    string `json:"id"`
	TenantID              string `json:"tenant_id,omitempty"`
	Name                  string `json:"name"`
	Profile               string `json:"profile,omitempty"`
	HeapSizeGb            int    `json:"heap_size_gb,omitempty"`
	VCPUs                 int    `json:"vcpus,omitempty"`
	MaxQueryMemoryPerNode string `json:"max_query_memory_per_node,omitempty"`
	MaxTotalMemoryPerNode string `json:"max_total_memory_per_node,omitempty"`
	HeapHeadroom          string `json:"heap_headroom,omitempty"`
	WorkerMode            string `json:"worker_mode,omitempty"`
	WorkerProfile         string `json:"worker_profile,omitempty"`
	WorkerHeapSizeGb      int    `json:"worker_heap_size_gb,omitempty"`
	WorkerVCPUs           int    `json:"worker_vcpus,omitempty"`
	WorkerMinReplicas     int    `json:"worker_min_replicas,omitempty"`
	WorkerMaxReplicas     int    `json:"worker_max_replicas,omitempty"`
	IdleTimeoutMins       int    `json:"idle_timeout_mins,omitempty"`
}

func (w WarehouseSpec) Validate() error {
	if w.ID == "" {
		return fmt.Errorf("id is required")
	}
	if w.Name == "" {
		return fmt.Errorf("name is required")
	}
	if !validWorkerModes[w.WorkerMode] {
		return fmt.Errorf("invalid worker_mode %q", w.WorkerMode)
	}
	if w.HeapSizeGb < 1 {
		return fmt.Errorf("heap_size_gb must be at least 1")
	}
	if w.VCPUs < 0 {
		return fmt.Errorf("vcpus must be non-negative")
	}
	hasWorkers := w.WorkerMode == WorkerModeStatic || w.WorkerMode == WorkerModeKEDA
	if hasWorkers && w.WorkerHeapSizeGb < 1 {
		return fmt.Errorf("worker_heap_size_gb must be at least 1 when workers are enabled")
	}
	if w.WorkerVCPUs < 0 {
		return fmt.Errorf("worker_vcpus must be non-negative")
	}
	if w.WorkerMinReplicas < 0 {
		return fmt.Errorf("worker_min_replicas must be non-negative")
	}
	if w.WorkerMaxReplicas < 0 {
		return fmt.Errorf("worker_max_replicas must be non-negative")
	}
	if w.WorkerMaxReplicas > 0 && w.WorkerMinReplicas > w.WorkerMaxReplicas {
		return fmt.Errorf("worker_min_replicas (%d) exceeds worker_max_replicas (%d)", w.WorkerMinReplicas, w.WorkerMaxReplicas)
	}
	if w.IdleTimeoutMins < 0 {
		return fmt.Errorf("idle_timeout_mins must be non-negative")
	}
	for _, f := range []struct{ field, value, example string }{
		{"max_query_memory_per_node", w.MaxQueryMemoryPerNode, "768MB"},
		{"max_total_memory_per_node", w.MaxTotalMemoryPerNode, "1536MB"},
		{"heap_headroom", w.HeapHeadroom, "512MB"},
	} {
		if err := checkSize(f.field, f.value, trinoDataSize, "a Trino data size such as "+f.example); err != nil {
			return err
		}
	}
	return nil
}

type SparkClusterSpec struct {
	ID                string   `json:"id"`
	TenantID          string   `json:"tenant_id,omitempty"`
	Name              string   `json:"name,omitempty"`
	ExecutorInstances int      `json:"executorInstances,omitempty"`
	ExecutorMemory    string   `json:"executorMemory,omitempty"`
	ExecutorCores     int      `json:"executorCores,omitempty"`
	DriverVCPUs       int      `json:"driverVCPUs,omitempty"`
	DriverMemoryGB    int      `json:"driverMemoryGB,omitempty"`
	Packages          []string `json:"packages,omitempty"`
}

func (s SparkClusterSpec) Validate() error {
	if s.ID == "" {
		return fmt.Errorf("id is required")
	}
	if err := checkSize("executorMemory", s.ExecutorMemory, sparkByteString, "a Spark byte string such as 4g"); err != nil {
		return err
	}
	for _, p := range s.Packages {
		if !mavenCoordinate.MatchString(p) {
			return fmt.Errorf("packages entry %q is not a Maven coordinate groupId:artifactId:version", p)
		}
	}
	return nil
}
