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
	"sync"
	"time"
)

// RunCollector  is a  collector which  executes scripts  or commands,
// implements Collector interface
type RunCollector struct {
	mu             sync.Mutex
	Code           string         // Code contains raw shell code
	Timeout        int            // Timeout execution timeout in seconds
	IgnoreWarnings bool           // IgnoreWarnings when  true, any  output on STDERR  during script or  code execution does NOT  cause collector failure
	Progress       Progress       // Progress can be used to get feedback signals during execution, for example to print a progress bar
	Pipe           Pipe           // Pipe is the actual executor, by default we use exec.Cmd, execute bash and pipe shell code into its stdin
	data           *CollectorData // Data stores execution results
}

// NewRunCollector returns a new RunCollector
func NewRunCollector() *RunCollector {
	return &RunCollector{
		data: NewCollectorData(),
		Pipe: &Bash{},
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

// WithProgress sets the progress trigger
func (c *RunCollector) WithProgress(p Progress) *RunCollector {
	c.Progress = p

	return c
}

// WithPipe sets the pipe to use for execution
func (c *RunCollector) WithPipe(p Pipe) *RunCollector {
	c.Pipe = p

	return c
}

// WithData initializes the collector data
func (c *RunCollector) WithData(d *CollectorData) *RunCollector {
	c.data = d

	return c
}

// WithResultStrings sets the strings to return as result caption
func (c *RunCollector) WithResultStrings(pass, fail string) *RunCollector {
	data := c.GetData()
	data.pass = pass
	data.fail = fail

	return c
}

// LogValue pretty prints a collector meta data, used by slog
func (c *RunCollector) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("code", c.Code),
		slog.String("name", c.data.Name),
		slog.String("title", c.data.Title),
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

	go func() {
		out, err := c.Pipe.Output()

		c.data.Output = string(out)
		c.data.ErrorString = errbuf.String()
		c.data.Error = err

		if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
			c.data.ErrorString = "Timeout"
		}

		if c.data.ErrorString == "" {
			switch c.data.Error {
			case nil:
				c.data.Success = true
			default:
				c.data.ErrorString = c.data.Error.Error()
			}
		} else if c.IgnoreWarnings && c.data.Error == nil {
			c.data.Success = true
		}

		slog.Debug("executed c",
			"c", c.data.Name,
			"output", c.data.Output,
			"errorstring", c.data.ErrorString,
			"failed", c.data.Error,
			"success", c.data.Success)

		if c.Progress != nil {
			c.Progress.Complete()
		}

		done <- true
	}()

	for {
		select {
		case <-ticker.C:
			if c.Progress != nil {
				c.Progress.Increment(time.Since(start))
			}
		case <-done:
			return
		}
	}

}

// GetData returns the collector data of the exec collector
func (c *RunCollector) GetData() *CollectorData {
	return c.data
}
