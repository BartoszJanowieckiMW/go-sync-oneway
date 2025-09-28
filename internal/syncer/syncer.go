package syncer

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

type Syncer struct {
	opts Options
}

// New creates a new Syncer instance with validated and normalized options.
func New(opts Options) (*Syncer, error) {
	if opts.SourceDir == "" || opts.TargetDir == "" {
		return nil, errors.New("source/target required")
	}
	if opts.Workers <= 0 {
		opts.Workers = runtime.NumCPU()
	}
	absS, _ := filepath.Abs(opts.SourceDir)
	absT, _ := filepath.Abs(opts.TargetDir)
	opts.SourceDir, opts.TargetDir = absS, absT
	if opts.Logger == nil {
		opts.Logger = noopLogger{}
	}
	if opts.Strategy == "" {
		opts.Strategy = "size-mtime"
	}
	return &Syncer{opts: opts}, nil
}

// noopLogger is a dummy logger used when no logger is provided.
type noopLogger struct{}

func (noopLogger) Printf(string, ...any) {}

// Run executes a one-time synchronization from source → target.
// It collects file metadata, computes the diff, and applies all actions
// using a worker pool for parallel I/O.
func (s *Syncer) Run() Summary {
	var sum Summary

	// 1. Collect metadata in parallel
	var src, dst map[string]fileMeta
	var e1, e2 []error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); src, e1 = collectFiles(s.opts.SourceDir) }()
	go func() { defer wg.Done(); dst, e2 = collectFiles(s.opts.TargetDir) }()
	wg.Wait()
	for _, err := range append(e1, e2...) {
		sum.ErrCount++
		if !s.opts.Quiet {
			s.opts.Logger.Printf("ERROR scanning: %v", err)
		}
	}

	// 2. Plan actions (copy/overwrite/delete)
	actions, diffErrs := s.planDiff(src, dst)
	for _, err := range diffErrs {
		sum.ErrCount++
		if !s.opts.Quiet {
			s.opts.Logger.Printf("ERROR diff: %v", err)
		}
	}

	// 3. Execute actions via worker pool
	type job struct{ a action }
	jobs := make(chan job, 1024)
	var wgWorkers sync.WaitGroup

	for i := 0; i < s.opts.Workers; i++ {
		wgWorkers.Add(1)
		go func() {
			defer wgWorkers.Done()
			for j := range jobs {
				switch j.a.Type {
				case actCopyNew, actOverwrite:
					srcPath := filepath.Join(s.opts.SourceDir, j.a.Rel)
					dstPath := filepath.Join(s.opts.TargetDir, j.a.Rel)
					sm := src[j.a.Rel]
					if err := CopyAtomic(srcPath, dstPath, sm.Mode, sm.ModTime); err != nil {
						sum.ErrCount++
						s.opts.Logger.Printf("ERROR copy %s → %s: %v", srcPath, dstPath, err)
					} else {
						if j.a.Type == actCopyNew {
							if !s.opts.Quiet {
								s.opts.Logger.Printf("COPY %s", j.a.Rel)
							}
							sum.Copied++
						} else {
							if !s.opts.Quiet {
								s.opts.Logger.Printf("OVERWRITE %s", j.a.Rel)
							}
							sum.Overwritten++
						}
					}
				case actDelete:
					dstPath := filepath.Join(s.opts.TargetDir, j.a.Rel)
					if err := os.Remove(dstPath); err != nil {
						sum.ErrCount++
						s.opts.Logger.Printf("ERROR delete %s: %v", dstPath, err)
					} else {
						if !s.opts.Quiet {
							s.opts.Logger.Printf("DELETE %s", j.a.Rel)
						}
						sum.Deleted++
					}
				}
			}
		}()
	}

	for _, a := range actions {
		jobs <- job{a: a}
	}
	close(jobs)
	wgWorkers.Wait()

	return sum
}
