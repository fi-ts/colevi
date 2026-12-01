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
	"context"
	"io"
	"os/exec"
	"strings"
)

// Bash implements the Pipe interface, it pipes scripts and shell code
// into bash's stdin.
type Bash struct {
	cmd *exec.Cmd
}

func (b *Bash) SetContext(c context.Context) {
	b.cmd = exec.CommandContext(c, "bash")
}

func (b *Bash) SetStdin(s string) {
	b.cmd.Stdin = strings.NewReader(s)
}

func (b *Bash) SetStderr(w io.Writer) {
	b.cmd.Stderr = w
}

func (b *Bash) SetEnv(e []string) {
	b.cmd.Env = e
}

func (b *Bash) Output() ([]byte, error) {
	//nolint: wrapcheck
	return b.cmd.Output()
}
