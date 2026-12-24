package naistrix_test

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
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
	if got, want := doc.Commands[0].Synopsis, "myapp app COMMAND"; got != want {
		t.Errorf("parent synopsis = %q, want %q", got, want)
	}
	children := doc.Commands[0].Commands
	if len(children) != 2 || children[0].Name != "list" || children[0].Deprecation != nil || children[1].Deprecation == nil {
		t.Fatalf("expected active and deprecated subcommands, got %+v", children)
	}
	c := children[0]
	if got, want := c.Synopsis, "myapp app list TEAM [TEAM...] [flags]"; got != want {
		t.Errorf("leaf synopsis = %q, want %q", got, want)
	}
	if c.FullName != "myapp app list" || c.Description != "List `apps` for &lt;team&gt;." ||
		!slices.Equal(c.Aliases, []string{"get", "show"}) || !slices.Equal(c.TopLevelAliases, []string{"apps"}) {
		t.Errorf("unexpected command: %+v", c)
	}
	if !reflect.DeepEqual(c.Arguments, []clidoc.Argument{{Name: "team", Repeatable: true}}) ||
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

func TestDocumentationArguments(t *testing.T) {
	app, _, err := naistrix.NewApplication("myapp", "Example", "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	choices := []string{"Test", "Live"}
	extensions := []string{"yaml", "yml"}
	err = app.AddCommand(&naistrix.Command{
		Name: "apply", Title: "Apply", RunFunc: noop,
		Args: []naistrix.Argument{
			{Name: "mode", Description: "Select a <info>mode</info>", Prompt: "Choose mode", Choices: choices, ChoicesCaseInsensitive: true},
			{Name: "token", Prompt: "Enter <token>", Sensitive: true},
			{
				Name: "team",
				PromptFunc: func(context.Context, *naistrix.Arguments) (string, error) {
					t.Fatal("documentation must not resolve prompts")
					return "", nil
				},
				ChoicesFunc: func(context.Context, *naistrix.Arguments) ([]string, error) {
					t.Fatal("documentation must not resolve choices")
					return nil, nil
				},
			},
			{Name: "file", AutoCompleteExtensions: extensions, Repeatable: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := app.Documentation()
	if err != nil {
		t.Fatal(err)
	}
	choices[0], extensions[0] = "changed", "changed"
	data, err := json.Marshal(doc.Commands[0].Arguments)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"name": "mode", "description": "Select a `mode`", "prompt": "Choose mode", "choices": []any{"Test", "Live"}, "choicesCaseInsensitive": true},
		{"name": "token", "description": "Enter &lt;token&gt;", "prompt": "Enter <token>", "sensitive": true},
		{"name": "team", "dynamicPrompt": true, "dynamicChoices": true},
		{"name": "file", "autoCompleteExtensions": []any{"yaml", "yml"}, "repeatable": true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s, want %+v", data, want)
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
