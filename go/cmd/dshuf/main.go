package main

import (
	"bytes"
	"context"
	"fmt"
	"github.com/alecthomas/kong"
	"github.com/bbjubjub2494/dshuf/go/dshuf"
	"io"
	"os"
	"time"
)

func fetchRandomness(beacon *uint64) ([]byte, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client, err := dshuf.DefaultClient()
	if err != nil {
		return nil, err
	}

	if beacon == nil {
		info, err := client.Info(ctx)
		if err != nil {
			return nil, err
		}
		rn := client.RoundAt(time.Now().Add(info.Period))
		fmt.Fprintf(os.Stderr, "beacon: %d\n", rn)
		for rep := range client.Watch(ctx) {
			if rep.Round() == rn {
				return rep.Randomness(), nil
			}
		}
		return nil, fmt.Errorf("failed to watch Drand!")
	} else {
		rep, err := client.Get(ctx, *beacon)
		if err != nil {
			return nil, err
		}
		return rep.Randomness(), nil
	}
}

var cli struct {
	HeadCount   *int    `short:"n" long:"head-count" placeholder:"COUNT" help:"output at most this many lines"`
	Output      *string `short:"o" placeholder:"FILE" help:"write result to FILE instead of standard output"`
	Beacon      *uint64 `short:"b" required:"" help:"round number of beacon to use for randomness"`
	Repetitions bool    `short:"r" long:"repeat" help:"output lines can be repeated"`
	File        string  `arg:"" optional:"" type:"existingfile"`
	ZeroSep     bool    `short:"z" long:"zero-terminated" help:"line delimiter is NUL, not newline"`
}

func main() {
	ctx := kong.Parse(&cli)

	var err error
	inputFile := os.Stdin
	if cli.File != "" && cli.File != "-" {
		inputFile, err = os.Open(cli.File)
		ctx.FatalIfErrorf(err)
	}

	randomness, err := fetchRandomness(cli.Beacon)
	ctx.FatalIfErrorf(err)

	input, err := io.ReadAll(inputFile)
	ctx.FatalIfErrorf(err)
	if inputFile != os.Stdin {
		ctx.FatalIfErrorf(inputFile.Close())
	}
	output := os.Stdout
	if cli.Output != nil {
		output, err = os.Create(*cli.Output)
		ctx.FatalIfErrorf(err)
	}
	separator := []byte("\n")
	if cli.ZeroSep {
		separator = []byte{0}
	}
	writeEntry := func(entry []byte) {
		_, err := output.Write(entry)
		ctx.FatalIfErrorf(err)
		_, err = output.Write(separator)
		ctx.FatalIfErrorf(err)
	}
	entries := bytes.Split(input, separator)
	if len(entries[len(entries)-1]) == 0 {
		entries = entries[:len(entries)-1]
	}
	n := len(entries)
	if cli.HeadCount != nil {
		n = *cli.HeadCount
	}
	if cli.Repetitions {
		c := dshuf.ShuffleWithReplacement(randomness, entries)
		for i := 0; cli.HeadCount == nil || i < n; i++ {
			writeEntry(<-c)
		}
	} else {
		dshuf.ShuffleInplace(randomness, &entries, n)
		for _, e := range entries {
			writeEntry(e)
		}
	}
	if cli.Output != nil {
		ctx.FatalIfErrorf(output.Close())
	}
}
