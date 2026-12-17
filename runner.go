// Package colevi collects evidence using collectors for compliance reports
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
	"fmt"
	"os"
	"sort"
	"sync"
)

// Stats stores the benchmark check results
type Stats struct {
	Total, Failed, Disabled, Passed int
}

func (counter *Stats) incr() int {
	counter.Total++

	return counter.Total
}

// Runner collects evidence from collectors
type Runner struct {
	Collectors   []Collector // Collectors various collectors (exec,image,log)
	Env          []string    // Env unix environment, go style
	Progress     Progress    // Progress can be used to get feedback signals during execution, for example to print a progress bar
	workers      int         // the number of workers to use in parallel
	success      bool        // final result over all collectors
	counter      *Stats      // internal counter
	pass, fail   string      // for template output
	haveProgress bool
	ignoreP      func(string) bool // Function predicate to ignore certain checks. If a check matches, it will be set to disabled. string arg is the name of the check.
}

// NewRunner returns a new Runner with a default environment and no collectors
func NewRunner() *Runner {
	return &Runner{
		success: true,
		counter: &Stats{},
		Env: []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + os.Getenv("HOME"),
		},
		workers: 1,
		pass:    "pass",
		fail:    "fail",

		// our default ignore predicate, it always returns false, that
		// is, no check will be ignored
		ignoreP: func(n string) bool { return false },
	}
}

// WithIgnoreP allows you  to setup a func to  ignore certain benchmark
// checks.  The func will be called with the names of each check after
// collection is done.
func (r *Runner) WithIgnoreP(f func(name string) bool) *Runner {
	r.ignoreP = f

	return r
}

// WithEnv configures the environment to be supplied to all collectors
func (r *Runner) WithEnv(env []string) *Runner {
	r.Env = env

	return r
}

// WithCollectors  configures collectors.  This method  can be  called
// multiple times, supplied collectors will be appended internally.
func (r *Runner) WithCollectors(collectors []Collector) *Runner {
	for _, c := range collectors {
		c.Data().Number = r.counter.incr()
		r.Collectors = append(r.Collectors, c)
	}

	return r
}

// WithWorkers configures the size of the worker pool.
func (r *Runner) WithWorkers(workers int) *Runner {
	r.workers = workers

	return r
}

// WithResultStrings sets the strings to return as result caption
func (r *Runner) WithResultStrings(pass, fail string) *Runner {
	r.pass = pass
	r.fail = fail

	return r
}

// WithProgress sets the progress trigger
func (r *Runner) WithProgress(p Progress) *Runner {
	r.Progress = p
	r.haveProgress = true

	return r
}

// Execute runs all configured collectors
func (r *Runner) Execute() {
	var namemax int
	var titlemax int

	// first pass, determine max title width
	for _, collector := range r.Collectors {
		if len(collector.Data().Name) > namemax {
			namemax = len(collector.Data().Name)
		}
		if len(collector.Data().Title) > titlemax {
			titlemax = len(collector.Data().Title)
		}
	}

	pool := make(chan bool, r.workers)
	acquire := true

	var wg sync.WaitGroup

	if r.haveProgress {
		r.Progress.Init(&wg)
		r.Progress.MaxWidth(namemax, titlemax)
	}

	// sort collectors by name, slice index will be used as bar priority to force the order
	sort.Slice(r.Collectors, func(i, j int) bool {
		return r.Collectors[i].Data().Number < r.Collectors[j].Data().Number
	})

	// Run  every collector  in a  go-routine using  a worker  pool of
	// r.workers. If there are  more collectors than available workers
	// in the pool, they'll wait until a slot is available.
	for idx, collector := range r.Collectors {
		if r.haveProgress {
			collector.WithProgressItem(r.Progress.Add(idx, collector))
		}

		wg.Go(func() {
			pool <- acquire
			defer func() { <-pool }()

			collector.Execute(r.Env)
		})
	}

	wg.Wait()

	if r.haveProgress {
		r.Progress.Wait()
	}

	r.Genstats()
}

// Genstats [re-]calculates result stats
func (r *Runner) Genstats() {
	r.counter.Disabled = 0
	r.counter.Failed = 0
	r.counter.Passed = 0

	for _, collector := range r.Collectors {
		switch {
		case r.checkIgnore(collector.GetName()), collector.Data().Disabled:
			r.counter.Disabled++

		case !collector.Data().Success:
			r.success = false
			r.counter.Failed++

		default:
			r.counter.Passed++
		}
	}
}

// GetStats returns the stats object
func (r *Runner) GetStats() *Stats {
	return r.counter
}

// Result returns a overall result string
func (r *Runner) Result() string {
	if r.success {
		return r.pass
	}

	return r.fail
}

// ResultPercent returns the percentage of execution fulfilment
func (r *Runner) ResultPercent() string {
	return fmt.Sprintf(
		"%0.2f%% (%d/%d %s)",
		(float32(r.counter.Total-r.counter.Failed)/float32(r.counter.Total))*100,
		r.counter.Total-r.counter.Failed,
		r.counter.Total, r.pass)
}

// ResultPassed returns the number of passed tests
func (r *Runner) ResultPassed() int {
	return r.counter.Total - r.counter.Failed
}

// ResultFailed returns the number of failed tests
func (r *Runner) ResultFailed() int {
	return r.counter.Failed
}

// ResultDisabled returns the number of disabled tests
func (r *Runner) ResultDisabled() int {
	return r.counter.Disabled
}

// checkIgnore  returns true  if name  matches one  of the  configured
// ignore regexes, false if not or if there is no ignore list
func (r *Runner) checkIgnore(name string) bool {
	return r.ignoreP(name)
}
