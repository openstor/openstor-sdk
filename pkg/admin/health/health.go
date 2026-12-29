/*
 * OpenStor SDK
 * Copyright 2026 soulteary.
 *
 * Licensed under the Apache License, Version 2.0.
 */

// Package health contains pure JSON wire types for Admin health responses.
// Hardware and OS collection code stays in the server.
package health

import (
	"math/big"
	"time"
)

// CPUInfoStat contains CPU metadata reported by the host.
type CPUInfoStat struct {
	CPU        int32    `json:"cpu"`
	VendorID   string   `json:"vendorId"`
	Family     string   `json:"family"`
	Model      string   `json:"model"`
	Stepping   int32    `json:"stepping"`
	PhysicalID string   `json:"physicalId"`
	CoreID     string   `json:"coreId"`
	Cores      int32    `json:"cores"`
	ModelName  string   `json:"modelName"`
	Mhz        float64  `json:"mhz"`
	CacheSize  int32    `json:"cacheSize"`
	Flags      []string `json:"flags"`
	Microcode  string   `json:"microcode"`
}

// CPUTimesStat contains CPU time counters reported by the host.
type CPUTimesStat struct {
	CPU       string  `json:"cpu"`
	User      float64 `json:"user"`
	System    float64 `json:"system"`
	Idle      float64 `json:"idle"`
	Nice      float64 `json:"nice"`
	Iowait    float64 `json:"iowait"`
	Irq       float64 `json:"irq"`
	Softirq   float64 `json:"softirq"`
	Steal     float64 `json:"steal"`
	Guest     float64 `json:"guest"`
	GuestNice float64 `json:"guestNice"`
}

// DiskIOCountersStat contains disk I/O counters for a device.
type DiskIOCountersStat struct {
	ReadCount        uint64 `json:"readCount"`
	MergedReadCount  uint64 `json:"mergedReadCount"`
	WriteCount       uint64 `json:"writeCount"`
	MergedWriteCount uint64 `json:"mergedWriteCount"`
	ReadBytes        uint64 `json:"readBytes"`
	WriteBytes       uint64 `json:"writeBytes"`
	ReadTime         uint64 `json:"readTime"`
	WriteTime        uint64 `json:"writeTime"`
	IopsInProgress   uint64 `json:"iopsInProgress"`
	IoTime           uint64 `json:"ioTime"`
	WeightedIO       uint64 `json:"weightedIO"`
	Name             string `json:"name"`
	SerialNumber     string `json:"serialNumber"`
	Label            string `json:"label"`
}

// DiskUsageStat contains filesystem capacity and usage values.
type DiskUsageStat struct {
	Path              string  `json:"path"`
	Fstype            string  `json:"fstype"`
	Total             uint64  `json:"total"`
	Free              uint64  `json:"free"`
	Used              uint64  `json:"used"`
	UsedPercent       float64 `json:"usedPercent"`
	InodesTotal       uint64  `json:"inodesTotal"`
	InodesUsed        uint64  `json:"inodesUsed"`
	InodesFree        uint64  `json:"inodesFree"`
	InodesUsedPercent float64 `json:"inodesUsedPercent"`
}

// HostInfoStat contains host operating-system and hardware metadata.
type HostInfoStat struct {
	Hostname             string `json:"hostname"`
	Uptime               uint64 `json:"uptime"`
	BootTime             uint64 `json:"bootTime"`
	Procs                uint64 `json:"procs"`
	OS                   string `json:"os"`
	Platform             string `json:"platform"`
	PlatformFamily       string `json:"platformFamily"`
	PlatformVersion      string `json:"platformVersion"`
	KernelVersion        string `json:"kernelVersion"`
	KernelArch           string `json:"kernelArch"`
	VirtualizationSystem string `json:"virtualizationSystem"`
	VirtualizationRole   string `json:"virtualizationRole"`
	HostID               string `json:"hostId"`
}

// HostTemperatureStat contains one host temperature sensor reading.
type HostTemperatureStat struct {
	SensorKey   string  `json:"sensorKey"`
	Temperature float64 `json:"temperature"`
	High        float64 `json:"sensorHigh"`
	Critical    float64 `json:"sensorCritical"`
}

// HostUserStat contains one logged-in host user session.
type HostUserStat struct {
	User     string `json:"user"`
	Terminal string `json:"terminal"`
	Host     string `json:"host"`
	Started  int    `json:"started"`
}

// MemorySwapMemoryStat contains swap memory statistics.
type MemorySwapMemoryStat struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"usedPercent"`
	Sin         uint64  `json:"sin"`
	Sout        uint64  `json:"sout"`
	PgIn        uint64  `json:"pgIn"`
	PgOut       uint64  `json:"pgOut"`
	PgFault     uint64  `json:"pgFault"`
	PgMajFault  uint64  `json:"pgMajFault"`
}

// MemoryVirtualMemoryStat contains virtual memory statistics.
type MemoryVirtualMemoryStat struct {
	Total          uint64  `json:"total"`
	Available      uint64  `json:"available"`
	Used           uint64  `json:"used"`
	UsedPercent    float64 `json:"usedPercent"`
	Free           uint64  `json:"free"`
	Active         uint64  `json:"active"`
	Inactive       uint64  `json:"inactive"`
	Wired          uint64  `json:"wired"`
	Laundry        uint64  `json:"laundry"`
	Buffers        uint64  `json:"buffers"`
	Cached         uint64  `json:"cached"`
	WriteBack      uint64  `json:"writeBack"`
	Dirty          uint64  `json:"dirty"`
	WriteBackTmp   uint64  `json:"writeBackTmp"`
	Shared         uint64  `json:"shared"`
	Slab           uint64  `json:"slab"`
	Sreclaimable   uint64  `json:"sreclaimable"`
	Sunreclaim     uint64  `json:"sunreclaim"`
	PageTables     uint64  `json:"pageTables"`
	SwapCached     uint64  `json:"swapCached"`
	CommitLimit    uint64  `json:"commitLimit"`
	CommittedAS    uint64  `json:"committedAS"`
	HighTotal      uint64  `json:"highTotal"`
	HighFree       uint64  `json:"highFree"`
	LowTotal       uint64  `json:"lowTotal"`
	LowFree        uint64  `json:"lowFree"`
	SwapTotal      uint64  `json:"swapTotal"`
	SwapFree       uint64  `json:"swapFree"`
	Mapped         uint64  `json:"mapped"`
	VmallocTotal   uint64  `json:"vmallocTotal"`
	VmallocUsed    uint64  `json:"vmallocUsed"`
	VmallocChunk   uint64  `json:"vmallocChunk"`
	HugePagesTotal uint64  `json:"hugePagesTotal"`
	HugePagesFree  uint64  `json:"hugePagesFree"`
	HugePagesRsvd  uint64  `json:"hugePagesRsvd"`
	HugePagesSurp  uint64  `json:"hugePagesSurp"`
	HugePageSize   uint64  `json:"hugePageSize"`
	AnonHugePages  uint64  `json:"anonHugePages"`
}

// ProcessIOCountersStat contains read and write counters for a process.
type ProcessIOCountersStat struct {
	ReadCount  uint64 `json:"readCount"`
	WriteCount uint64 `json:"writeCount"`
	ReadBytes  uint64 `json:"readBytes"`
	WriteBytes uint64 `json:"writeBytes"`
}

// ProcessMemoryInfoStat contains memory statistics for a process.
type ProcessMemoryInfoStat struct {
	RSS    uint64 `json:"rss"`
	VMS    uint64 `json:"vms"`
	HWM    uint64 `json:"hwm"`
	Data   uint64 `json:"data"`
	Stack  uint64 `json:"stack"`
	Locked uint64 `json:"locked"`
	Swap   uint64 `json:"swap"`
}

// ProcessMemoryMapsStat contains one memory mapping entry for a process.
type ProcessMemoryMapsStat struct {
	Path         string `json:"path"`
	Rss          uint64 `json:"rss"`
	Size         uint64 `json:"size"`
	Pss          uint64 `json:"pss"`
	SharedClean  uint64 `json:"sharedClean"`
	SharedDirty  uint64 `json:"sharedDirty"`
	PrivateClean uint64 `json:"privateClean"`
	PrivateDirty uint64 `json:"privateDirty"`
	Referenced   uint64 `json:"referenced"`
	Anonymous    uint64 `json:"anonymous"`
	Swap         uint64 `json:"swap"`
}

// ProcessNumCtxSwitchesStat contains context switch counts for a process.
type ProcessNumCtxSwitchesStat struct {
	Voluntary   int64 `json:"voluntary"`
	Involuntary int64 `json:"involuntary"`
}

// ProcessPageFaultsStat contains page fault counts for a process.
type ProcessPageFaultsStat struct {
	MinorFaults      uint64 `json:"minorFaults"`
	MajorFaults      uint64 `json:"majorFaults"`
	ChildMinorFaults uint64 `json:"childMinorFaults"`
	ChildMajorFaults uint64 `json:"childMajorFaults"`
}

// Latency contains latency percentiles and bounds.
type Latency struct {
	Avg          float64 `json:"avg_secs,omitempty"`
	Percentile50 float64 `json:"percentile50_secs,omitempty"`
	Percentile90 float64 `json:"percentile90_secs,omitempty"`
	Percentile99 float64 `json:"percentile99_secs,omitempty"`
	Min          float64 `json:"min_secs,omitempty"`
	Max          float64 `json:"max_secs,omitempty"`
}

// Throughput contains throughput percentiles and bounds.
type Throughput struct {
	Avg          float64 `json:"avg_bytes_per_sec,omitempty"`
	Percentile50 float64 `json:"percentile50_bytes_per_sec,omitempty"`
	Percentile90 float64 `json:"percentile90_bytes_per_sec,omitempty"`
	Percentile99 float64 `json:"percentile99_bytes_per_sec,omitempty"`
	Min          float64 `json:"min_bytes_per_sec,omitempty"`
	Max          float64 `json:"max_bytes_per_sec,omitempty"`
}

// Info contains SMART and device metadata for a disk.
type Info struct {
	Device string `json:"device"`

	Scsi *ScsiInfo `json:"scsi,omitempty"`
	Nvme *NvmeInfo `json:"nvme,omitempty"`
	Ata  *AtaInfo  `json:"ata,omitempty"`

	Error string `json:"error,omitempty"`
}

// AtaInfo contains ATA SMART metadata for a disk.
type AtaInfo struct {
	LUWWNDeviceID         string `json:"scsiLuWWNDeviceID,omitempty"`
	SerialNum             string `json:"serialNum,omitempty"`
	ModelNum              string `json:"modelNum,omitempty"`
	FirmwareRevision      string `json:"firmwareRevision,omitempty"`
	RotationRate          string `json:"RotationRate,omitempty"`
	ATAMajorVersion       string `json:"MajorVersion,omitempty"`
	ATAMinorVersion       string `json:"MinorVersion,omitempty"`
	SmartSupportAvailable bool   `json:"smartSupportAvailable,omitempty"`
	SmartSupportEnabled   bool   `json:"smartSupportEnabled,omitempty"`
	ErrorLog              string `json:"smartErrorLog,omitempty"`
	Transport             string `json:"transport,omitempty"`
}

// ScsiInfo contains SCSI metadata for a disk.
type ScsiInfo struct {
	CapacityBytes int64  `json:"scsiCapacityBytes,omitempty"`
	ModeSenseBuf  string `json:"scsiModeSenseBuf,omitempty"`
	RespLen       int64  `json:"scsirespLen,omitempty"`
	BdLen         int64  `json:"scsiBdLen,omitempty"`
	Offset        int64  `json:"scsiOffset,omitempty"`
	RPM           int64  `json:"sciRpm,omitempty"`
}

// NvmeInfo contains NVMe metadata for a disk.
type NvmeInfo struct {
	SerialNum       string `json:"serialNum,omitempty"`
	VendorID        string `json:"vendorId,omitempty"`
	FirmwareVersion string `json:"firmwareVersion,omitempty"`
	ModelNum        string `json:"modelNum,omitempty"`
	SpareAvailable  string `json:"spareAvailable,omitempty"`
	SpareThreshold  string `json:"spareThreshold,omitempty"`
	Temperature     string `json:"temperature,omitempty"`
	CriticalWarning string `json:"criticalWarning,omitempty"`

	MaxDataTransferPages        int      `json:"maxDataTransferPages,omitempty"`
	ControllerBusyTime          *big.Int `json:"controllerBusyTime,omitempty"`
	PowerOnHours                *big.Int `json:"powerOnHours,omitempty"`
	PowerCycles                 *big.Int `json:"powerCycles,omitempty"`
	UnsafeShutdowns             *big.Int `json:"unsafeShutdowns,omitempty"`
	MediaAndDataIntegrityErrors *big.Int `json:"mediaAndDataIntgerityErrors,omitempty"`
	DataUnitsReadBytes          *big.Int `json:"dataUnitsReadBytes,omitempty"`
	DataUnitsWrittenBytes       *big.Int `json:"dataUnitsWrittenBytes,omitempty"`
	HostReadCommands            *big.Int `json:"hostReadCommands,omitempty"`
	HostWriteCommands           *big.Int `json:"hostWriteCommands,omitempty"`
}

// HealthInfo is the OpenStor cluster health response.
//
//nolint:revive // HealthInfo is the established exported API name.
type HealthInfo struct {
	TimeStamp time.Time          `json:"timestamp,omitempty"`
	Error     string             `json:"error,omitempty"`
	Perf      PerfInfo           `json:"perf,omitempty"`
	OpenStor  OpenStorHealthInfo `json:"openstor,omitempty"`
	Sys       SysHealthInfo      `json:"sys,omitempty"`
}

// SysHealthInfo includes hardware and system information.
type SysHealthInfo struct {
	CPUInfo    []ServerCPUInfo    `json:"cpus,omitempty"`
	DiskHwInfo []ServerDiskHwInfo `json:"drives,omitempty"`
	OsInfo     []ServerOsInfo     `json:"osinfos,omitempty"`
	MemInfo    []ServerMemInfo    `json:"meminfos,omitempty"`
	ProcInfo   []ServerProcInfo   `json:"procinfos,omitempty"`
	Error      string             `json:"error,omitempty"`
}

// ServerProcInfo includes host process level information.
type ServerProcInfo struct {
	Addr      string       `json:"addr"`
	Processes []SysProcess `json:"processes,omitempty"`
	Error     string       `json:"error,omitempty"`
}

// SysProcess includes process level information about a single process.
type SysProcess struct {
	Pid             int32                      `json:"pid"`
	Background      bool                       `json:"background,omitempty"`
	CPUPercent      float64                    `json:"cpupercent,omitempty"`
	Children        []int32                    `json:"children,omitempty"`
	CmdLine         string                     `json:"cmd,omitempty"`
	ConnectionCount int                        `json:"connection_count,omitempty"`
	CreateTime      int64                      `json:"createtime,omitempty"`
	Cwd             string                     `json:"cwd,omitempty"`
	Exe             string                     `json:"exe,omitempty"`
	Gids            []int32                    `json:"gids,omitempty"`
	IOCounters      *ProcessIOCountersStat     `json:"iocounters,omitempty"`
	IsRunning       bool                       `json:"isrunning,omitempty"`
	MemInfo         *ProcessMemoryInfoStat     `json:"meminfo,omitempty"`
	MemMaps         *[]ProcessMemoryMapsStat   `json:"memmaps,omitempty"`
	MemPercent      float32                    `json:"mempercent,omitempty"`
	Name            string                     `json:"name,omitempty"`
	Nice            int32                      `json:"nice,omitempty"`
	NumCtxSwitches  *ProcessNumCtxSwitchesStat `json:"numctxswitches,omitempty"`
	NumFds          int32                      `json:"numfds,omitempty"`
	NumThreads      int32                      `json:"numthreads,omitempty"`
	PageFaults      *ProcessPageFaultsStat     `json:"pagefaults,omitempty"`
	Parent          int32                      `json:"parent,omitempty"`
	Ppid            int32                      `json:"ppid,omitempty"`
	Status          string                     `json:"status,omitempty"`
	Tgid            int32                      `json:"tgid,omitempty"`
	Times           *CPUTimesStat              `json:"cputimes,omitempty"`
	Uids            []int32                    `json:"uids,omitempty"`
	Username        string                     `json:"username,omitempty"`
}

// ServerMemInfo includes host virtual and swap memory information.
type ServerMemInfo struct {
	Addr       string                   `json:"addr"`
	SwapMem    *MemorySwapMemoryStat    `json:"swap,omitempty"`
	VirtualMem *MemoryVirtualMemoryStat `json:"virtualmem,omitempty"`
	Error      string                   `json:"error,omitempty"`
}

// ServerOsInfo includes host operating-system information.
type ServerOsInfo struct {
	Addr    string                `json:"addr"`
	Info    *HostInfoStat         `json:"info,omitempty"`
	Sensors []HostTemperatureStat `json:"sensors,omitempty"`
	Users   []HostUserStat        `json:"users,omitempty"`
	Error   string                `json:"error,omitempty"`
}

// ServerCPUInfo includes CPU and timer stats of one node.
type ServerCPUInfo struct {
	Addr     string         `json:"addr"`
	CPUStat  []CPUInfoStat  `json:"cpu,omitempty"`
	TimeStat []CPUTimesStat `json:"time,omitempty"`
	Error    string         `json:"error,omitempty"`
}

// OpenStorHealthInfo includes OpenStor configuration information.
type OpenStorHealthInfo struct {
	Info   interface{} `json:"info,omitempty"`
	Config interface{} `json:"config,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// ServerDiskHwInfo includes usage counters, disk counters and partitions.
type ServerDiskHwInfo struct {
	Addr       string                        `json:"addr"`
	Usage      []*DiskUsageStat              `json:"usages,omitempty"`
	Partitions []PartitionStat               `json:"partitions,omitempty"`
	Counters   map[string]DiskIOCountersStat `json:"counters,omitempty"`
	Error      string                        `json:"error,omitempty"`
}

// PartitionStat includes disk partition metadata and SMART data.
type PartitionStat struct {
	Device     string `json:"device"`
	Mountpoint string `json:"mountpoint,omitempty"`
	Fstype     string `json:"fstype,omitempty"`
	Opts       string `json:"opts,omitempty"`
	SmartInfo  Info   `json:"smartInfo,omitempty"`
}

// PerfInfo includes drive and network performance info for the cluster.
type PerfInfo struct {
	DriveInfo   []ServerDrivesInfo    `json:"drives,omitempty"`
	Net         []ServerNetHealthInfo `json:"net,omitempty"`
	NetParallel ServerNetHealthInfo   `json:"net_parallel,omitempty"`
	Error       string                `json:"error,omitempty"`
}

// ServerDrivesInfo contains drive performance for one node.
type ServerDrivesInfo struct {
	Addr     string          `json:"addr"`
	Serial   []DrivePerfInfo `json:"serial,omitempty"`
	Parallel []DrivePerfInfo `json:"parallel,omitempty"`
	Error    string          `json:"error,omitempty"`
}

// DrivePerfInfo contains statistics about a single drive.
type DrivePerfInfo struct {
	Path       string     `json:"endpoint"`
	Latency    Latency    `json:"latency,omitempty"`
	Throughput Throughput `json:"throughput,omitempty"`
	Error      string     `json:"error,omitempty"`
}

// ServerNetHealthInfo contains network health for one node.
type ServerNetHealthInfo struct {
	Addr  string        `json:"addr"`
	Net   []NetPerfInfo `json:"net,omitempty"`
	Error string        `json:"error,omitempty"`
}

// NetPerfInfo contains one-to-one network connectivity statistics.
type NetPerfInfo struct {
	Addr       string     `json:"remote"`
	Latency    Latency    `json:"latency,omitempty"`
	Throughput Throughput `json:"throughput,omitempty"`
	Error      string     `json:"error,omitempty"`
}

// HealthDataType is a typed health data selector.
//
//nolint:revive // HealthDataType is the established exported API name.
type HealthDataType string

// Health data type selectors.
const (
	HealthDataTypePerfDrive      HealthDataType = "perfdrive"
	HealthDataTypePerfNet        HealthDataType = "perfnet"
	HealthDataTypeOpenStorInfo   HealthDataType = "openstorinfo"
	HealthDataTypeOpenStorConfig HealthDataType = "openstorconfig"
	HealthDataTypeSysCPU         HealthDataType = "syscpu"
	HealthDataTypeSysDiskHw      HealthDataType = "sysdiskhw"
	HealthDataTypeSysDocker      HealthDataType = "sysdocker"
	HealthDataTypeSysOsInfo      HealthDataType = "sysosinfo"
	HealthDataTypeSysLoad        HealthDataType = "sysload"
	HealthDataTypeSysMem         HealthDataType = "sysmem"
	HealthDataTypeSysNet         HealthDataType = "sysnet"
	HealthDataTypeSysProcess     HealthDataType = "sysprocess"
)

// HealthDataTypesMap maps query names to health data types.
var HealthDataTypesMap = map[string]HealthDataType{
	"perfdrive":      HealthDataTypePerfDrive,
	"perfnet":        HealthDataTypePerfNet,
	"openstorinfo":   HealthDataTypeOpenStorInfo,
	"openstorconfig": HealthDataTypeOpenStorConfig,
	"syscpu":         HealthDataTypeSysCPU,
	"sysdiskhw":      HealthDataTypeSysDiskHw,
	"sysdocker":      HealthDataTypeSysDocker,
	"sysosinfo":      HealthDataTypeSysOsInfo,
	"sysload":        HealthDataTypeSysLoad,
	"sysmem":         HealthDataTypeSysMem,
	"sysnet":         HealthDataTypeSysNet,
	"sysprocess":     HealthDataTypeSysProcess,
}

// HealthDataTypesList lists all health data selectors.
var HealthDataTypesList = []HealthDataType{
	HealthDataTypePerfDrive,
	HealthDataTypePerfNet,
	HealthDataTypeOpenStorInfo,
	HealthDataTypeOpenStorConfig,
	HealthDataTypeSysCPU,
	HealthDataTypeSysDiskHw,
	HealthDataTypeSysDocker,
	HealthDataTypeSysOsInfo,
	HealthDataTypeSysLoad,
	HealthDataTypeSysMem,
	HealthDataTypeSysNet,
	HealthDataTypeSysProcess,
}

// GetTotalCapacity returns the total capacity of reported usages.
func (s *ServerDiskHwInfo) GetTotalCapacity() (capacity uint64) {
	for _, u := range s.Usage {
		capacity += u.Total
	}
	return
}

// GetTotalFreeCapacity returns the free capacity of reported usages.
func (s *ServerDiskHwInfo) GetTotalFreeCapacity() (capacity uint64) {
	for _, u := range s.Usage {
		capacity += u.Free
	}
	return
}

// GetTotalUsedCapacity returns the used capacity of reported usages.
func (s *ServerDiskHwInfo) GetTotalUsedCapacity() (capacity uint64) {
	for _, u := range s.Usage {
		capacity += u.Used
	}
	return
}
