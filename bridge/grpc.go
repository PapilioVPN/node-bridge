package bridge

import (
	"time"

	"github.com/PapilioVPN/node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func observation(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.AsTime()
}

func decodeHealth(value *nodev1.HealthResponse) Health {
	return Health{Version: value.NodeVersion, Ready: value.Ready, SampledAt: observation(value.SampledAt)}
}

func decodeStats(value *nodev1.StatsResponse) Stats {
	return Stats{
		Ready: value.SampleAvailable, SampledAt: observation(value.SampledAt),
		MemTotal: value.MemTotal, MemUsed: value.MemUsed, CPUCores: value.CpuCores, CPUUsage: value.CpuUsage,
		IncomingBandwidthSpeed: value.IncomingBandwidthSpeed, OutgoingBandwidthSpeed: value.OutgoingBandwidthSpeed,
	}
}

func decodeInfo(value *nodev1.InfoResponse) Info {
	result := Info{
		NodeVersion: value.NodeVersion, OS: value.Os, Architecture: value.Architecture,
		Hostname: value.Hostname, Platform: value.Platform, PlatformVer: value.PlatformVersion,
		Kernel: value.KernelVersion, KernelArch: value.KernelArchitecture,
		VirtSystem: value.VirtualizationSystem, VirtRole: value.VirtualizationRole,
		BootTime: observation(value.BootTime), Uptime: value.UptimeSeconds, CPUModel: value.CpuModel, CPUs: value.LogicalCpus,
		Memory: decodeCapacity(value.Memory), Swap: decodeCapacity(value.Swap), RootDisk: decodeCapacity(value.RootDisk),
		DockerCLI: value.DockerCliAvailable, TUNDevice: value.TunDevicePresent, Unavailable: value.Unavailable,
		Filesystems: make([]Filesystem, 0, len(value.Filesystems)),
		Interfaces:  make([]Interface, 0, len(value.Interfaces)),
	}
	if value.Load != nil {
		result.Load = &Load{One: value.Load.One, Five: value.Load.Five, Fifteen: value.Load.Fifteen}
	}
	for _, entry := range value.Filesystems {
		result.Filesystems = append(result.Filesystems, Filesystem{
			Device: entry.Device, Path: entry.Path, Type: entry.Type, ReadOnly: entry.ReadOnly,
		})
	}
	for _, entry := range value.Interfaces {
		result.Interfaces = append(result.Interfaces, Interface{
			Name: entry.Name, MAC: entry.Mac, MTU: int(entry.Mtu), Up: entry.Up,
			Loopback: entry.Loopback, Addresses: append([]string{}, entry.Addresses...),
		})
	}
	return result
}

func decodeCapacity(value *nodev1.Capacity) *Capacity {
	if value == nil {
		return nil
	}
	return &Capacity{Total: value.TotalBytes, Used: value.UsedBytes, Free: value.AvailableBytes}
}

func decodeEngines(value *nodev1.EnginesResponse) []Engine {
	result := make([]Engine, 0, len(value.Engines))
	for _, engine := range value.Engines {
		result = append(result, Engine{
			Name: engine.Name, SupportedVersion: engine.SupportedVersion, InstalledVersion: engine.InstalledVersion,
			NodeVersion: engine.NodeVersion, Reachable: engine.Reachable, Started: engine.Started,
			CoreVersion: engine.CoreVersion, ExecutionID: engine.ExecutionId, Issue: engine.Issue,
		})
	}
	return result
}
