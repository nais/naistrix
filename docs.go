package naistrix

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/template"

	"github.com/nais/naistrix/internal/color"
	"github.com/nais/naistrix/internal/docformat"
	"github.com/spf13/pflag"
)

//go:embed templates/command.md.tmpl
var commandTemplate string

//go:embed templates/configuration.md.tmpl
var configurationTemplate string

// generateDocsOptions holds the configuration options for generating documentation.
type generateDocsOptions struct {
	// targetDir is the directory where the generated documentation files will be saved, defaults to $CWD/docs.
	targetDir string

	// strict mode outputs warnings on missing documentation content, e.g. missing descriptions.
	strict bool

	// outputWriter is used to output warnings and other messages to the user during the documentation generation
	// process, defaults to os.StdOut.
	outputWriter io.Writer
}

// GenerateDocsOptionFunc is a function that configures the documentation generation process.
type GenerateDocsOptionFunc func(*generateDocsOptions)

// GenerateDocsWithTargetDir can be used to specify a custom target dir to save the generated docs in.
func GenerateDocsWithTargetDir(targetDir string) GenerateDocsOptionFunc {
	return func(o *generateDocsOptions) {
		o.targetDir = targetDir
	}
}

// GenerateDocsWithStrictMode can be used to enable strict mode.
func GenerateDocsWithStrictMode() GenerateDocsOptionFunc {
	return func(o *generateDocsOptions) {
		o.strict = true
	}
}

// GenerateDocsWithOutputWriter can be used to override the default output writer.
func GenerateDocsWithOutputWriter(ow io.Writer) GenerateDocsOptionFunc {
	return func(o *generateDocsOptions) {
		o.outputWriter = ow
	}
}

// commandTemplateData holds all the data used to render the documentation for a single command.
type commandTemplateData struct {
	// Name is the command name.
	Name string

	// Aliases are local aliases for the command.
	Aliases []string

	// Description is a longer description of the command.
	Description string

	// Wizard describes how to start the interactive wizard, if available.
	Wizard string

	// Synopsis is the commands "useline".
	Synopsis string

	// Parent refers to the Name of the parent command, if any.
	Parent string

	// SubCommands is a list of subcommand names.
	SubCommands []string

	// LocalFlags are flags defined by the command.
	LocalFlags []commandTemplateDataFlag

	// InheritedFlags are flags defined by a parent command.
	InheritedFlags []commandTemplateDataFlag

	// Examples are examples on how to use the command.
	Examples []commandTemplateDataExample

	// TODO: top level aliases, groups, more?
}

// configurationTemplateData holds application-wide configuration documentation, without reading local settings.
type configurationTemplateData struct {
	// ApplicationName is used to describe portable default configuration file paths.
	ApplicationName string

	// DefaultsCommand is the full command path for managing defaults, including the application name.
	DefaultsCommand string

	// DefaultsCommandLink is the filename prefix for defaults command pages, without a file extension.
	DefaultsCommandLink string

	// Keys contains documented configuration keys, normalized to lowercase and sorted by name.
	Keys []DefaultDefinition
}

// commandTemplateDataFlag represents a command flag (option).
type commandTemplateDataFlag struct {
	// Name is the name of the flag, including the leading --.
	Name string

	// Short is the optional short name for the flag, including the leading -.
	Short string

	// Description is the description for the flag.
	Description string
}

// commandTemplateDataExample represents an example usage of a command.
type commandTemplateDataExample struct {
	// Description is the description of the example.
	Description string

	// Command is the example command.
	Command string
}

// GenerateDocs generates Markdown files for each command in the application.
//
// By default, the generated documentation will be placed in a "./docs" directory in the current directory. The target
// directory can be changed using the [GenerateDocsWithTargetDir] option.
// Documented defaults keys must match registered flags, just as when calling [Application.Run].
// A top-level configuration.md page is always generated, including documented defaults keys when registered.
// In descriptions, paired info tags become inline code and paired warn/error tags become bold text. Other tags, including
// placeholders such as <team> and <env>, are escaped outside info spans so they remain visible. Example descriptions inside
// shell code blocks have formatting tags stripped instead. Existing Markdown and paragraph breaks are preserved.
func (a *Application) GenerateDocs(opts ...GenerateDocsOptionFunc) error {
	options := &generateDocsOptions{
		targetDir:    "docs",
		strict:       false,
		outputWriter: os.Stdout,
	}

	for _, o := range opts {
		o(options)
	}
	if err := a.validateDocumentedFlags(); err != nil {
		return err
	}

	if err := os.MkdirAll(options.targetDir, 0o750); err != nil {
		return fmt.Errorf("failed to create target directory %q: %v", options.targetDir, err)
	}

	root, err := os.OpenRoot(options.targetDir)
	if err != nil {
		return fmt.Errorf("failed to open root directory %q: %v", options.targetDir, err)
	}
	defer func() {
		_ = root.Close()
	}()

	w := NewOutputWriter(options.outputWriter, options.outputWriter, new(OutputVerbosityLevelNormal))
	for _, cmd := range a.commands {
		if err := generateDocsForCommand(cmd, root, options.strict, w); err != nil {
			return fmt.Errorf("failed to generate docs for command %q: %v", cmd.Name, err)
		}
	}
	if err := a.generateConfigurationDocs(root); err != nil {
		return fmt.Errorf("failed to generate configuration docs: %w", err)
	}

	return nil
}

func (a *Application) generateConfigurationDocs(root *os.Root) error {
	definitions := slices.Clone(a.defaultDefinitions)
	for i := range definitions {
		definitions[i].Key = strings.ToLower(definitions[i].Key)
	}
	slices.SortFunc(definitions, func(a, b DefaultDefinition) int {
		return strings.Compare(a.Key, b.Key)
	})
	command := a.name + " " + a.defaultsCommandName
	data := configurationTemplateData{
		ApplicationName:     a.name,
		DefaultsCommand:     command,
		DefaultsCommandLink: strings.ReplaceAll(command, " ", "_"),
		Keys:                definitions,
	}
	tmpl, err := template.New("configuration").Funcs(template.FuncMap{
		"markdown": docformat.Markdown,
	}).Parse(configurationTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}
	f, err := root.Create("configuration.md")
	if err != nil {
		return fmt.Errorf("failed to create configuration.md: %w", err)
	}
	defer func() {
		_ = f.Close()
	}()
	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}
	return nil
}

// generateDocsForCommand generates docs for a command in a recursive manner.
func generateDocsForCommand(cmd *Command, root *os.Root, strict bool, ow *OutputWriter) error {
	if cmd.Deprecated != nil {
		ow.Infof("skipping deprecated command %q\n", cmd.cobraCmd.CommandPath())
		return nil
	}

	fn := filename(cmd)
	f, err := root.Create(fn)
	if err != nil {
		return fmt.Errorf("failed to create %q: %v", fn, err)
	}
	defer func() {
		_ = f.Close()
	}()

	var parent string
	if cmd.cobraCmd.HasParent() && cmd.cobraCmd.Parent() != cmd.cobraCmd.Root() {
		parent = cmd.cobraCmd.Parent().CommandPath()
	}

	if err := safeInitializeFlags(cmd); err != nil {
		return fmt.Errorf("failed to initialize flags: %w", err)
	}

	var synopsis string
	if len(cmd.SubCommands) > 0 {
		synopsis = cmd.cobraCmd.CommandPath() + " <command>"
	} else {
		synopsis = cmd.cobraCmd.UseLine()
	}

	commandPath := cmd.cobraCmd.CommandPath()
	data := commandTemplateData{
		Name:           commandPath,
		Aliases:        commandTemplateAliases(cmd),
		Description:    cmd.Description,
		Wizard:         cmd.wizardDescription(commandPath),
		Synopsis:       synopsis,
		Parent:         parent,
		SubCommands:    commandTemplateSubCommands(cmd),
		Examples:       commandTemplateExamples(cmd),
		LocalFlags:     commandTemplateFlags(cmd.cobraCmd.LocalFlags()),
		InheritedFlags: commandTemplateFlags(cmd.cobraCmd.InheritedFlags()),
	}

	if strict {
		strictChecks(data, ow)
	}

	tmpl, err := template.New("command").Funcs(template.FuncMap{
		"markdown": docformat.Markdown,
		"plain":    color.StripTags,
		"linkify": func(s string) string {
			return strings.ReplaceAll(s, " ", "_")
		},
	}).Parse(commandTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %v", err)
	}

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("failed to execute template: %v", err)
	}

	for _, s := range cmd.SubCommands {
		if err := generateDocsForCommand(s, root, strict, ow); err != nil {
			return fmt.Errorf("failed to generate docs for subcommand %q: %v", s.Name, err)
		}
	}

	return nil
}

// strictChecks runs checks on the data passed to the template, and can output messages to the user on missing and/or
// invalid content.
func strictChecks(data commandTemplateData, ow *OutputWriter) {
	if data.Description == "" {
		ow.Warnf("%q is missing a description\n", data.Name)
	}
}

// commandTemplateAliases generates a list of aliases for the given command.
func commandTemplateAliases(cmd *Command) []string {
	ret := make([]string, len(cmd.Aliases))
	for i, s := range cmd.Aliases {
		parts := strings.Split(cmd.cobraCmd.CommandPath(), " ")
		parts[len(parts)-1] = s
		ret[i] = strings.Join(parts, " ")
	}
	slices.Sort(ret)
	return ret
}

// commandTemplateSubCommands generates a list of sub commands for the given command.
func commandTemplateSubCommands(cmd *Command) []string {
	ret := make([]string, 0)
	for _, c := range cmd.SubCommands {
		if c.Deprecated != nil {
			continue
		}
		ret = append(ret, c.cobraCmd.CommandPath())
	}
	slices.Sort(ret)
	return ret
}

// commandTemplateExamples generates a list of commandTemplateDataExample for the given command.
func commandTemplateExamples(cmd *Command) []commandTemplateDataExample {
	ret := make([]commandTemplateDataExample, len(cmd.Examples))
	for i, e := range cmd.Examples {
		ret[i] = commandTemplateDataExample{
			Description: e.Description,
			Command:     cmd.cobraCmd.CommandPath() + " " + e.Command,
		}
	}
	return ret
}

// commandTemplateFlags generates a list of commandTemplateDataFlag for the given flag set.
func commandTemplateFlags(flagSet *pflag.FlagSet) []commandTemplateDataFlag {
	ret := make([]commandTemplateDataFlag, 0)
	flagSet.VisitAll(func(f *pflag.Flag) {
		ret = append(ret, commandTemplateDataFlag{
			Name:        f.Name,
			Short:       f.Shorthand,
			Description: f.Usage,
		})
	})
	return ret
}

// filename generates a filename for the given command.
func filename(cmd *Command) string {
	return strings.ReplaceAll(cmd.cobraCmd.CommandPath(), " ", "_") + ".md"
}

// safeInitializeFlags triggers Cobra's flag merge for the command, which usually occurs runtime in Cobra. This might
// panic, so we recover and return an error instead.
func safeInitializeFlags(cmd *Command) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	_ = cmd.cobraCmd.LocalFlags()
	return nil
}
