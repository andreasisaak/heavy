package sampler

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/andreasisaak/heavy/internal/helper"
)

var ErrNotReachable = errors.New("docker not reachable")

const restartAfter = 10 * time.Second

type VMOptions struct {
	Docker      string
	LinuxBinary string
	Image       string
	Container   string
	Timeout     time.Duration
	Now         func() time.Time
	Logger      *slog.Logger
}

type VM struct {
	options  VMOptions
	mutex    sync.Mutex
	running  *helperProcess
	failure  error
	failedAt time.Time
	closed   bool
}

func NewVM(options VMOptions) *VM {
	return &VM{options: options}
}

func (v *VM) Sample() (helper.Sample, error) {
	response, err := v.request(helper.Request{Type: "sample"})
	if err != nil {
		return helper.Sample{}, err
	}
	if response.Sample == nil {
		return helper.Sample{}, fmt.Errorf("heavy: the helper answered %+v to a sample", response)
	}
	return *response.Sample, nil
}

func (v *VM) Find(tag string) ([]helper.Process, error) {
	response, err := v.request(helper.Request{Type: "find", Tag: tag})
	if err != nil {
		return nil, err
	}
	if response.Found == nil {
		return nil, fmt.Errorf("heavy: the helper answered %+v to a find", response)
	}
	return response.Found.Processes, nil
}

func (v *VM) Containers() ([]helper.Container, error) {
	response, err := v.request(helper.Request{Type: "containers"})
	if err != nil {
		return nil, err
	}
	if response.Usage == nil {
		return nil, fmt.Errorf("heavy: the helper answered %+v to a containers request", response)
	}
	return response.Usage.Containers, nil
}

func (v *VM) Signal(tag, signal string, pids []int) (helper.Signaled, error) {
	response, err := v.request(helper.Request{Type: "signal", Tag: tag, Signal: signal, PIDs: pids})
	if err != nil {
		return helper.Signaled{}, err
	}
	if response.Signaled == nil {
		return helper.Signaled{}, fmt.Errorf("heavy: the helper answered %+v to a signal", response)
	}
	return *response.Signaled, nil
}

func (v *VM) Close() error {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	v.closed = true
	if v.running == nil {
		return nil
	}
	err := v.stop(v.running)
	v.running = nil
	return err
}

func (v *VM) request(request helper.Request) (helper.Response, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if v.closed {
		return helper.Response{}, errors.New("heavy: the VM sampler is closed")
	}
	if v.running == nil {
		if v.failure != nil && v.options.Now().Sub(v.failedAt) < restartAfter {
			return helper.Response{}, v.failure
		}
		running, err := v.start()
		if err != nil {
			v.failure, v.failedAt = err, v.options.Now()
			v.options.Logger.Warn("starting the helper in the VM failed", "error", err.Error())
			return helper.Response{}, err
		}
		v.failure, v.running = nil, running
	}
	response, err := v.running.ask(request, v.options.Timeout)
	if err != nil {
		v.options.Logger.Warn("the helper in the VM failed", "request", request.Type, "error", err.Error())
		if stopError := v.stop(v.running); stopError != nil {
			v.options.Logger.Warn("stopping the helper in the VM failed", "error", stopError.Error())
		}
		v.running, v.failure, v.failedAt = nil, err, v.options.Now()
		return helper.Response{}, err
	}
	if response.Error != "" {
		return helper.Response{}, errors.New(response.Error)
	}
	return response, nil
}
