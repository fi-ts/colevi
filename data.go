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

package colevi

import (
	"strings"
)

const (
	MaxLineWidth int = 145
)

// CollectorData stores the actual data colleced by a collector
type CollectorData struct {
	Output               string
	ErrorString          string
	Error                error
	Success, Disabled    bool
	Title                string
	Name                 string
	Number               int
	Image                bool // set to true if output is an image path
	MaxLineWidth         int
	pass, fail, disabled string
}

// NewCollectorData returns a new CollectorData object
func NewCollectorData() *CollectorData {
	return &CollectorData{pass: "pass", fail: "fail"}
}

// WithResultStrings sets the strings to return as result caption
func (data *CollectorData) WithResultStrings(pass, fail, disabled string) *CollectorData {
	data.pass = pass
	data.fail = fail
	data.disabled = disabled

	return data
}

// WithName sets the name of the collector
func (data *CollectorData) WithName(name string) *CollectorData {
	data.Name = name

	return data
}

// WithTitle sets the title of the collector
func (data *CollectorData) WithTitle(title string) *CollectorData {
	data.Title = title

	return data
}

// Result returns result string
func (data *CollectorData) Result() string {
	switch {
	case data.Disabled:
		return data.disabled
	case data.Success:
		return data.pass
	default:
		return data.fail
	}
}

// Accessors
func (data *CollectorData) GetNumber() int {
	return data.Number
}
func (data *CollectorData) GetName() string {
	return data.Name
}
func (data *CollectorData) GetTitle() string {
	return data.Title
}
func (data *CollectorData) GetOutput() string {
	return data.Output
}
func (data *CollectorData) GetSuccess() bool {
	return data.Success
}
func (data *CollectorData) GetError() error {
	return data.Error
}
func (data *CollectorData) GetErrorString() string {
	return data.ErrorString
}
func (data *CollectorData) GetResult() string {
	return data.Result()
}
func (data *CollectorData) IsImage() bool {
	return data.Image
}

// ErrorFirstLine returns the first line of a collected error, the empty string otherwise
func (data *CollectorData) ErrorFirstLine() string {
	if data.ErrorString != "" {
		lines := strings.Split(data.ErrorString, "\n")
		if len(lines) > 0 {
			return lines[0]
		}
	}

	return ""
}

// SetSuccess allows to manually set data.Success
func (data *CollectorData) SetSuccess(s bool) {
	data.Success = s
}

// SetDisabled allows to manually set data.Disabled
func (data *CollectorData) SetDisabled(d bool) {
	data.Disabled = d
}

// BreakLongLines  checks each  line of  a possibly  multiline string,
// splits  it up  into MAX_LINELENGTH  long parts,  indends the  parts
// following  line  1 and  appends  a  backslash  to denote  that  the
// following line is to be appended.
func (data *CollectorData) BreakLongLines() {
	// initialize max line width to default, if unset
	if data.MaxLineWidth == 0 {
		data.MaxLineWidth = MaxLineWidth
	}

	if len(data.Output) <= data.MaxLineWidth {
		return
	}

	out := ""

	for _, line := range strings.Split(data.Output, "\n") {
		out += breakLongLine(line, data.MaxLineWidth)
	}

	data.Output = out
}

// breakLongLine breaks up a line which is too long to fit into a text
// box into multiple lines separated  by backslash.  Broken lines will
// be indented.
func breakLongLine(input string, maxwidth int) string {
	out := strings.Builder{}

	if len(input) <= maxwidth {
		return input + "\n"
	}

	count := (len(input)) / maxwidth
	if len(input) > maxwidth*count {
		count++
	}

	pos := 0

	for i := range count {
		size := maxwidth
		if pos+size >= len(input) {
			size = len(input) - pos
		}
		switch i {
		case 0:
			out.WriteString(input[pos : pos+size])
			out.WriteString("   \\\n")
		case count - 1:
			out.WriteString("  ")
			out.WriteString(input[pos : pos+size])
		default:
			out.WriteString(input[pos : pos+size])
			out.WriteString(" \\\n")
		}

		pos += maxwidth
	}

	return out.String()
}
