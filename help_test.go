package naistrix_test

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/nais/naistrix"
)

func TestHelpFormatting(t *testing.T) {
	for _, noColors := range []bool{false, true} {
		for _, args := range [][]string{
			{"--help"},
			{"help"},
			{"parent", "--help"},
			{"parent", "child", "--help"},
			{"parent", "c", "--help"},
			{"help", "parent", "child"},
			{"child-alias", "--help"},
			{"defaults", "--help"},
			{"defaults", "set", "--help"},
			{"defaults", "get", "--help"},
			{"defaults", "list", "--help"},
			{"defaults", "describe", "--help"},
			{"defaults", "unset", "--help"},
		} {
			name := strings.Join(args, " ")
			if noColors {
				name += "/no-colors"
			}
			t.Run(name, func(t *testing.T) {
				var stdout bytes.Buffer
				app, _, err := naistrix.NewApplication("test", "An <info>application</info>.", "v0.0.0",
					naistrix.ApplicationWithWriter(&stdout),
					naistrix.ApplicationWithPreRunHooks(naistrix.PreRunHook{
						Name: "must-not-run",
						RunFunc: func(context.Context, *naistrix.OutputWriter) error {
							t.Error("help must not run hooks")
							return nil
						},
					}),
				)
				if err != nil {
					t.Fatal(err)
				}
				child := &naistrix.Command{
					Name:            "child",
					Aliases:         []string{"c"},
					TopLevelAliases: []string{"child-alias"},
					Title:           "A <info>child</info> command.",
					Description: strings.TrimSpace(heredoc.Doc(`
						Use <info>--team <team></info>.

						<warn>Be careful.</warn> <error>Something failed.</error>

						<info>First line.
						Second line.</info>

						Keep <env> visible.
					`)),
					Flags: &struct {
						Team string `usage:"Choose a <info>team</info>."`
					}{},
					WizardFunc: func(context.Context, *naistrix.OutputWriter) ([]string, error) {
						t.Error("help and generated docs must not run the wizard")
						return nil, nil
					},
					RunFunc: completionMustNotRun(t),
				}
				if err := app.AddCommand(&naistrix.Command{
					Name: "parent", Title: "A <warn>parent</warn> command.",
					Description: "Parent <info>documentation</info>.", SubCommands: []*naistrix.Command{child},
				}); err != nil {
					t.Fatal(err)
				}
				invocation := append([]string{"--config", filepath.Join(t.TempDir(), "missing.yaml")}, args...)
				if noColors {
					invocation = append([]string{"--no-colors"}, invocation...)
				}
				if err := app.Run(naistrix.RunWithArgs(invocation)); err != nil {
					t.Fatal(err)
				}
				got := stdout.String()
				for _, unwanted := range []string{"<info>", "</info>", "<warn>", "</warn>", "<error>", "</error>"} {
					if strings.Contains(got, unwanted) {
						t.Errorf("help contains unrendered tag %q:\n%s", unwanted, got)
					}
				}
				if noColors && strings.Contains(got, "\x1b[") {
					t.Errorf("--no-colors help contains ANSI escape sequences: %q", got)
				}
				childHelp := args[0] == "parent" && len(args) > 2 || args[0] == "help" && len(args) > 1 || args[0] == "child-alias"
				if strings.Contains(got, "Interactive wizard:") != childHelp {
					t.Errorf("unexpected wizard section in help (want present: %v):\n%s", childHelp, got)
				}
				if childHelp {
					if noColors && !strings.Contains(got, "Run test parent child in an interactive terminal") {
						t.Errorf("help is missing the wizard invocation:\n%s", got)
					}
					for _, want := range []string{"Use --team <team>.", "Be careful.", "Something failed.", "First line.\nSecond line.", "Keep <env> visible.", "Choose a team."} {
						if !strings.Contains(got, want) {
							t.Errorf("missing %q in help:\n%s", want, got)
						}
					}
				}
				// Help rendering must not mutate the source used by generated documentation.
				dir := t.TempDir()
				if err := app.GenerateDocs(naistrix.GenerateDocsWithTargetDir(dir)); err != nil {
					t.Fatal(err)
				}
				content := readFile(t, filepath.Join(dir, "test_parent_child.md"))
				if !strings.Contains(content, "Use `--team <team>`.") || !strings.Contains(content, "**Be careful.**") {
					t.Errorf("help rendering changed generated documentation:\n%s", content)
				}
				if !strings.Contains(content, "## Interactive wizard\n\nRun `test parent child` in an interactive terminal") {
					t.Errorf("generated documentation is missing the wizard section:\n%s", content)
				}
				if content := readFile(t, filepath.Join(dir, "test_parent.md")); strings.Contains(content, "## Interactive wizard") {
					t.Errorf("generated documentation for parent contains a wizard section:\n%s", content)
				}
			})
		}
	}
}
