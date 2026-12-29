package integration

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cacack/gedcom-go/v3/charset"
	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/gedzip"
	"github.com/cacack/gedcom-go/v3/internal/testcorpus"
	"github.com/cacack/gedcom-go/v3/merge"
	gparser "github.com/cacack/gedcom-go/v3/parser"
	"github.com/cacack/gedcom-go/v3/validator"
)

// Zero-value sweep (#1082): ADR 0007 says never panic, and a caller can always
// write `var x T` instead of calling T's constructor. Every exported method on
// the zero value of every exported struct type in the library packages must
// return -- an error, an empty result -- rather than panic. #1047 and #1082
// were found one type at a time; this finds the next one.

// zeroValuePackages are the library packages whose exported struct types the
// sweep covers. The root package only aliases their types.
// TestZeroValue_PackageListComplete keeps it in step with the top-level
// directories. Generic structs, type aliases and non-struct named types are
// outside the sweep: a zero value of them needs a type argument or has no
// struct fields to leave unset.
var zeroValuePackages = []string{
	"charset", "converter", "decoder", "encoder", "gedcom", "gedzip",
	"merge", "parser", "validator", "version",
}

// zeroValueTypes is every exported struct type in zeroValuePackages.
// TestZeroValue_TypeListComplete keeps it in step with the source.
var zeroValueTypes = []reflect.Type{
	reflect.TypeFor[charset.AmbiguousANSI](),
	reflect.TypeFor[charset.Detection](),
	reflect.TypeFor[charset.InvalidANSELError](),
	reflect.TypeFor[charset.InvalidUTF8Error](),
	reflect.TypeFor[charset.ReaderOptions](),
	reflect.TypeFor[converter.ConvertOptions](),
	reflect.TypeFor[decoder.DecodeOptions](),
	reflect.TypeFor[decoder.DecodeResult](),
	reflect.TypeFor[decoder.StreamItem](),
	reflect.TypeFor[decoder.Diagnostic](),
	reflect.TypeFor[encoder.EncodeOptions](),
	reflect.TypeFor[encoder.StreamEncoder](),
	reflect.TypeFor[encoder.SyncReorderError](),
	reflect.TypeFor[gedcom.Address](),
	reflect.TypeFor[gedcom.Alias](),
	reflect.TypeFor[gedcom.AncestryAPID](),
	reflect.TypeFor[gedcom.Association](),
	reflect.TypeFor[gedcom.AttachMediaResult](),
	reflect.TypeFor[gedcom.Attribute](),
	reflect.TypeFor[gedcom.CallNumber](),
	reflect.TypeFor[gedcom.ChangeDate](),
	reflect.TypeFor[gedcom.ChildExtension](),
	reflect.TypeFor[gedcom.ChildLink](),
	reflect.TypeFor[gedcom.CitationRef](),
	reflect.TypeFor[gedcom.ConversionNote](),
	reflect.TypeFor[gedcom.ConversionReport](),
	reflect.TypeFor[gedcom.Coordinates](),
	reflect.TypeFor[gedcom.Corporation](),
	reflect.TypeFor[gedcom.CropRegion](),
	reflect.TypeFor[gedcom.DataLossItem](),
	reflect.TypeFor[gedcom.Date](),
	reflect.TypeFor[gedcom.DiffOptions](),
	reflect.TypeFor[gedcom.Document](),
	reflect.TypeFor[gedcom.DocumentDiff](),
	reflect.TypeFor[gedcom.DroppedPointer](),
	reflect.TypeFor[gedcom.Event](),
	reflect.TypeFor[gedcom.ExternalID](),
	reflect.TypeFor[gedcom.Family](),
	reflect.TypeFor[gedcom.FamilyLink](),
	reflect.TypeFor[gedcom.Header](),
	reflect.TypeFor[gedcom.HeaderSourceData](),
	reflect.TypeFor[gedcom.Individual](),
	reflect.TypeFor[gedcom.InlineNoteDetail](),
	reflect.TypeFor[gedcom.InlineRepository](),
	reflect.TypeFor[gedcom.LDSOrdinance](),
	reflect.TypeFor[gedcom.Layout](),
	reflect.TypeFor[gedcom.LayoutLine](),
	reflect.TypeFor[gedcom.LineChange](),
	reflect.TypeFor[gedcom.LivingConfig](),
	reflect.TypeFor[gedcom.LivingDecision](),
	reflect.TypeFor[gedcom.MediaFile](),
	reflect.TypeFor[gedcom.MediaLink](),
	reflect.TypeFor[gedcom.MediaObject](),
	reflect.TypeFor[gedcom.MediaTranslation](),
	reflect.TypeFor[gedcom.NameVariation](),
	reflect.TypeFor[gedcom.Note](),
	reflect.TypeFor[gedcom.ParentLink](),
	reflect.TypeFor[gedcom.PersonalName](),
	reflect.TypeFor[gedcom.PlaceDetail](),
	reflect.TypeFor[gedcom.PlacePart](),
	reflect.TypeFor[gedcom.PlaceParts](),
	reflect.TypeFor[gedcom.PlaceTranslation](),
	reflect.TypeFor[gedcom.PlaceVariation](),
	reflect.TypeFor[gedcom.Record](),
	reflect.TypeFor[gedcom.RecordDiff](),
	reflect.TypeFor[gedcom.RefNumber](),
	reflect.TypeFor[gedcom.Reference](),
	reflect.TypeFor[gedcom.Relative](),
	reflect.TypeFor[gedcom.RemovedStructure](),
	reflect.TypeFor[gedcom.Repository](),
	reflect.TypeFor[gedcom.SchemaDefinition](),
	reflect.TypeFor[gedcom.SexDetail](),
	reflect.TypeFor[gedcom.SharedNote](),
	reflect.TypeFor[gedcom.SharedNoteTranslation](),
	reflect.TypeFor[gedcom.Sibling](),
	reflect.TypeFor[gedcom.Source](),
	reflect.TypeFor[gedcom.SourceCitation](),
	reflect.TypeFor[gedcom.SourceCitationData](),
	reflect.TypeFor[gedcom.SourceCitationEvent](),
	reflect.TypeFor[gedcom.SourceData](),
	reflect.TypeFor[gedcom.SourceDataEvent](),
	reflect.TypeFor[gedcom.SourceRepositoryLink](),
	reflect.TypeFor[gedcom.SourceText](),
	reflect.TypeFor[gedcom.Submission](),
	reflect.TypeFor[gedcom.Submitter](),
	reflect.TypeFor[gedcom.Tag](),
	reflect.TypeFor[gedcom.Trailer](),
	reflect.TypeFor[gedcom.Transformation](),
	reflect.TypeFor[gedcom.Transliteration](),
	reflect.TypeFor[gedcom.UnknownXRefError](),
	reflect.TypeFor[gedcom.XRefAllocator](),
	reflect.TypeFor[gedzip.Entry](),
	reflect.TypeFor[gedzip.ReadCloser](),
	reflect.TypeFor[gedzip.ReadOptions](),
	reflect.TypeFor[gedzip.Reader](),
	reflect.TypeFor[gedzip.RefProblem](),
	reflect.TypeFor[gedzip.WriteOptions](),
	reflect.TypeFor[merge.CombineError](),
	reflect.TypeFor[merge.CombineOptions](),
	reflect.TypeFor[merge.CombineReport](),
	reflect.TypeFor[merge.Conflict](),
	reflect.TypeFor[merge.EventGroup](),
	reflect.TypeFor[merge.Fold](),
	reflect.TypeFor[merge.FoldEventOptions](),
	reflect.TypeFor[merge.FoldReport](),
	reflect.TypeFor[merge.HeaderConflict](),
	reflect.TypeFor[merge.NameGroup](),
	reflect.TypeFor[merge.RecordConflict](),
	reflect.TypeFor[merge.RecordFold](),
	reflect.TypeFor[merge.RecordMergeOptions](),
	reflect.TypeFor[merge.RecordMergeReport](),
	reflect.TypeFor[merge.RemapError](),
	reflect.TypeFor[merge.Substructure](),
	reflect.TypeFor[merge.ZipOptions](),
	reflect.TypeFor[gparser.IndexEntry](),
	reflect.TypeFor[gparser.LazyParser](),
	reflect.TypeFor[gparser.Line](),
	reflect.TypeFor[gparser.ParseError](),
	reflect.TypeFor[gparser.ParseOptions](),
	reflect.TypeFor[gparser.Parser](),
	reflect.TypeFor[gparser.RawRecord](),
	reflect.TypeFor[gparser.RecordIndex](),
	reflect.TypeFor[gparser.LineReader](),
	reflect.TypeFor[gparser.RecordIterator](),
	reflect.TypeFor[gparser.RecordIteratorWithOffset](), //nolint:staticcheck // deprecated types are swept too
	reflect.TypeFor[validator.DateLogicConfig](),
	reflect.TypeFor[validator.DateLogicValidator](),
	reflect.TypeFor[validator.DuplicateConfig](),
	reflect.TypeFor[validator.DuplicateDetector](),
	reflect.TypeFor[validator.DuplicatePair](),
	reflect.TypeFor[validator.DuplicateReport](),
	reflect.TypeFor[validator.EncodingValidator](),
	reflect.TypeFor[validator.HeaderValidator](),
	reflect.TypeFor[validator.Issue](),
	reflect.TypeFor[validator.NoteValidator](),
	reflect.TypeFor[validator.QualityAnalyzer](),
	reflect.TypeFor[validator.QualityReport](),
	reflect.TypeFor[validator.ReferenceReport](),
	reflect.TypeFor[validator.ReferenceValidator](),
	reflect.TypeFor[validator.StreamingOptions](),
	reflect.TypeFor[validator.StreamingValidator](),
	reflect.TypeFor[validator.StyleCheck](),
	reflect.TypeFor[validator.TagDefinition](),
	reflect.TypeFor[validator.TagRegistry](),
	reflect.TypeFor[validator.TagValidator](),
	reflect.TypeFor[validator.Validator](),
	reflect.TypeFor[validator.ValidatorConfig](), //nolint:staticcheck // deprecated types are swept too
	reflect.TypeFor[validator.XRefValidator](),
}

// zeroCall names one method called on one type's zero value.
type zeroCall struct{ typ, method string }

// zeroValuePanics are the calls allowed to panic, each with its reason. The
// list is self-cleaning (see testcorpus.Allowlist): an entry no call needs fails the test.
var zeroValuePanics = testcorpus.NewAllowlist[zeroCall]()

// typeKey is "pkg.Name" for t.
func typeKey(t reflect.Type) string {
	return path.Base(t.PkgPath()) + "." + t.Name()
}

// exportedStructTypes reads the non-test source of pkgs and returns
// "pkg.Name" for each exported, non-generic struct type declared there.
func exportedStructTypes(t *testing.T, pkgs []string) []string {
	t.Helper()
	var names []string
	fset := token.NewFileSet()
	for _, pkg := range pkgs {
		files, err := filepath.Glob(filepath.Join(pkg, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts := spec.(*ast.TypeSpec)
					if _, isStruct := ts.Type.(*ast.StructType); isStruct && ts.Name.IsExported() &&
						!ts.Assign.IsValid() && ts.TypeParams == nil {
						names = append(names, pkg+"."+ts.Name.Name)
					}
				}
			}
		}
	}
	slices.Sort(names)
	return names
}

// A new top-level library package must join the sweep; a removed one must leave
// it. Nested packages (examples, internal, gedcom/testing) are not library API.
func TestZeroValue_PackageListComplete(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("*", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, file := range files {
		if dir := filepath.Dir(file); !strings.HasSuffix(file, "_test.go") && !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	slices.Sort(dirs)
	if !slices.Equal(dirs, zeroValuePackages) {
		t.Errorf("zeroValuePackages = %v, but the top-level packages are %v", zeroValuePackages, dirs)
	}
}

// A new exported struct type must join the sweep; a removed one must leave it.
func TestZeroValue_TypeListComplete(t *testing.T) {
	want := exportedStructTypes(t, zeroValuePackages)
	listed := make(map[string]bool, len(zeroValueTypes))
	for _, typ := range zeroValueTypes {
		listed[typeKey(typ)] = true
	}
	for _, name := range want {
		if !listed[name] {
			t.Errorf("%s is not in zeroValueTypes; add it", name)
		}
		delete(listed, name)
	}
	for name := range listed {
		t.Errorf("zeroValueTypes lists %s, which is not an exported struct type of a library package", name)
	}
}

// Every exported method, called with zero arguments on a fresh zero value,
// returns without panicking. A returned iterator is drained too, since a
// method that hands back an iter.Seq does its work when it is ranged over.
func TestZeroValue_MethodsDoNotPanic(t *testing.T) {
	for _, typ := range zeroValueTypes {
		ptr := reflect.PointerTo(typ)
		for i := range ptr.NumMethod() {
			method := ptr.Method(i)
			call := zeroCall{typ: typeKey(typ), method: method.Name}
			t.Run(call.typ+"."+call.method, func(t *testing.T) {
				recv := reflect.New(typ)
				if p := callRecovering(func() { drainIterators(callZero(recv.Method(i))) }); p != nil {
					if !zeroValuePanics.Excused(call) {
						t.Errorf("zero %s.%s panicked: %v", call.typ, call.method, p)
					}
				}
			})
		}
	}
	if !t.Failed() {
		zeroValuePanics.CheckStale(t)
	}
}

// interfaceArgs stand in for an interface parameter, so a panic comes from
// the zero receiver rather than from reading a nil io.Reader -- a nil reader,
// writer or context argument is the caller's bug, not this sweep's subject.
var interfaceArgs = []any{strings.NewReader(""), io.Discard, context.Background()}

// zeroArg is the argument callZero passes for a parameter of type t: the
// first interfaceArgs value that implements an interface t, else t's zero.
func zeroArg(t reflect.Type) reflect.Value {
	if t.Kind() == reflect.Interface && t.NumMethod() > 0 {
		for _, arg := range interfaceArgs {
			if v := reflect.ValueOf(arg); v.Type().Implements(t) {
				return v
			}
		}
	}
	return reflect.Zero(t)
}

// callZero calls fn with zeroArg for each fixed parameter and no variadic
// arguments.
func callZero(fn reflect.Value) []reflect.Value {
	ft := fn.Type()
	n := ft.NumIn()
	if ft.IsVariadic() {
		n--
	}
	args := make([]reflect.Value, n)
	for j := range args {
		args[j] = zeroArg(ft.In(j))
	}
	return fn.Call(args)
}

// drainIterators ranges over each result that is an iterator: a func taking
// one yield func that returns bool.
func drainIterators(results []reflect.Value) {
	for _, r := range results {
		rt := r.Type()
		if rt.Kind() != reflect.Func || r.IsNil() || rt.NumIn() != 1 || rt.NumOut() != 0 {
			continue
		}
		yt := rt.In(0)
		if yt.Kind() != reflect.Func || yt.NumOut() != 1 || yt.Out(0).Kind() != reflect.Bool {
			continue
		}
		yield := reflect.MakeFunc(yt, func([]reflect.Value) []reflect.Value {
			return []reflect.Value{reflect.ValueOf(true)}
		})
		r.Call([]reflect.Value{yield})
	}
}

// callRecovering runs fn and returns what it panicked with, or nil.
func callRecovering(fn func()) (p any) {
	defer func() {
		if r := recover(); r != nil {
			p = fmt.Sprint(r)
		}
	}()
	fn()
	return nil
}
