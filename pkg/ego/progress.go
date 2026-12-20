/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
	"golang.org/x/term"
)

// kitReporter receives the messages of the sync of a kit.
type kitReporter interface {
	// Start is called when the sync of the kit starts.
	Start()
	// Info prints an information message (msg) or shows the text.
	Info(text string, msg interface{})
	// Warning prints a warning message.
	Warning(text string)
	// Progress returns the writer of the git progress or nil
	// for the default.
	Progress() io.Writer
	// Done is called at the end of the sync of the kit.
	Done(results []*specs.ReposcanKit, err error)
}

// logReporter prints the messages with the logger.
type logReporter struct {
	e    *Ego
	opts *SyncOpts
	kit  *EgoKit
}

func (r *logReporter) Start() {
	kit := r.kit
	if kit.Branch == kit.DefaultBranch || kit.Source == KitSourceCustom {
		r.e.syncInfo(r.opts, r.e.Logger.Aurora.Bold(
			fmt.Sprintf(":factory:[%s] Syncing branch %s ...", kit.Name, kit.Branch)))
	} else {
		r.e.syncInfo(r.opts, r.e.Logger.Aurora.Bold(
			fmt.Sprintf(":factory:[%s] Syncing branch %s (non-default) ...",
				kit.Name, r.e.Logger.Aurora.Green(kit.Branch))))
	}
}

func (r *logReporter) Info(text string, msg interface{}) {
	r.e.Logger.InfoC(msg)
}

func (r *logReporter) Warning(text string) {
	r.e.Logger.Warning(fmt.Sprintf("[%s] %s", r.kit.Name, text))
}

func (r *logReporter) Progress() io.Writer { return nil }

func (r *logReporter) Done(results []*specs.ReposcanKit, err error) {
	if err != nil {
		r.e.Logger.Error(fmt.Sprintf("There was an error syncing %s: %s",
			r.kit.Name, err.Error()))
		return
	}
	r.e.syncDone(r.opts, r.kit.Name, r.kit.Branch, results)
}

// The phases of the fetch with the range of the percentage of the bar.
const (
	phaseEnumerating = iota
	phaseCounting
	phaseCompressing
	phaseReceiving
	phaseIndexing
)

var (
	phaseRanges = map[int][2]int64{
		phaseEnumerating: {0, 5},
		phaseCounting:    {5, 20},
		phaseCompressing: {20, 40},
		phaseReceiving:   {40, 90},
		phaseIndexing:    {90, 100},
	}
	gitProgressRegex = regexp.MustCompile(
		`^(?:remote:\s*)?(Enumerating|Counting|Compressing) objects:\s*(?:(\d+)%)?`)
	gitTotalRegex = regexp.MustCompile(`^(?:remote:\s*)?Total \d+`)
)

// syncBars manages the progress bars of the kits synced in parallel.
type syncBars struct {
	e     *Ego
	p     *mpb.Progress
	width int
}

// useBars returns true if the progress bars could be used: the
// output must be a terminal and the git progress must be enabled.
func useBars(opts *SyncOpts) bool {
	return opts.Progress && !opts.Quiet && !opts.Verbose &&
		term.IsTerminal(int(os.Stdout.Fd()))
}

func newSyncBars(e *Ego) *syncBars {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		width = 80
	}
	return &syncBars{
		e: e,
		p: mpb.New(
			mpb.WithOutput(os.Stdout),
			mpb.WithWidth(20),
			mpb.WithRefreshRate(150*time.Millisecond),
		),
		width: width,
	}
}

// Wait waits the end of all bars.
func (s *syncBars) Wait() {
	s.p.Wait()
}

func (s *syncBars) newReporter(kit *EgoKit, kitDir string) *barReporter {
	return &barReporter{
		bars:   s,
		kit:    kit,
		kitDir: kitDir,
		stop:   make(chan struct{}),
	}
}

// barReporter shows the progress of the sync of a kit with a bar.
// The bar is removed at the end and replaced by a line with the result.
type barReporter struct {
	bars   *syncBars
	kit    *EgoKit
	kitDir string
	bar    *mpb.Bar
	stop   chan struct{}
	wg     sync.WaitGroup

	mutex sync.Mutex
	// The last message of git or of the sync.
	text  string
	phase int
	// The value of the bar (0-100).
	current int64
	// Remainder of the git progress not terminated by \r or \n.
	buffer string
	// True if git sent a progress message: without messages
	// the repository is already up to date.
	fetched bool
	// Bytes of the pack received.
	received      int64
	receivedStart time.Time
}

const (
	barNameWidth   = 22
	barBranchWidth = 16
	// Name, branch, bar with bounds and percentage.
	barFixedWidth = barNameWidth + barBranchWidth + 22 + 6
)

func (r *barReporter) Start() {
	r.text = "starting..."
	r.bar = r.bars.p.New(100,
		mpb.BarStyle().Lbound("[").Filler("=").Tip(">").Padding("-").Rbound("]"),
		mpb.PrependDecorators(
			decor.Name(truncate(r.kit.Name, barNameWidth-1), decor.WC{W: barNameWidth, C: decor.DindentRight}),
			decor.Name(truncate(r.kit.Branch, barBranchWidth-1), decor.WC{W: barBranchWidth, C: decor.DindentRight}),
		),
		mpb.AppendDecorators(
			decor.Percentage(decor.WC{W: 5}),
			decor.Any(func(decor.Statistics) string {
				return " " + truncate(r.getText(), r.bars.width-barFixedWidth-1)
			}),
		),
	)

	// Monitor the pack received by go-git.
	r.wg.Add(1)
	go r.monitorPack()
}

func (r *barReporter) getText() string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.text
}

func (r *barReporter) setText(text string) {
	r.mutex.Lock()
	r.text = text
	r.mutex.Unlock()
}

func (r *barReporter) Info(text string, msg interface{}) {
	r.setText(text)
}

func (r *barReporter) Warning(text string) {
	a := r.bars.e.Logger.Aurora
	fmt.Fprintf(r.bars.p, "%s %s %s\n", a.Yellow("!"),
		a.Bold(fmt.Sprintf("%-25s", r.kit.Name)), a.Yellow(text))
	r.setText(text)
}

func (r *barReporter) Progress() io.Writer { return r }

// updateBar moves the bar to the current value. It must be called
// without the mutex: the bar calls the text decorator that uses it.
func (r *barReporter) updateBar() {
	r.mutex.Lock()
	current := r.current
	r.mutex.Unlock()
	if r.bar != nil {
		r.bar.SetCurrent(current)
	}
}

// Write receives the progress messages of git.
func (r *barReporter) Write(data []byte) (int, error) {
	defer r.updateBar()
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.buffer += string(data)
	for {
		idx := strings.IndexAny(r.buffer, "\r\n")
		if idx < 0 {
			break
		}
		line := strings.TrimSpace(r.buffer[:idx])
		r.buffer = r.buffer[idx+1:]
		if line != "" {
			r.parseLine(line)
		}
	}
	return len(data), nil
}

// parseLine updates the phase and the percentage from a message of git.
// It's called with the mutex locked.
func (r *barReporter) parseLine(line string) {
	r.fetched = true

	if gitTotalRegex.MatchString(line) {
		r.setPhase(phaseIndexing, 0)
		r.text = "indexing..."
		return
	}

	m := gitProgressRegex.FindStringSubmatch(line)
	if m != nil {
		phase := phaseEnumerating
		switch m[1] {
		case "Counting":
			phase = phaseCounting
		case "Compressing":
			phase = phaseCompressing
		}
		perc := 0
		if m[2] != "" {
			perc, _ = strconv.Atoi(m[2])
		}
		r.setPhase(phase, perc)
	}
	if r.phase < phaseReceiving {
		r.text = line
	}
}

// setPhase sets the value of the bar from the percentage of the
// phase. It's called with the mutex locked.
func (r *barReporter) setPhase(phase, perc int) {
	if phase < r.phase {
		return
	}
	r.phase = phase
	rng := phaseRanges[phase]
	current := rng[0] + (rng[1]-rng[0])*int64(perc)/100
	if current > r.current {
		r.current = current
	}
}

// monitorPack reads the size of the pack received by go-git, written
// in a temporary file of the objects/pack directory.
func (r *barReporter) monitorPack() {
	defer r.wg.Done()

	pattern := filepath.Join(r.kitDir, ".git", "objects", "pack", "tmp_pack_*")
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.stop:
			return
		case <-ticker.C:
		}

		files, _ := filepath.Glob(pattern)
		size := int64(0)
		for _, f := range files {
			if info, err := os.Stat(f); err == nil {
				size += info.Size()
			}
		}
		if size == 0 {
			continue
		}

		r.mutex.Lock()
		if r.receivedStart.IsZero() {
			r.receivedStart = time.Now()
		}
		r.fetched = true
		if size > r.received {
			r.received = size
		}
		if r.phase <= phaseReceiving {
			r.setPhase(phaseReceiving, 0)
			r.text = fmt.Sprintf("receiving %s (%s/s)", formatBytes(r.received),
				formatBytes(int64(float64(r.received)/
					max(time.Since(r.receivedStart).Seconds(), 0.2))))
		} else {
			r.text = fmt.Sprintf("indexing... (%s received)", formatBytes(r.received))
		}
		r.mutex.Unlock()
		r.updateBar()
	}
}

func (r *barReporter) Done(results []*specs.ReposcanKit, err error) {
	close(r.stop)
	r.wg.Wait()

	a := r.bars.e.Logger.Aurora
	name := a.Bold(fmt.Sprintf("%-25s", r.kit.Name))
	branch := r.kit.Branch
	if branch == "" {
		branch = "(remote HEAD)"
	}

	if err != nil {
		fmt.Fprintf(r.bars.p, "%s %s %s %s\n", a.Red("✘"), name,
			a.Cyan(fmt.Sprintf("%-20s", branch)), a.Red("error (see below)"))
	} else {
		sha1 := ""
		if len(results) > 0 {
			sha1 = results[len(results)-1].CommitSha1
			if len(sha1) > 12 {
				sha1 = sha1[:12]
			}
		}
		status := ""
		r.mutex.Lock()
		if !r.fetched {
			status = " (already up to date)"
		}
		r.mutex.Unlock()
		fmt.Fprintf(r.bars.p, "%s %s %s @ %s%s\n", a.Green("✔"), name,
			a.Cyan(fmt.Sprintf("%-20s", branch)), sha1, status)
	}

	if r.bar != nil {
		r.bar.Abort(true)
		r.bar.Wait()
	}
}

// truncate returns the string truncated to n runes.
func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n <= 3 {
		return string(runes[:n])
	}
	return string(runes[:n-3]) + "..."
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
