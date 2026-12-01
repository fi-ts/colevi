package colevi_test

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
	"testing"

	"github.com/fi-ts/colevi"
)

type CollectorTests struct {
	name   string
	output string
	expect string
	width  int
}

func TestBreakLongLines(t *testing.T) {
	t.Parallel()

	var ctests = []CollectorTests{
		{
			name:   "short",
			output: "a short line",
			expect: "a short line",
			width:  16,
		},
		{
			name:   "multiple",
			output: "abcdefghiklmopqrs",
			expect: "abcd   \\\n  efgh \\\n  iklm \\\n  opqr \\\n  s",
			width:  4,
		},
	}

	for _, test := range ctests {
		collector := colevi.NewRunCollector().
			WithData(
				&colevi.CollectorData{
					Output:       test.output,
					MaxLineWidth: test.width,
				},
			)

		collector.GetData().BreakLongLines()

		if test.expect != collector.GetData().Output {
			t.Errorf("%s did not break into expected result\n--Expect:\n%s>\n-----Got:\n%s>\n",
				test.name, test.expect, collector.GetData().Output)

		}
	}
}
