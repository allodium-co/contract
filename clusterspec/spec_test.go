package clusterspec_test

import (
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
