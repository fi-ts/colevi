package colevi

/*
Copyright © 2023-2026 Thomas von Dein <tom@f-i-ts.de>
Copyright © 2024-2026 Finanz Informatik Technologie Service GmbH & Co KG

Permission is hereby granted, free  of charge, to any person obtaining
a  copy  of this  software  and  associated documentation  files  (the
"Software"), to  deal in  the Software without  restriction, including
without limitation  the rights to  use, copy, modify,  merge, publish,
distribute, sublicense,  and/or sell  copies of  the Software,  and to
permit persons to whom the Software  is furnished to do so, subject to
the following conditions:

The  above  copyright  notice  and this  permission  notice  shall  be
included in all copies or substantial portions of the Software.

THE  SOFTWARE IS  PROVIDED  "AS  IS", WITHOUT  WARRANTY  OF ANY  KIND,
EXPRESS OR  IMPLIED, INCLUDING  BUT NOT LIMITED  TO THE  WARRANTIES OF
MERCHANTABILITY,    FITNESS    FOR    A   PARTICULAR    PURPOSE    AND
NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE
LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
OF CONTRACT, TORT OR OTHERWISE, ARISING  FROM, OUT OF OR IN CONNECTION
WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
*/

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os/exec"
	"sync"
	"time"
)

const (
	// ExitDisabled  is the exit  code a check  needs to exit  with in
	// order to mark it as disabled/not-applicable
	ExitDisabled = 42
)

// RunCollector  is a  collector which  executes scripts  or commands,
// implements Collector interface
type RunCollector struct {
	*CollectorData
	mu             sync.Mutex
	Code           string // Code contains raw shell code
	Timeout        int    // Timeout execution timeout in seconds
	IgnoreWarnings bool   // IgnoreWarnings when  true, any  output on STDERR  during script or  code execution does NOT  cause collector failure
	Pipe           Pipe   // Pipe is the actual executor, by default we use exec.Cmd, execute bash and pipe shell code into its stdin
	progress       ProgressItem
	haveProgress   bool
}

// NewRunCollector returns a new RunCollector
func NewRunCollector() *RunCollector {
	return &RunCollector{
		CollectorData: &CollectorData{pass: "pass", fail: "fail", disabled: "disabled"},
		Pipe:          &Bash{},
	}
}

// WithCode sets the shell code to execute
func (c *RunCollector) WithCode(code string) *RunCollector {
	c.Code = code

	return c
}

// WithTimeout sets the execution timeout
func (c *RunCollector) WithTimeout(t int) *RunCollector {
	c.Timeout = t

	return c
}

// WithIgnoreWarnings enables/disables to ignore warnings during shell
// execution, that  is things printed  to stderr during  execution but
// with exit code 0
func (c *RunCollector) WithIgnoreWarnings(ignore bool) *RunCollector {
	c.IgnoreWarnings = ignore

	return c
}

// WithPipe sets the pipe to use for execution
func (c *RunCollector) WithPipe(p Pipe) *RunCollector {
	c.Pipe = p

	return c
}

// WithData initializes the collector data
func (c *RunCollector) WithData(d *CollectorData) *RunCollector {
	c.CollectorData = d

	return c
}

// WithProgressItem adds a progress item
func (c *RunCollector) WithProgressItem(item ProgressItem) {
	c.progress = item
	c.haveProgress = true
}

// LogValue pretty prints a collector meta data, used by slog
func (c *RunCollector) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("code", c.Code),
		slog.String("name", c.Name),
		slog.String("title", c.Title),
	)
}

// Execute executes a particular  collector script and collects output,
// error output and exec status.
func (c *RunCollector) Execute(env []string) {
	slog.Debug("Executing Collector", "execcollector", c)

	c.mu.Lock()
	defer c.mu.Unlock()

	timeoutCtx, cancel := context.WithTimeout(context.Background(),
		time.Duration(c.Timeout)*time.Second)
	defer cancel()

	c.Pipe.SetContext(timeoutCtx)
	c.Pipe.SetStdin(c.Code)
	c.Pipe.SetEnv(env)

	errbuf := &bytes.Buffer{}
	c.Pipe.SetStderr(errbuf)

	done := make(chan bool)
	start := time.Now()
	ticker := time.NewTicker(20 * time.Millisecond)
	exit := 0

	go func() {
		out, err := c.Pipe.Output()

		c.Output = string(out)
		c.ErrorString = errbuf.String()
		c.Error = err

		if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
			c.ErrorString = "Timeout"
		}

		if c.ErrorString == "" {
			switch c.Error {
			case nil:
				c.Success = true
			default:
				if exiterr, ok := errors.AsType[*exec.ExitError](err); ok {
					if exiterr.ExitCode() == ExitDisabled {
						c.Disabled = true
						c.Success = true
					}

					exit = exiterr.ExitCode()
				}
				c.ErrorString = c.Error.Error()
			}
		} else if c.IgnoreWarnings && c.Error == nil {
			c.Success = true
		}

		slog.Debug("executed collector",
			"collector", c.Name,
			"output", c.Output,
			"errorstring", c.ErrorString,
			"failed", c.Error,
			"success", c.Success,
			"disabled", c.Disabled,
			"exit", exit,
			"result", c.Result(),
		)

		if c.haveProgress {
			c.progress.Complete()
		}

		done <- true
	}()

	for {
		select {
		case <-ticker.C:
			if c.haveProgress {
				c.progress.Increment(time.Since(start))
			}
		case <-done:
			return
		}
	}

}

// Data returns the collector data of the exec collector
func (c *RunCollector) Data() *CollectorData {
	return c.CollectorData
}
