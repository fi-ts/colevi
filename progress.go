package colevi

import (
	"sync"
	"time"
)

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

// Progress interface is  being called by Runner. It  allows to get
// feedback about execution progress.
type Progress interface {
	// Init is  being called  before actual  execution of  collectors
	// start. Use it to initialize it.
	Init(wg *sync.WaitGroup)

	// Add  is  being  called  during  execution  for  each  executed
	// collector. Use it to add a spinner to a bar or the like.
	Add(index int, collector Collector) ProgressItem

	// Wait  is being called after  all go routines have  been started
	// and can be used to wait for your own go routines etc.
	Wait()

	// MaxWidth sets the max width of name+title of all collectors
	MaxWidth(maxname, maxtitle int)
}

// ProgressItem interface is being called by Collector
type ProgressItem interface {
	// Complete is being called when execution is finished
	Complete()

	// Increment is  being called  during execution  every 20ms.  The
	// parameter is the duration the execution took so far.
	Increment(duration time.Duration)
}
