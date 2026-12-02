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
	"sync"
)

// ImageCollector is a collector for images, implements Collector interface
type ImageCollector struct {
	mu           sync.Mutex
	data         *CollectorData
	progress     ProgressItem
	haveProgress bool
}

// NewImageCollector returns a new ImageCollector
func NewImageCollector() *ImageCollector {
	return &ImageCollector{
		data: NewCollectorData(),
	}
}

// WithData initializes the collector data
func (c *ImageCollector) WithData(d *CollectorData) *ImageCollector {
	c.data = d

	return c
}

// WithResultStrings sets the strings to return as result caption
func (c *ImageCollector) WithResultStrings(pass, fail string) *ImageCollector {
	data := c.GetData()
	data.pass = pass
	data.fail = fail

	return c
}

func (c *ImageCollector) WithProgressItem(item ProgressItem) *ImageCollector {
	c.progress = item
	c.haveProgress = true

	return c
}

// LogValue pretty prints a collector meta data, used by slog
func (c *ImageCollector) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("image", c.data.Image),
		slog.String("name", c.data.Name),
		slog.String("title", c.data.Title),
	)
}

// Execute add given image to collector data
func (c *ImageCollector) Execute(env []string) {
	slog.Debug("Executing Collector", "imagecollector", c)

	c.mu.Lock()
	defer c.mu.Unlock()

	slog.Debug("checked image attachment",
		"collector", c.data.Name,
		"image", c.data.Image,
		"success", c.data.Success)
}

// GetData returns the collector data of the exec collector
func (c *ImageCollector) GetData() *CollectorData {
	return c.data
}
