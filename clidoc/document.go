// Package clidoc defines the JSON-serializable CLI reference returned by naistrix.Application.Documentation. Titles,
// descriptions and wizard text use Markdown, except for example descriptions, which are plain text.
package clidoc

// SchemaVersion identifies the JSON format. Consumers should ignore unknown fields within a version. Incompatible
// changes require a new version.
const SchemaVersion = 1

// Document describes the registered CLI without any local configuration values.
type Document struct {
	SchemaVersion int           `json:"schemaVersion"`
	Name          string        `json:"name"`
	Commands      []Command     `json:"commands"`
	Configuration Configuration `json:"configuration"`
}

// Command describes a command and its children. Name and Aliases are local to the parent. FullName includes the
// application and all ancestor names.
type Command struct {
	Name            string       `json:"name"`
	FullName        string       `json:"fullName"`
	Title           string       `json:"title"`
	Description     string       `json:"description,omitempty"`
	Deprecation     *Deprecation `json:"deprecation,omitempty"`
	Group           string       `json:"group,omitempty"`
	Aliases         []string     `json:"aliases,omitempty"`
	TopLevelAliases []string     `json:"topLevelAliases,omitempty"`
	Synopsis        string       `json:"synopsis"`
	Wizard          string       `json:"wizard,omitempty"`
	Arguments       []Argument   `json:"arguments,omitempty"`
	Flags           []Flag       `json:"flags,omitempty"`
	InheritedFlags  []Flag       `json:"inheritedFlags,omitempty"`
	Examples        []Example    `json:"examples,omitempty"`
	Commands        []Command    `json:"commands,omitempty"`
}

// Deprecation is present only for deprecated commands. An empty object indicates that the command has no replacement.
type Deprecation struct {
	// Replacement contains the command and arguments without the application name.
	Replacement []string `json:"replacement,omitempty"`
	// DynamicReplacement indicates that the CLI determines the replacement at runtime.
	DynamicReplacement bool `json:"dynamicReplacement,omitempty"`
}

// Argument describes a positional argument in declaration order.
type Argument struct {
	Name string `json:"name"`
	// Description is Markdown, falling back to the static prompt when no description was supplied.
	Description string `json:"description,omitempty"`
	Repeatable  bool   `json:"repeatable,omitempty"`
	// Sensitive indicates masked free-form input and redacted values in wizard previews.
	// Static prompts and choices are public documentation even for sensitive arguments.
	Sensitive bool `json:"sensitive,omitempty"`
	// Prompt is the original static prompt, without the argument position or name prefix.
	Prompt string `json:"prompt,omitempty"`
	// DynamicPrompt indicates that the CLI computes the prompt at runtime.
	DynamicPrompt bool `json:"dynamicPrompt,omitempty"`
	// Choices lists static values in declaration order, preserving their spelling.
	Choices []string `json:"choices,omitempty"`
	// DynamicChoices indicates that the CLI computes the allowed values at runtime.
	DynamicChoices bool `json:"dynamicChoices,omitempty"`
	// ChoicesCaseInsensitive applies to both static and dynamic choices.
	ChoicesCaseInsensitive bool `json:"choicesCaseInsensitive,omitempty"`
	// AutoCompleteExtensions lists file extensions suggested by automatic completion, without leading dots.
	// These are completion hints, not validation rules.
	AutoCompleteExtensions []string `json:"autoCompleteExtensions,omitempty"`
}

// Flag names and shorthands omit leading dashes. Type is the pflag value type.
type Flag struct {
	Name        string `json:"name"`
	Shorthand   string `json:"shorthand,omitempty"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// Example contains a complete invocation, including the command path.
type Example struct {
	Description string `json:"description,omitempty"`
	Command     string `json:"command"`
}

// Configuration describes the defaults command and its documented keys.
type Configuration struct {
	DefaultsCommand string `json:"defaultsCommand"`
	Keys            []Key  `json:"keys"`
}

// Key describes a configuration key with its normalized lowercase name.
type Key struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}
