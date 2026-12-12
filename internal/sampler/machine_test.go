package sampler_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/andreasisaak/heavy/internal/helper"
	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/platform"
	"github.com/andreasisaak/heavy/internal/sampler"
	"github.com/andreasisaak/heavy/internal/scheduler"
)

var machineStart = time.Date(2026, 11, 8, 12, 0, 0, 0, time.Local)

func hostSample(at time.Duration, swapouts uint64) sampler.HostSample {
	return sampler.HostSample{Time: machineStart.Add(at), FreePercent: 40, MemoryBytes: 48 << 30, Cores: 18, Load1: 3, SwapOutPages: swapouts, PageSize: 16384}
}

func vmSample(free int64, swapped int64) helper.Sample {
	return helper.Sample{MemAvailableBytes: free, SwapOutBytes: swapped, Load1: 2.5, Cores: 8}
}

func TestMachineCombinesTheVMAndTheHost(t *testing.T) {
	machine := sampler.NewMachine()
	for step := time.Duration(0); step <= 12*time.Second; step += 2 * time.Second {
		machine.AddHost(hostSample(step, 100))
		machine.AddVM(machineStart.Add(step), vmSample(1<<30, int64(step/time.Second)*mebibyte))
	}

	got := machine.Measurements(lists.DefaultLoad())

	want := scheduler.Measurements{
		Cores: 8, Load1: 2.5, VMMeasured: true, VMAvailableBytes: 1 << 30, HostFreePercent: 40, HostMemoryBytes: 48 << 30,
		SwapOutBytesPer2s: 2 * mebibyte, PressureFor: 12 * time.Second, RecoveredFor: 0,
	}
	line, measured := machine.VMStatus()
	if !reflect.DeepEqual(got, want) || line != "" || !measured {
		t.Fatalf("Measurements = %+v, status %q, measured %v; want %+v, no status and measured", got, line, measured, want)
	}
}

func TestMachineRecoversOnlyWhenTheVMAndTheHostDo(t *testing.T) {
	machine := sampler.NewMachine()
	for step := time.Duration(0); step <= 40*time.Second; step += 2 * time.Second {
		machine.AddHost(hostSample(step, 100))
		free := int64(1 << 30)
		if step >= 8*time.Second {
			free = 3 << 30
		}
		machine.AddVM(machineStart.Add(step), vmSample(free, 0))
	}
	load := lists.DefaultLoad()
	load.HostRecoveredPercent = 30

	got := machine.Measurements(load)

	if got.RecoveredFor != 32*time.Second || got.PressureFor != 0 {
		t.Fatalf("RecoveredFor %s, PressureFor %s; want 32s and 0", got.RecoveredFor, got.PressureFor)
	}
}

func TestMachineWithoutTheVMMeasuresTheHost(t *testing.T) {
	machine := sampler.NewMachine()
	machine.AddHost(hostSample(0, 100))
	machine.AddVM(machineStart, vmSample(1<<30, 0))
	machine.VMFailed(sampler.ErrNotReachable)
	machine.AddHost(hostSample(2*time.Second, 100))

	got := machine.Measurements(lists.DefaultLoad())

	want := scheduler.Measurements{Cores: 18, Load1: 3, HostFreePercent: 40, HostMemoryBytes: 48 << 30, RecoveredFor: 2 * time.Second}
	line, measured := machine.VMStatus()
	if !reflect.DeepEqual(got, want) || line != platform.Docker+": not measured (docker not reachable)" || measured {
		t.Fatalf("Measurements = %+v, status %q, measured %v; want %+v and not measured", got, line, measured, want)
	}
}

func TestMachineBeforeItsFirstVMSampleSaysSo(t *testing.T) {
	machine := sampler.NewMachine()
	machine.AddHost(hostSample(0, 100))

	if got, measured := machine.VMStatus(); got != platform.Docker+": not measured yet" || measured || machine.Measurements(lists.DefaultLoad()).VMMeasured {
		t.Fatalf("VMStatus = %q, %v", got, measured)
	}
}

func TestMachineTakesAFallingVMSwapCounterAsANewStart(t *testing.T) {
	machine := sampler.NewMachine()
	machine.AddHost(hostSample(0, 100))
	machine.AddVM(machineStart, vmSample(4<<30, 500*mebibyte))
	machine.AddVM(machineStart.Add(2*time.Second), vmSample(4<<30, 4*mebibyte))
	machine.AddVM(machineStart.Add(4*time.Second), vmSample(4<<30, 6*mebibyte))

	if got := machine.Measurements(lists.DefaultLoad()).SwapOutBytesPer2s; got != 2*mebibyte {
		t.Fatalf("SwapOutBytesPer2s = %d, want %d", got, 2*mebibyte)
	}
}

func TestMachineVMFailureOtherThanDockerNamesTheError(t *testing.T) {
	machine := sampler.NewMachine()
	machine.VMFailed(errors.New("heavy: the helper in the VM ended"))

	if got, measured := machine.VMStatus(); got != platform.Docker+": not measured (heavy: the helper in the VM ended)" || measured {
		t.Fatalf("VMStatus = %q, %v", got, measured)
	}
}
