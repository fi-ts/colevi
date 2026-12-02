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
	"log/slog"
	"os"
	"sync"
)

// LogCollector is a collector for images, implements Collector interface
type LogCollector struct {
	mu           sync.Mutex
	log          string         // Logfile
	data         *CollectorData // collected data
	progress     ProgressItem
	haveProgress bool
}

// NewLogCollector returns a new LogCollector
func NewLogCollector() *LogCollector {
	return &LogCollector{
		data: NewCollectorData(),
	}
}

// WithLog sets the log content
func (c *LogCollector) WithLog(log string) *LogCollector {
	c.log = log

	return c
}

// WithResultStrings sets the strings to return as result caption
func (c *LogCollector) WithResultStrings(pass, fail string) *LogCollector {
	data := c.Data()
	data.pass = pass
	data.fail = fail

	return c
}

func (c *LogCollector) WithProgressItem(item ProgressItem) {
	c.progress = item
	c.haveProgress = true
}

// WithData initializes the collector data
func (c *LogCollector) WithData(d *CollectorData) *LogCollector {
	c.data = d

	return c
}

// LogValue pretty prints a collector meta data, used by slog
func (c *LogCollector) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("log", c.log),
		slog.String("name", c.data.Name),
		slog.String("title", c.data.Title),
	)
}

// Execute reads the logfile and adds its contents to collector data
func (c *LogCollector) Execute(env []string) {
	slog.Debug("Executing Collector", "logcollector", c)

	c.mu.Lock()
	defer c.mu.Unlock()

	output, err := os.ReadFile(c.log)
	if err != nil {
		c.data.Error = err
		c.data.ErrorString = err.Error()
	} else {
		c.data.Output = string(output)
		c.data.Success = true
	}

	slog.Debug("checked image attachment",
		"collector", c.data.Name,
		"log", c.log,
		"output", c.data.Output,
		"error", c.data.ErrorString,
		"success", c.data.Success)
}

// Data returns the collector data of the exec collector
func (c *LogCollector) Data() *CollectorData {
	return c.data
}
