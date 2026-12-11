package clusterspec_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/allodium-co/contract/clusterspec"
)

func validWarehouse() clusterspec.WarehouseSpec {
	return clusterspec.WarehouseSpec{ID: "wh-1", Name: "analytics", HeapSizeGb: 2}
}

var trinoSizesAccepted = []string{
	"", "768MB", "1500MB", "1536MB", "3GB", "6GB", "512MB", "1GB", "2GB",
	"1B", "64kB", "1.5GB", "1TB", "1PB",
}

var trinoSizesRejected = []string{
	"1", "1gb", "1Gb", "1KB", "1mb", "1 GB", " 1GB", "1GB ", "1GB\n",
	"1GB\ncatalog.management=dynamic", "-1GB", "+1GB", "1e3MB", ".5GB", "1.GB",
	"GB", "1GiB", "1EB", "1GB;", "1GB\r",
}

func TestWarehouseSpecValidateSizes(t *testing.T) {
	fields := map[string]func(*clusterspec.WarehouseSpec, string){
		"max_query_memory_per_node": func(w *clusterspec.WarehouseSpec, v string) { w.MaxQueryMemoryPerNode = v },
		"max_total_memory_per_node": func(w *clusterspec.WarehouseSpec, v string) { w.MaxTotalMemoryPerNode = v },
		"heap_headroom":             func(w *clusterspec.WarehouseSpec, v string) { w.HeapHeadroom = v },
	}
	for field, set := range fields {
		for _, v := range trinoSizesAccepted {
			t.Run(field+"/accepts/"+v, func(t *testing.T) {
				w := validWarehouse()
				set(&w, v)
				if err := w.Validate(); err != nil {
					t.Fatalf("Validate() with %s=%q = %v, want nil", field, v, err)
				}
			})
		}
		for _, v := range trinoSizesRejected {
			t.Run(field+"/rejects/"+v, func(t *testing.T) {
				w := validWarehouse()
				set(&w, v)
				if err := w.Validate(); err == nil {
					t.Fatalf("Validate() with %s=%q = nil, want an error", field, v)
				}
			})
		}
	}
}

func TestWarehouseSpecValidateVCPUs(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*clusterspec.WarehouseSpec)
		wantErr string
	}{
		{
			name:   "legacy zero vcpus accepted",
			mutate: func(w *clusterspec.WarehouseSpec) { w.VCPUs = 0; w.WorkerVCPUs = 0 },
		},
		{
			name:   "positive coordinator vcpus accepted",
			mutate: func(w *clusterspec.WarehouseSpec) { w.VCPUs = 4 },
		},
		{
			name: "workers with zero worker_vcpus accepted for legacy specs",
			mutate: func(w *clusterspec.WarehouseSpec) {
				w.WorkerMode = clusterspec.WorkerModeStatic
				w.WorkerHeapSizeGb = 2
				w.WorkerVCPUs = 0
			},
		},
		{
			name: "workers with positive worker_vcpus accepted",
			mutate: func(w *clusterspec.WarehouseSpec) {
				w.WorkerMode = clusterspec.WorkerModeKEDA
				w.WorkerHeapSizeGb = 4
				w.VCPUs = 2
				w.WorkerVCPUs = 4
			},
		},
		{
			name:    "negative vcpus rejected",
			mutate:  func(w *clusterspec.WarehouseSpec) { w.VCPUs = -1 },
			wantErr: "vcpus",
		},
		{
			name:    "negative worker_vcpus rejected without workers",
			mutate:  func(w *clusterspec.WarehouseSpec) { w.WorkerVCPUs = -1 },
			wantErr: "worker_vcpus",
		},
		{
			name: "negative worker_vcpus rejected with workers",
			mutate: func(w *clusterspec.WarehouseSpec) {
				w.WorkerMode = clusterspec.WorkerModeStatic
				w.WorkerHeapSizeGb = 2
				w.WorkerVCPUs = -2
			},
			wantErr: "worker_vcpus",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := validWarehouse()
			tc.mutate(&w)
			err := w.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want error mentioning %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Validate() error = %q, want it to mention %q", err, tc.wantErr)
			}
		})
	}
}

func TestSparkClusterSpecValidateExecutorMemory(t *testing.T) {
	accepted := []string{
		"", "512m", "1g", "2g", "4g", "8g", "16g", "32g",
		"1024", "1b", "1B", "1k", "1kb", "1KB", "1m", "1mb", "1M", "1G", "1gb",
		"1t", "1tb", "1p", "1pb",
	}
	rejected := []string{
		"1.5g", "1 g", " 1g", "1g ", "1g\n", "4g\nspark.driver.extraJavaOptions=-Dx",
		"-1g", "g", "1gib", "1e", "1x", "1bb", "1gg", "4g;",
	}
	for _, v := range accepted {
		t.Run("accepts/"+v, func(t *testing.T) {
			s := clusterspec.SparkClusterSpec{ID: "sc-1", ExecutorMemory: v}
			if err := s.Validate(); err != nil {
				t.Fatalf("Validate() with executorMemory=%q = %v, want nil", v, err)
			}
		})
	}
	for _, v := range rejected {
		t.Run("rejects/"+v, func(t *testing.T) {
			s := clusterspec.SparkClusterSpec{ID: "sc-1", ExecutorMemory: v}
			if err := s.Validate(); err == nil {
				t.Fatalf("Validate() with executorMemory=%q = nil, want an error", v)
			}
		})
	}
}

func TestSparkClusterSpecValidatePackages(t *testing.T) {
	accepted := map[string][]string{
		"nil":          nil,
		"empty list":   {},
		"iceberg":      {"org.apache.iceberg:iceberg-spark-runtime-3.5_2.12:1.5.0"},
		"delta":        {"io.delta:delta-core_2.12:3.0.0"},
		"rc version":   {"org.example:lib:2.0.0-rc1"},
		"several":      {"org.apache.iceberg:iceberg-spark-runtime-3.5_2.12:1.5.0", "io.delta:delta-core_2.12:3.0.0"},
		"single chars": {"g:a:1"},
	}
	rejected := []string{
		"a:b:1;cat /tmp/spark-conf/*",
		"a:b:1 && id",
		"a:b:$(id)",
		"a:b:`id`",
		"a:b:1\nid",
		"a:b:1\n",
		"a:b",
		"a:b:c:d",
		"a::1",
		":b:1",
		"a:b:1 ",
		"https://repo1.maven.org/x.jar",
		"",
		"-a:b:1",
	}
	for name, packages := range accepted {
		t.Run("accepts/"+name, func(t *testing.T) {
			s := clusterspec.SparkClusterSpec{ID: "sc-1", Packages: packages}
			if err := s.Validate(); err != nil {
				t.Fatalf("Validate() with packages=%q = %v, want nil", packages, err)
			}
		})
	}
	for _, v := range rejected {
		t.Run("rejects/"+v, func(t *testing.T) {
			s := clusterspec.SparkClusterSpec{ID: "sc-1", Packages: []string{v}}
			err := s.Validate()
			if err == nil {
				t.Fatalf("Validate() with packages=[%q] = nil, want an error", v)
			}
			if !strings.Contains(err.Error(), fmt.Sprintf("%q", v)) {
				t.Errorf("error %q does not name the refused entry %q", err, v)
			}
		})
	}
	t.Run("rejects/valid entry then a bad one", func(t *testing.T) {
		const good, bad = "io.delta:delta-core_2.12:3.0.0", "a:b:1;id"
		s := clusterspec.SparkClusterSpec{ID: "sc-1", Packages: []string{good, bad}}
		err := s.Validate()
		if err == nil {
			t.Fatalf("Validate() with packages=[%q %q] = nil, want an error", good, bad)
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("%q", bad)) || strings.Contains(err.Error(), good) {
			t.Errorf("error %q should name only the refused entry %q", err, bad)
		}
	})
}
