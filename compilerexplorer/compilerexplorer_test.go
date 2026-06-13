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

func TestLanguages(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/languages" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("missing Accept: application/json header, got %q", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"c++","name":"C++","extensions":[".cpp",".cc"],"monaco":"cpp","defaultCompiler":"g141"},
			{"id":"rust","name":"Rust","extensions":[".rs"],"monaco":"rust","defaultCompiler":"r1850"}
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
	if l.ID != "c++" {
		t.Errorf("want id=c++, got %q", l.ID)
	}
	if l.Name != "C++" {
		t.Errorf("want name=C++, got %q", l.Name)
	}
	if l.Extensions != ".cpp;.cc" {
		t.Errorf("want extensions .cpp;.cc, got %q", l.Extensions)
	}
	if l.DefaultCompiler != "g141" {
		t.Errorf("want default_compiler=g141, got %q", l.DefaultCompiler)
	}

	if langs[1].ID != "rust" {
		t.Errorf("want id=rust, got %q", langs[1].ID)
	}
}

func TestCompilers_All(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/compilers" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"g141","name":"x86-64 gcc 14.1","lang":"c++","version":"14.1.0","instructionSet":"amd64","compilerType":"gcc","semver":"14.1.0","isNightly":false},
			{"id":"r1850","name":"rustc 1.85.0","lang":"rust","version":"1.85.0","instructionSet":"amd64","compilerType":"rust","semver":"1.85.0","isNightly":false},
			{"id":"clang1900","name":"x86-64 clang 19.0","lang":"c++","version":"19.0.0","instructionSet":"amd64","compilerType":"clang","semver":"19.0.0","isNightly":true}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	compilers, err := c.Compilers(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(compilers) != 3 {
		t.Fatalf("want 3 compilers, got %d", len(compilers))
	}

	comp := compilers[0]
	if comp.ID != "g141" {
		t.Errorf("want id=g141, got %q", comp.ID)
	}
	if comp.Lang != "c++" {
		t.Errorf("want lang=c++, got %q", comp.Lang)
	}
	if comp.InstructionSet != "amd64" {
		t.Errorf("want instruction_set=amd64, got %q", comp.InstructionSet)
	}
	if comp.CompilerType != "gcc" {
		t.Errorf("want compiler_type=gcc, got %q", comp.CompilerType)
	}
	if comp.IsNightly {
		t.Error("want is_nightly=false")
	}
	if !compilers[2].IsNightly {
		t.Error("want clang compiler is_nightly=true")
	}
}

func TestCompilers_Lang(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/compilers/c++" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{"id":"g141","name":"x86-64 gcc 14.1","lang":"c++","version":"14.1.0","instructionSet":"amd64","compilerType":"gcc","semver":"14.1.0","isNightly":false},
			{"id":"clang1900","name":"x86-64 clang 19.0","lang":"c++","version":"19.0.0","instructionSet":"amd64","compilerType":"clang","semver":"19.0.0","isNightly":false}
		]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	compilers, err := c.Compilers(context.Background(), "c++")
	if err != nil {
		t.Fatal(err)
	}
	if len(compilers) != 2 {
		t.Fatalf("want 2 compilers for c++, got %d", len(compilers))
	}
	for _, comp := range compilers {
		if comp.Lang != "c++" {
			t.Errorf("expected lang=c++, got %q", comp.Lang)
		}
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

	// known id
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

	// unknown id returns ErrNotFound
	_, err = c.GetCompiler(context.Background(), "nonexistent")
	if !errors.Is(err, compilerexplorer.ErrNotFound) {
		t.Errorf("want ErrNotFound for unknown compiler, got %v", err)
	}
}

func TestLibraries(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/libraries/c++" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `[
			{
				"id":"boost","name":"Boost","url":"https://www.boost.org/","description":"Boost libraries",
				"versions":[
					{"id":"181","version":"1.81.0"},
					{"id":"182","version":"1.82.0"},
					{"id":"183","version":"1.83.0"}
				]
			},
			{
				"id":"eigen","name":"Eigen","url":"https://eigen.tuxfamily.org/","description":"Linear algebra library",
				"versions":[
					{"id":"340","version":"3.4.0"}
				]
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
	if boost.ID != "boost" {
		t.Errorf("want id=boost, got %q", boost.ID)
	}
	if boost.VersionCount != 3 {
		t.Errorf("want version_count=3, got %d", boost.VersionCount)
	}
	if boost.URL != "https://www.boost.org/" {
		t.Errorf("want url=https://www.boost.org/, got %q", boost.URL)
	}
	if boost.Description != "Boost libraries" {
		t.Errorf("want description=Boost libraries, got %q", boost.Description)
	}

	eigen := libs[1]
	if eigen.VersionCount != 1 {
		t.Errorf("want version_count=1, got %d", eigen.VersionCount)
	}
}

func TestGetRetriesOn503(t *testing.T) {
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
