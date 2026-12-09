package agentpb

const StatusPhaseHeartbeat = "heartbeat"

const (
	WorkloadKindTrino = "trino"
	WorkloadKindSpark = "spark"
)

const (
	ComponentCoordinator = "coordinator"
	ComponentWorker      = "worker"
	ComponentDriver      = "driver"
	ComponentExecutor    = "executor"
)

const (
	ResourceTypeCPU    = "CPU"
	ResourceTypeMemory = "MEMORY"
	ResourceTypeGPU    = "GPU"
)

const (
	UnitVCPU = "vcpu"
	UnitGiB  = "gib"
	UnitGPU  = "gpu"
)
