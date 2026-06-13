package compilerexplorer

import "strings"

// Language is the record emitted by the languages command.
type Language struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Extensions      string `json:"extensions"`
	Monaco          string `json:"monaco"`
	DefaultCompiler string `json:"default_compiler"`
}

// Compiler is the record emitted by the compilers and compiler commands.
type Compiler struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Lang           string `json:"lang"`
	Version        string `json:"version"`
	InstructionSet string `json:"instruction_set"`
	CompilerType   string `json:"compiler_type"`
	Semver         string `json:"semver"`
	IsNightly      bool   `json:"is_nightly"`
}

// Library is the record emitted by the libraries command.
type Library struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	Description  string `json:"description"`
	VersionCount int    `json:"version_count"`
}

// ─── wire types from Godbolt API ─────────────────────────────────────────────

type wireLang struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Extensions      []string `json:"extensions"`
	Monaco          string   `json:"monaco"`
	DefaultCompiler string   `json:"defaultCompiler"`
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

func wireLangToLanguage(w wireLang) Language {
	return Language{
		ID:              w.ID,
		Name:            w.Name,
		Extensions:      strings.Join(w.Extensions, ";"),
		Monaco:          w.Monaco,
		DefaultCompiler: w.DefaultCompiler,
	}
}

func wireCompilerToCompiler(w wireCompiler) Compiler {
	return Compiler(w)
}

func wireLibraryToLibrary(w wireLibrary) Library {
	return Library{
		ID:           w.ID,
		Name:         w.Name,
		URL:          w.URL,
		Description:  w.Description,
		VersionCount: len(w.Versions),
	}
}
