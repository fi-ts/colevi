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

// Collector is  a generic  collector interface, implemented  by exec,
// image and log collectors. Implementors must embed &CollectorData.
type Collector interface {
	// Execute  runs a collector. The collector  is expected to
	// store execution state internally.
	//
	// It's expected to support concurrency, use sync.Mutex.
	//
	// The env  parameter is being passed as  environment variables to
	// the execution process.
	Execute(env []string)

	// Data returns a pointer to a CollectorData struct.
	Data() *CollectorData

	// WithProgressItem sets a ProgressItem, if needed
	WithProgressItem(item ProgressItem)

	// BreakLongLines wraps long lines to MaxLineWidth
	BreakLongLines()

	// SetSuccess allows to manually set data.Success
	SetSuccess(s bool)

	// SetDisabled allows to manually set data.Disabled
	SetDisabled(d bool)

	// Accessors
	GetNumber() int
	GetName() string
	GetTitle() string
	GetOutput() string
	GetSuccess() bool
	GetError() error
	GetErrorString() string
	ErrorFirstLine() string
	GetResult() string
}
