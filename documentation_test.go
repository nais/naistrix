package naistrix_test

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/nais/naistrix"
	"github.com/nais/naistrix/clidoc"
)

func TestDocumentation(t *testing.T) {
	app, _, err := naistrix.NewApplication("myapp", "Test application", "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	aliases := []string{"show", "get"}
	err = app.AddCommand(&naistrix.Command{
		Name: "app", Title: "Applications",
		SubCommands: []*naistrix.Command{
			{Name: "old", Title: "Old command", Deprecated: naistrix.DeprecatedWithoutReplacement()},
			{
				Name: "list", Title: "List applications", Description: "List <info>apps</info> for <team>.",
				Aliases: aliases, TopLevelAliases: []string{"apps"},
				Flags: &struct {
					All bool `short:"a" usage:"Show <warn>everything</warn>"`
				}{},
				Args:     []naistrix.Argument{{Name: "team", Repeatable: true}},
				Examples: []naistrix.CommandExample{{Description: "List <info>apps</info>", Command: "team-a"}},
				RunFunc:  noop,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := app.Documentation()
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "myapp" || doc.SchemaVersion != 1 || len(doc.Commands) == 0 || doc.Commands[0].Name != "app" {
		t.Fatalf("unexpected document: %+v", doc)
	}
	children := doc.Commands[0].Commands
	if len(children) != 2 || children[0].Name != "list" || children[0].Deprecation != nil || children[1].Deprecation == nil {
		t.Fatalf("expected active and deprecated subcommands, got %+v", children)
	}
	c := children[0]
	if c.FullName != "myapp app list" || c.Description != "List `apps` for &lt;team&gt;." ||
		!slices.Equal(c.Aliases, []string{"get", "show"}) || !slices.Equal(c.TopLevelAliases, []string{"apps"}) {
		t.Errorf("unexpected command: %+v", c)
	}
	if !slices.Equal(c.Arguments, []clidoc.Argument{{Name: "team", Repeatable: true}}) ||
		!slices.Equal(c.Examples, []clidoc.Example{{Description: "List apps", Command: "myapp app list team-a"}}) {
		t.Errorf("unexpected arguments or examples: %+v", c)
	}
	if !slices.Contains(c.Flags, clidoc.Flag{Name: "all", Shorthand: "a", Type: "bool", Description: "Show **everything**"}) ||
		!slices.ContainsFunc(c.InheritedFlags, func(f clidoc.Flag) bool { return f.Name == "verbose" }) {
		t.Errorf("unexpected flags: %+v, inherited: %+v", c.Flags, c.InheritedFlags)
	}
	c.Aliases[0] = "modified"
	if !slices.Equal(aliases, []string{"show", "get"}) {
		t.Error("documentation mutated the registered aliases")
	}
}

func TestDocumentationDeprecation(t *testing.T) {
	app, _, err := naistrix.NewApplication("myapp", "Example", "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"new", "--all"}
	dynamic := naistrix.DeprecatedWithReplacementFunc(func(context.Context, *naistrix.Arguments) []string {
		t.Fatal("documentation must not invoke replacement callbacks")
		return nil
	})
	if err := app.AddCommand(
		&naistrix.Command{Name: "old", Title: "Old", Deprecated: naistrix.DeprecatedWithReplacement(args)},
		&naistrix.Command{Name: "dynamic", Title: "Dynamic", Deprecated: dynamic},
		&naistrix.Command{Name: "removed", Title: "Removed", Deprecated: naistrix.DeprecatedWithoutReplacement()},
	); err != nil {
		t.Fatal(err)
	}
	doc, err := app.Documentation()
	if err != nil {
		t.Fatal(err)
	}
	args[0] = "changed"
	want := map[string]string{
		"old":     `{"replacement":["new","--all"]}`,
		"dynamic": `{"dynamicReplacement":true}`,
		"removed": `{}`,
	}
	for _, cmd := range doc.Commands {
		if expected, ok := want[cmd.Name]; ok {
			data, err := json.Marshal(cmd.Deprecation)
			if err != nil || string(data) != expected {
				t.Errorf("%s: got %s, %v; want %s", cmd.Name, data, err, expected)
			}
			delete(want, cmd.Name)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing deprecated commands: %v", want)
	}
}

func TestDocumentationJSON(t *testing.T) {
	app, _, err := naistrix.NewApplication("myapp", "Example", "v1.0.0",
		naistrix.ApplicationWithDefaultsCommandName("config"),
		naistrix.ApplicationWithDefaultsDocumentation(
			naistrix.DefaultDefinition{Key: "TEAM", Title: "Default <info>team</info>"},
			naistrix.DefaultDefinition{Key: "env", Title: "Environment"},
		),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Documentation(); err == nil {
		t.Fatal("expected validation error for unregistered flags")
	}
	if err := app.AddGlobalFlags(&struct{ Team, Env string }{Team: "private-value"}); err != nil {
		t.Fatal(err)
	}
	export := func() []byte {
		t.Helper()
		doc, err := app.Documentation()
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	data := export()
	if !bytes.Equal(data, export()) {
		t.Error("repeated exports differ")
	}
	if bytes.Contains(data, []byte("private-value")) {
		t.Error("JSON contains a local flag value")
	}
	for _, want := range []string{
		`"schemaVersion":1`, `"fullName":"myapp config"`, `"inheritedFlags":`,
		`"configuration":{"defaultsCommand":"myapp config","keys":[{"name":"env","title":"Environment"},{"name":"team","title":"Default ` + "`team`" + `"}]}`,
	} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("JSON is missing %s", want)
		}
	}
}
