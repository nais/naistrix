package naistrix

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nais/naistrix/clidoc"
	"github.com/nais/naistrix/internal/color"
	"github.com/nais/naistrix/internal/docformat"
	"github.com/spf13/pflag"
)

// Documentation returns a snapshot of the CLI suitable for encoding with encoding/json. Call it after registering
// commands and flags, before Run. It validates documented defaults and includes deprecated commands without invoking
// their replacement callbacks. It does not write files, run commands or read user settings.
func (a *Application) Documentation() (*clidoc.Document, error) {
	if err := a.validateDocumentedFlags(); err != nil {
		return nil, err
	}
	commands, err := documentCommands(a.commands)
	if err != nil {
		return nil, err
	}
	keys := make([]clidoc.Key, 0, len(a.defaultDefinitions))
	for _, d := range a.defaultDefinitions {
		keys = append(keys, clidoc.Key{
			Name:        strings.ToLower(d.Key),
			Title:       docformat.Markdown(d.Title),
			Description: docformat.Markdown(d.Description),
		})
	}
	slices.SortFunc(keys, func(a, b clidoc.Key) int { return strings.Compare(a.Name, b.Name) })
	return &clidoc.Document{
		SchemaVersion: clidoc.SchemaVersion,
		Name:          a.name,
		Commands:      commands,
		Configuration: clidoc.Configuration{DefaultsCommand: a.name + " " + a.defaultsCommandName, Keys: keys},
	}, nil
}

func documentCommands(commands []*Command) ([]clidoc.Command, error) {
	result := make([]clidoc.Command, 0, len(commands))
	for _, cmd := range commands {
		path := cmd.cobraCmd.CommandPath()
		if err := safeInitializeFlags(cmd); err != nil {
			return nil, fmt.Errorf("failed to initialize flags for %q: %w", path, err)
		}
		c := clidoc.Command{
			Name:            cmd.Name,
			FullName:        path,
			Title:           docformat.Markdown(cmd.Title),
			Description:     docformat.Markdown(cmd.Description),
			Group:           cmd.Group,
			Aliases:         slices.Clone(cmd.Aliases),
			TopLevelAliases: slices.Clone(cmd.TopLevelAliases),
			Wizard:          docformat.Markdown(cmd.wizardDescription(path)),
			Flags:           documentFlags(cmd.cobraCmd.LocalFlags()),
			InheritedFlags:  documentFlags(cmd.cobraCmd.InheritedFlags()),
		}
		if d := cmd.Deprecated; d != nil {
			c.Deprecation = &clidoc.Deprecation{
				Replacement:        slices.Clone(d.replacement),
				DynamicReplacement: d.replacementFunc != nil,
			}
		}
		slices.Sort(c.Aliases)
		slices.Sort(c.TopLevelAliases)
		for _, arg := range cmd.Args {
			c.Arguments = append(c.Arguments, clidoc.Argument{
				Name:                   arg.Name,
				Description:            docformat.Markdown(arg.description()),
				Repeatable:             arg.Repeatable,
				Sensitive:              arg.Sensitive,
				Prompt:                 arg.Prompt,
				DynamicPrompt:          arg.PromptFunc != nil,
				Choices:                slices.Clone(arg.Choices),
				DynamicChoices:         arg.ChoicesFunc != nil,
				ChoicesCaseInsensitive: arg.ChoicesCaseInsensitive,
				AutoCompleteExtensions: slices.Clone(arg.AutoCompleteExtensions),
			})
		}
		for _, e := range cmd.Examples {
			c.Examples = append(c.Examples, clidoc.Example{
				Description: color.StripTags(e.Description),
				Command:     path + " " + e.Command,
			})
		}
		if len(cmd.SubCommands) == 0 {
			c.Synopsis = cmd.cobraCmd.UseLine()
		} else {
			c.Synopsis = path + " <command>"
			children, err := documentCommands(cmd.SubCommands)
			if err != nil {
				return nil, err
			}
			c.Commands = children
		}
		result = append(result, c)
	}
	slices.SortFunc(result, func(a, b clidoc.Command) int { return strings.Compare(a.Name, b.Name) })
	return result, nil
}

func documentFlags(set *pflag.FlagSet) []clidoc.Flag {
	var flags []clidoc.Flag
	set.VisitAll(func(f *pflag.Flag) {
		flags = append(flags, clidoc.Flag{
			Name:        f.Name,
			Shorthand:   f.Shorthand,
			Type:        f.Value.Type(),
			Description: docformat.Markdown(f.Usage),
		})
	})
	return flags
}

// Cobra merges flags lazily and can panic if flags conflict.
func safeInitializeFlags(cmd *Command) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	_ = cmd.cobraCmd.LocalFlags()
	return nil
}
