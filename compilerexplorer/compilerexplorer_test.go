package compilerexplorer_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/compilerexplorer-cli/compilerexplorer"
)

func newTestClient(ts *httptest.Server) *compilerexplorer.Client {
	cfg := compilerexplorer.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return compilerexplorer.NewClient(cfg)
}

// ─── Language tests ───────────────────────────────────────────────────────────

func TestLanguagesParses(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/languages" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"c++","name":"C++","extensions":[".cpp",".cc"],"monaco":"cpp","defaultCompiler":"g141","supportsExecute":true},
			{"id":"rust","name":"Rust","extensions":[".rs"],"monaco":"rust","defaultCompiler":"r1850","supportsExecute":true}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	langs, err := c.Languages(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(langs) != 2 {
		t.Fatalf("want 2 languages, got %d", len(langs))
	}

	l := langs[0]
	if l.Rank != 1 {
		t.Errorf("want rank=1, got %d", l.Rank)
	}
	if l.ID != "c++" {
		t.Errorf("want id=c++, got %q", l.ID)
	}
	if l.Name != "C++" {
		t.Errorf("want name=C++, got %q", l.Name)
	}
	if l.DefaultCompiler != "g141" {
		t.Errorf("want default_compiler=g141, got %q", l.DefaultCompiler)
	}

	if langs[1].Rank != 2 {
		t.Errorf("want rank=2 for rust, got %d", langs[1].Rank)
	}
	if langs[1].ID != "rust" {
		t.Errorf("want id=rust, got %q", langs[1].ID)
	}
}

func TestLanguagesAcceptHeader(t *testing.T) {
	var gotAccept string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAccept = r.Header.Get("Accept")
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Languages(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gotAccept != "application/json" {
		t.Errorf("want Accept: application/json, got %q", gotAccept)
	}
}

func TestLangExtensionsJoined(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[{"id":"c++","name":"C++","extensions":[".cpp",".cxx"],"defaultCompiler":"g141"}]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	langs, err := c.Languages(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(langs) != 1 {
		t.Fatalf("want 1 language, got %d", len(langs))
	}
	if langs[0].Extensions != ".cpp, .cxx" {
		t.Errorf("want extensions '.cpp, .cxx', got %q", langs[0].Extensions)
	}
}

func TestLangSupportsExecute(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"c++","name":"C++","extensions":[".cpp"],"defaultCompiler":"g141","supportsExecute":true},
			{"id":"python","name":"Python","extensions":[".py"],"defaultCompiler":"python311","supportsExecute":false}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	langs, err := c.Languages(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !langs[0].SupportsExecute {
		t.Error("want c++ SupportsExecute=true")
	}
	if langs[1].SupportsExecute {
		t.Error("want python SupportsExecute=false")
	}
}

// ─── Compiler tests ───────────────────────────────────────────────────────────

func TestCompilersAll(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/compilers" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"g141","name":"x86-64 gcc 14.1","lang":"c++","version":"14.1.0","instructionSet":"amd64","compilerType":"gcc","semver":"14.1.0","isNightly":false},
			{"id":"clang1800","name":"x86-64 clang 18.0.0","lang":"c++","version":"18.0.0","instructionSet":"amd64","compilerType":"clang","semver":"18.0.0","isNightly":false}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	compilers, err := c.Compilers(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(compilers) != 2 {
		t.Fatalf("want 2 compilers, got %d", len(compilers))
	}
	if compilers[0].Rank != 1 {
		t.Errorf("want rank=1, got %d", compilers[0].Rank)
	}
	if compilers[1].Rank != 2 {
		t.Errorf("want rank=2, got %d", compilers[1].Rank)
	}
}

func TestCompilersFiltered(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// httptest decodes the path, so c%2B%2B becomes c++
		if r.URL.Path != "/api/compilers/c++" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"g141","name":"x86-64 gcc 14.1","lang":"c++","version":"14.1.0","instructionSet":"amd64","compilerType":"gcc","semver":"14.1.0","isNightly":false}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	compilers, err := c.Compilers(context.Background(), "c++")
	if err != nil {
		t.Fatal(err)
	}
	if len(compilers) != 1 {
		t.Fatalf("want 1 compiler for c++, got %d", len(compilers))
	}
	if compilers[0].Language != "c++" {
		t.Errorf("want language=c++, got %q", compilers[0].Language)
	}
}

func TestCompilerFields(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"g141","name":"x86-64 gcc 14.1","lang":"c++","version":"14.1.0","instructionSet":"amd64","compilerType":"gcc","semver":"14.1.0","isNightly":false}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	compilers, err := c.Compilers(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(compilers) != 1 {
		t.Fatalf("want 1 compiler, got %d", len(compilers))
	}
	comp := compilers[0]
	if comp.ID != "g141" {
		t.Errorf("want id=g141, got %q", comp.ID)
	}
	if comp.Name != "x86-64 gcc 14.1" {
		t.Errorf("want name=x86-64 gcc 14.1, got %q", comp.Name)
	}
	if comp.Language != "c++" {
		t.Errorf("want language=c++, got %q", comp.Language)
	}
	if comp.Version != "14.1.0" {
		t.Errorf("want version=14.1.0, got %q", comp.Version)
	}
	if comp.CompilerType != "gcc" {
		t.Errorf("want compiler_type=gcc, got %q", comp.CompilerType)
	}
	if comp.InstructionSet != "amd64" {
		t.Errorf("want instruction_set=amd64, got %q", comp.InstructionSet)
	}
	if comp.IsNightly {
		t.Error("want is_nightly=false")
	}
}

func TestCompilerVersionFallback(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"custom","name":"custom build","lang":"c++","version":"custom-build","instructionSet":"amd64","compilerType":"gcc","semver":"","isNightly":false}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	compilers, err := c.Compilers(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(compilers) != 1 {
		t.Fatalf("want 1 compiler, got %d", len(compilers))
	}
	if compilers[0].Version != "custom-build" {
		t.Errorf("want version=custom-build (fallback), got %q", compilers[0].Version)
	}
}

func TestCompilerNightly(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"gsnapshot","name":"x86-64 gcc (trunk)","lang":"c++","version":"15.0.0","instructionSet":"amd64","compilerType":"gcc","semver":"15.0.0","isNightly":true}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	compilers, err := c.Compilers(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(compilers) != 1 {
		t.Fatalf("want 1 compiler, got %d", len(compilers))
	}
	if !compilers[0].IsNightly {
		t.Error("want is_nightly=true")
	}
}

func TestGetCompiler(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/compilers" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"g141","name":"x86-64 gcc 14.1","lang":"c++","version":"14.1.0","instructionSet":"amd64","compilerType":"gcc","semver":"14.1.0","isNightly":false},
			{"id":"r1850","name":"rustc 1.85.0","lang":"rust","version":"1.85.0","instructionSet":"amd64","compilerType":"rust","semver":"1.85.0","isNightly":false}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)

	comp, err := c.GetCompiler(context.Background(), "g141")
	if err != nil {
		t.Fatal(err)
	}
	if comp.ID != "g141" {
		t.Errorf("want id=g141, got %q", comp.ID)
	}
	if comp.Name != "x86-64 gcc 14.1" {
		t.Errorf("want name=x86-64 gcc 14.1, got %q", comp.Name)
	}

	_, err = c.GetCompiler(context.Background(), "nonexistent")
	if !errors.Is(err, compilerexplorer.ErrNotFound) {
		t.Errorf("want ErrNotFound for unknown compiler, got %v", err)
	}
}

// ─── Library tests ────────────────────────────────────────────────────────────

func TestLibraries(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/libraries/c++" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{
				"id":"boost","name":"Boost","url":"https://www.boost.org","description":"C++ libraries",
				"versions":[{"id":"180","version":"1.80.0"},{"id":"181","version":"1.81.0"}]
			},
			{
				"id":"fmt","name":"fmt","url":"https://github.com/fmtlib/fmt","description":"Formatting library",
				"versions":[{"id":"100","version":"10.0.0"}]
			}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	libs, err := c.Libraries(context.Background(), "c++")
	if err != nil {
		t.Fatal(err)
	}
	if len(libs) != 2 {
		t.Fatalf("want 2 libraries, got %d", len(libs))
	}

	boost := libs[0]
	if boost.Rank != 1 {
		t.Errorf("want rank=1, got %d", boost.Rank)
	}
	if boost.ID != "boost" {
		t.Errorf("want id=boost, got %q", boost.ID)
	}
	if boost.VersionCount != 2 {
		t.Errorf("want version_count=2, got %d", boost.VersionCount)
	}
	if boost.URL != "https://www.boost.org" {
		t.Errorf("want url=https://www.boost.org, got %q", boost.URL)
	}
}

func TestLibrariesLatestVersion(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{
				"id":"boost","name":"Boost","url":"https://www.boost.org","description":"C++ libraries",
				"versions":[{"id":"180","version":"1.80.0"},{"id":"181","version":"1.81.0"}]
			}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	libs, err := c.Libraries(context.Background(), "c++")
	if err != nil {
		t.Fatal(err)
	}
	if libs[0].LatestVersion != "1.81.0" {
		t.Errorf("want latest_version=1.81.0, got %q", libs[0].LatestVersion)
	}
}

func TestLibEmptyVersions(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"stub","name":"Stub","url":"https://example.com","description":"","versions":[]}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	libs, err := c.Libraries(context.Background(), "c++")
	if err != nil {
		t.Fatal(err)
	}
	if libs[0].LatestVersion != "" {
		t.Errorf("want empty latest_version, got %q", libs[0].LatestVersion)
	}
	if libs[0].VersionCount != 0 {
		t.Errorf("want version_count=0, got %d", libs[0].VersionCount)
	}
}

// ─── Retry tests ──────────────────────────────────────────────────────────────

func TestRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[]`)
	}))
	defer ts.Close()

	cfg := compilerexplorer.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := compilerexplorer.NewClient(cfg)

	langs, err := c.Languages(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(langs) != 0 {
		t.Errorf("want 0 languages, got %d", len(langs))
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}
