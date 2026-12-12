package monitor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/andreasisaak/heavy/internal/daemon"
)

type Dependencies struct {
	StateDirectory string
	Connect        func() (*daemon.Connection, error)
	Process        func(pid int) (Process, error)
	PID            int
	Session        string
	Stdout         io.Writer
	Stderr         io.Writer
	FindFor        time.Duration
	RetryPause     time.Duration
	Now            func() time.Time
	OutageNotice   time.Duration
}

type Process struct {
	Parent  int
	Program string
	Started time.Time
}

func Run(ctx context.Context, deps Dependencies) error {
	whom, err := locate(ctx, deps)
	if ctx.Err() != nil {
		return nil
	}
	if err != nil {
		return err
	}
	var away time.Time
	told := false
	back := func() error {
		away = time.Time{}
		if !told {
			return nil
		}
		told = false
		return notify(deps.Stdout, "heavy: the queue daemon answers again at "+deps.Now().Format("15:04:05"))
	}
	for {
		err := follow(ctx, deps, whom, back)
		if ctx.Err() != nil {
			return nil
		}
		var reason lost
		if !errors.As(err, &reason) {
			return err
		}
		if away.IsZero() {
			away = deps.Now()
		}
		fmt.Fprintf(deps.Stderr, "heavy: %s, subscribing again\n", reason)
		if !told && deps.Now().Sub(away) >= deps.OutageNotice {
			line := fmt.Sprintf("heavy: the queue daemon is unreachable since %s (%s); your runs keep running and heavy keeps trying",
				away.Format("15:04:05"), reason)
			if err := notify(deps.Stdout, line); err != nil {
				return err
			}
			told = true
		}
		if !pause(ctx, deps.RetryPause) {
			return nil
		}
	}
}

func notify(stdout io.Writer, line string) error {
	if _, err := io.WriteString(stdout, line+"\n"); err != nil {
		return fmt.Errorf("heavy: writing a notice to stdout: %w", err)
	}
	return nil
}

func pause(ctx context.Context, length time.Duration) bool {
	timer := time.NewTimer(length)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
