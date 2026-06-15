package compilerexplorer

import "strings"

// Language is the record emitted by the languages command.
type Language struct {
	Rank            int    `json:"rank"             table:"RANK"`
	ID              string `json:"id"               table:"ID"`
	Name            string `json:"name"             table:"NAME"`
	Extensions      string `json:"extensions"       table:"EXTENSIONS"`
	DefaultCompiler string `json:"default_compiler" table:"DEFAULT_COMPILER"`
	SupportsExecute bool   `json:"supports_execute" table:"EXECUTE"`
}

// Compiler is the record emitted by the compilers and compiler commands.
type Compiler struct {
	Rank           int    `json:"rank"            table:"RANK"`
	ID             string `json:"id"              table:"ID"`
	Name           string `json:"name"            table:"NAME"`
	Language       string `json:"language"        table:"LANG"`
	Version        string `json:"version"         table:"VERSION"`
	CompilerType   string `json:"compiler_type"   table:"TYPE"`
	InstructionSet string `json:"instruction_set" table:"ISA"`
	IsNightly      bool   `json:"is_nightly"      table:"NIGHTLY"`
}

// Library is the record emitted by the libraries command.
type Library struct {
	Rank          int    `json:"rank"           table:"RANK"`
	ID            string `json:"id"             table:"ID"`
	Name          string `json:"name"           table:"NAME"`
	LatestVersion string `json:"latest_version" table:"LATEST"`
	VersionCount  int    `json:"version_count"  table:"VERSIONS"`
	URL           string `json:"url"            table:"URL"`
	Description   string `json:"description"    table:"-"`
}

// ─── wire types from Godbolt API ─────────────────────────────────────────────

type wireLang struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Extensions      []string `json:"extensions"`
	Monaco          string   `json:"monaco"`
	DefaultCompiler string   `json:"defaultCompiler"`
	SupportsExecute bool     `json:"supportsExecute"`
}

type wireCompiler struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Lang           string `json:"lang"`
	Version        string `json:"version"`
	InstructionSet string `json:"instructionSet"`
	CompilerType   string `json:"compilerType"`
	Semver         string `json:"semver"`
	IsNightly      bool   `json:"isNightly"`
}

type wireLibrary struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	URL         string           `json:"url"`
	Description string           `json:"description"`
	Versions    []wireLibVersion `json:"versions"`
}

type wireLibVersion struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

// ─── conversion helpers ───────────────────────────────────────────────────────

func wireLangToLanguage(w wireLang, rank int) Language {
	return Language{
		Rank:            rank,
		ID:              w.ID,
		Name:            w.Name,
		Extensions:      strings.Join(w.Extensions, ", "),
		DefaultCompiler: w.DefaultCompiler,
		SupportsExecute: w.SupportsExecute,
	}
}

func wireCompilerToCompiler(w wireCompiler, rank int) Compiler {
	v := w.Semver
	if v == "" {
		v = w.Version
	}
	return Compiler{
		Rank:           rank,
		ID:             w.ID,
		Name:           w.Name,
		Language:       w.Lang,
		Version:        v,
		CompilerType:   w.CompilerType,
		InstructionSet: w.InstructionSet,
		IsNightly:      w.IsNightly,
	}
}

func wireLibraryToLibrary(w wireLibrary, rank int) Library {
	latest := ""
	if len(w.Versions) > 0 {
		latest = w.Versions[len(w.Versions)-1].Version
	}
	return Library{
		Rank:          rank,
		ID:            w.ID,
		Name:          w.Name,
		LatestVersion: latest,
		VersionCount:  len(w.Versions),
		URL:           w.URL,
		Description:   w.Description,
	}
}
