package main

import (
	"flag"
	"fmt"
	"go-sync-oneway/internal/syncer"
	"log"
	"os"
	"runtime"
)

func main() {
	var (
		source        = flag.String("source", "", "path to the source directory (required)")
		target        = flag.String("target", "", "path to the target directory (required)")
		deleteMissing = flag.Bool("delete-missing", false, "delete files from target if they do not exist in source")
		workers       = flag.Int("workers", runtime.NumCPU(), "number of concurrent I/O workers")
		strategy      = flag.String("strategy", "size-mtime", "comparison strategy: size-mtime | checksum")
		quiet         = flag.Bool("quiet", false, "reduce logging to errors and summary only")
	)
	flag.Parse()

	// Both source and target directories are required
	if *source == "" || *target == "" {
		flag.Usage()
		os.Exit(2)
	}

	// Default logger to stdout
	logger := log.New(os.Stdout, "", log.LstdFlags)
	if *quiet {
		// When quiet mode is enabled, syncer will log only errors and the final summary
	}

	// Initialize the syncer with options from CLI flags
	s, err := syncer.New(syncer.Options{
		SourceDir:     *source,
		TargetDir:     *target,
		DeleteMissing: *deleteMissing,
		Workers:       *workers,
		Strategy:      *strategy,
		Quiet:         *quiet,
		Logger:        logger,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Initialization error: %v\n", err)
		os.Exit(1)
	}

	// Run the synchronization
	summary := s.Run()

	// Print summary and set exit code depending on errors
	if summary.ErrCount > 0 {
		logger.Printf("SUMMARY: copied=%d overwritten=%d deleted=%d errors=%d",
			summary.Copied, summary.Overwritten, summary.Deleted, summary.ErrCount)
		os.Exit(1)
	}
	logger.Printf("SUMMARY: copied=%d overwritten=%d deleted=%d errors=%d",
		summary.Copied, summary.Overwritten, summary.Deleted, summary.ErrCount)
}
