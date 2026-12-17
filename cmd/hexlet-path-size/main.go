package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"code"
	"github.com/urfave/cli/v3"
)

func run(args []string, out, stderr io.Writer) int {
	app := &cli.Command{
		Name:         "hexlet-path-size",
		Usage:        "print size of a file or directory; supports -r (recursive), -H (human-readable), -a (include hidden)",
		ArgsUsage:    "<path>",
		Writer:       out,
		ErrWriter:    stderr,
		OnUsageError: func(_ context.Context, _ *cli.Command, err error, _ bool) error { return err },
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "recursive", Aliases: []string{"r"}, Usage: "recursive size of directories (default: false)"},
			&cli.BoolFlag{Name: "human", Aliases: []string{"H"}, Usage: "human-readable sizes (auto-select unit) (default: false)"},
			&cli.BoolFlag{Name: "all", Aliases: []string{"a"}, Usage: "include hidden files and directories (default: false)"},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			if c.Args().Len() != 1 {
				return fmt.Errorf("expected exactly one path")
			}
			path := c.Args().First()
			size, err := code.GetPathSize(path, c.Bool("recursive"), c.Bool("human"), c.Bool("all"))
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(out, "%s\t%s\n", size, path)
			return err
		},
	}
	if err := app.Run(context.Background(), append([]string{app.Name}, args...)); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
