package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"roundfix/internal/baseline"
)

func runBaselineSkillsList(_ context.Context, args []string, stdout, stderr io.Writer) int {
	format := "text"
	help := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--help", "-h":
			help = true
		case "--format":
			i++
			if i == len(args) {
				printBaselineUsageError("baseline skills list", "--format requires a value", stderr)
				return 2
			}
			format = args[i]
			if format != "text" && format != "json" {
				printBaselineUsageError("baseline skills list", fmt.Sprintf("unsupported --format %q; use text or json", format), stderr)
				return 2
			}
		default:
			printBaselineUsageError("baseline skills list", fmt.Sprintf("unexpected argument %q", args[i]), stderr)
			return 2
		}
	}
	if help {
		if _, err := io.WriteString(stdout, commandUsage("baseline skills list")); err != nil {
			fmt.Fprintln(stderr, "roundfix:", err)
			return 1
		}
		return 0
	}
	catalog, err := baseline.LoadEmbeddedCatalog()
	if err != nil {
		fmt.Fprintln(stderr, "roundfix:", err)
		return 1
	}
	list, err := catalog.RequiredSkillsList()
	if err != nil {
		fmt.Fprintln(stderr, "roundfix:", err)
		return 1
	}
	var output bytes.Buffer
	if format == "json" {
		encoder := json.NewEncoder(&output)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(list); err != nil {
			fmt.Fprintln(stderr, "roundfix:", err)
			return 1
		}
	} else {
		for _, module := range list.Modules {
			printBaselineProfileList(&output, module.Module, module.Skills)
		}
	}
	if _, err := output.WriteTo(stdout); err != nil {
		fmt.Fprintln(stderr, "roundfix:", err)
		return 1
	}
	return 0
}
