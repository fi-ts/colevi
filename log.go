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
	mu   sync.Mutex
	Log  string        // Logfile
	Data CollectorData // collected data
}

// LogValue pretty prints a collector meta data, used by slog
func (collector *LogCollector) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("log", collector.Log),
		slog.String("name", collector.Data.Name),
		slog.String("title", collector.Data.Title),
	)
}

// Execute reads the logfile and adds its contents to collector data
func (collector *LogCollector) Execute(env []string) {
	slog.Debug("Executing Collector", "logcollector", collector)

	collector.mu.Lock()
	defer collector.mu.Unlock()

	output, err := os.ReadFile(collector.Log)
	if err != nil {
		collector.Data.Error = err
		collector.Data.ErrorString = err.Error()
	} else {
		collector.Data.Output = string(output)
		collector.Data.Success = true
	}

	slog.Debug("checked image attachment",
		"collector", collector.Data.Name,
		"log", collector.Log,
		"output", collector.Data.Output,
		"error", collector.Data.ErrorString,
		"success", collector.Data.Success)
}

// GetData returns the collector data of the exec collector
func (collector *LogCollector) GetData() *CollectorData {
	return &collector.Data
}
