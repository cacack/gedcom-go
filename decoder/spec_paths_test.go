package decoder_test

// spec_paths_test.go runs every document spec_cases_test.go generates from
// the vendored specification tables down every path a document takes through
// this library (issue #1079):
//
//   - decode -> encode -> decode, on the raw write path (Tags as decoded) and
//     the typed one (every record's Tags cleared, so entities are the only
//     source), comparing typed models; a multi-line value must reach the typed
//     model folded, and an extension child must survive both writes;
//   - the validator, with the grammar check, for the document's own version;
//   - the converter to every other version, whose output must pass that
//     version's grammar check or report what it could not convert.
//
// A failure no specKnownGaps entry explains fails the test, and so does an
// entry that explains nothing, so the list stays exact. Every entry links the
// issue that tracks it.

import (
	"bytes"
	"fmt"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/cacack/gedcom-go/v3/converter"
	"github.com/cacack/gedcom-go/v3/decoder"
	"github.com/cacack/gedcom-go/v3/encoder"
	"github.com/cacack/gedcom-go/v3/gedcom"
	"github.com/cacack/gedcom-go/v3/validator"
)

// The checks a case can fail, named in failures and in specKnownGaps.
const (
	checkDecode    = "decode"
	checkRaw       = "roundtrip-raw"
	checkTyped     = "roundtrip-typed"
	checkMultiline = "multiline"
	checkExtension = "extension"
	checkValidate  = "validate"
	checkConvert   = "convert"
)

// specKnownGap is a set of known failures, tracked by one issue.
type specKnownGap struct {
	// check is the check that fails.
	check string
	// version is the case's version.
	version string
	// target is, for checkConvert, the version converted to.
	target string
	// paths match a case whose dotted tag path is one of them or ends with
	// "." and one of them; none matches every path.
	paths []string
	// messages match a failure whose detail contains one of them; none
	// matches every detail.
	messages []string
	// issue tracks the gap: "#N", or one of the specUnfiled descriptions.
	issue string
}

// specPathMatches reports whether a case's dotted tag path is path or ends
// with it.
func specPathMatches(casePath, path string) bool {
	return casePath == path || strings.HasSuffix(casePath, "."+path)
}

// match reports whether gap explains f, and which of its paths and messages
// did, or -1 for a list left empty.
func (gap *specKnownGap) match(f *specFailure) (ok bool, path, message int) {
	if gap.check != f.check || gap.version != f.c.Version || gap.target != f.target {
		return false, -1, -1
	}
	path, message = -1, -1
	if len(gap.paths) > 0 {
		if path = slices.IndexFunc(gap.paths, func(p string) bool { return specPathMatches(f.c.Path, p) }); path < 0 {
			return false, -1, -1
		}
	}
	if len(gap.messages) > 0 {
		if message = slices.IndexFunc(gap.messages, func(m string) bool { return strings.Contains(f.detail, m) }); message < 0 {
			return false, -1, -1
		}
	}
	return true, path, message
}

// specFailure is one check a case failed.
type specFailure struct {
	check  string
	target string
	// index orders failures by case, so reports do not depend on which
	// worker finished first.
	index  int
	c      decoder.SpecCase
	detail string
	// cause groups failures for reporting: the structure under test, or for
	// a validator issue its code and message with values left out.
	cause string
}

// specVersions are the versions a case is converted between.
var specVersions = []gedcom.Version{gedcom.Version55, gedcom.Version551, gedcom.Version70}

// TestSpecPaths runs every generated case down every path. Under -short it
// takes every payload case and one placement case in eight.
func TestSpecPaths(t *testing.T) {
	cases := decoder.SpecCases(t)

	counts := map[string]int{}
	var run []decoder.SpecCase
	placements := 0
	for _, c := range cases {
		if c.Shape == decoder.SpecShapePlacement {
			placements++
			if testing.Short() && placements%8 != 0 {
				continue
			}
		}
		counts[c.Version+" "+c.Shape]++
		run = append(run, c)
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var summary strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&summary, "\n  %-22s %6d", k, counts[k])
	}
	t.Logf("%d (path, payload) cases of %d generated:%s", len(run), len(cases), summary.String())

	var (
		mu       sync.Mutex
		failures []specFailure
		next     = make(chan int)
		wg       sync.WaitGroup
	)
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				found := specRun(i, &run[i])
				mu.Lock()
				failures = append(failures, found...)
				mu.Unlock()
			}
		}()
	}
	for i := range run {
		next <- i
	}
	close(next)
	wg.Wait()
	sort.SliceStable(failures, func(i, j int) bool { return failures[i].index < failures[j].index })

	usedPath := make([][]bool, len(specKnownGaps))
	usedMessage := make([][]bool, len(specKnownGaps))
	for i, gap := range specKnownGaps {
		usedPath[i] = make([]bool, max(1, len(gap.paths)))
		usedMessage[i] = make([]bool, max(1, len(gap.messages)))
	}
	unexplained := map[string][]specFailure{}
	for _, f := range failures {
		explained := false
		for i := range specKnownGaps {
			if ok, path, message := specKnownGaps[i].match(&f); ok {
				usedPath[i][max(0, path)] = true
				usedMessage[i][max(0, message)] = true
				explained = true
				break
			}
		}
		if !explained {
			key := f.check + " " + f.target + " " + f.c.Version + " " + f.cause
			unexplained[key] = append(unexplained[key], f)
		}
	}

	// Report one example per cause, with how many cases share it, so one
	// defect reached a thousand ways reads as one.
	keys = keys[:0]
	for k := range unexplained {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		group := unexplained[k]
		f := group[0]
		target := ""
		if f.target != "" {
			target = " -> " + f.target
		}
		t.Errorf("%s%s: %s (%d cases)\n  %s\n%s", f.check, target, f.c.Name(), len(group), f.detail, f.c.Doc)
	}

	// An entry the -short sample may not reach is not reported as stale.
	if testing.Short() {
		return
	}
	// An empty paths or messages list matches anything and has the one slot,
	// so an unused slot there means the whole entry is stale.
	for i, gap := range specKnownGaps {
		if len(gap.paths) == 0 && !usedPath[i][0] || len(gap.messages) == 0 && !usedMessage[i][0] {
			t.Errorf("specKnownGaps %s %s %s (%s): the entry explains no failure; remove it",
				gap.check, gap.version, gap.target, gap.issue)
			continue
		}
		for j, used := range usedPath[i] {
			if !used {
				t.Errorf("specKnownGaps %s %s %s (%s): path %q explains no failure; remove it",
					gap.check, gap.version, gap.target, gap.issue, gap.paths[j])
			}
		}
		for j, used := range usedMessage[i] {
			if !used {
				t.Errorf("specKnownGaps %s %s %s (%s): message %q explains no failure; remove it",
					gap.check, gap.version, gap.target, gap.issue, gap.messages[j])
			}
		}
	}
}

// specRun runs one case down every path and returns what it failed.
func specRun(index int, c *decoder.SpecCase) []specFailure {
	var failures []specFailure
	fail := func(check, target, format string, args ...any) {
		failures = append(failures, specFailure{check: check, target: target, index: index, c: *c,
			detail: fmt.Sprintf(format, args...), cause: c.Structure})
	}
	failIssue := func(check, target string, issue validator.Issue, suffix string) {
		failures = append(failures, specFailure{check: check, target: target, index: index, c: *c,
			detail: issue.String() + suffix, cause: issue.Code + " " + specQuoted.ReplaceAllString(issue.Message, `"…"`)})
	}

	doc, err := decoder.Decode(strings.NewReader(c.Doc))
	if err != nil {
		fail(checkDecode, "", "%v", err)
		return failures
	}
	model := specModel(doc)

	// A structure the typed model holds must hold the folded value there; one
	// it does not (raw only) must keep it in its raw tag. Neither is a loss of
	// the whole value, which no guard on the payload may excuse.
	if c.Shape == decoder.SpecShapeMultiline {
		if strings.Contains(model, c.Payload) {
			if !strings.Contains(model, c.Folded) {
				fail(checkMultiline, "", "the typed model holds %q but not the folded %q", c.Payload, c.Folded)
			}
		} else if !specRawHolds(doc, c.Folded) {
			fail(checkMultiline, "", "neither the typed model nor a raw tag holds the folded %q", c.Folded)
		}
	}

	for _, typed := range []bool{false, true} {
		check := checkRaw
		if typed {
			check = checkTyped
		}
		out, again, err := specRewrite(c.Doc, typed)
		if err != nil {
			fail(check, "", "%v", err)
			continue
		}
		if got := specModel(again); got != model {
			fail(check, "", "typed model changed:\n  before %s\n%s", specFirstDiff(model, got), out)
		}
		if c.Shape == decoder.SpecShapeExtension && !specHasLine(out, c.Path+"."+decoder.SpecExtensionTag) {
			fail(checkExtension, "", "%s write dropped the extension child:\n%s", check, out)
		}
	}

	v := validator.NewWithOptions(&validator.ValidateOptions{CheckGrammar: true})
	for _, issue := range v.ValidateAll(doc) {
		if issue.Severity == validator.SeverityError {
			failIssue(checkValidate, "", issue, "")
		}
	}

	for _, target := range specVersions {
		if string(target) == c.Version {
			continue
		}
		src, err := decoder.Decode(strings.NewReader(c.Doc))
		if err != nil {
			continue // reported above
		}
		converted, report, err := converter.Convert(src, target)
		if err != nil {
			fail(checkConvert, string(target), "Convert: %v", err)
			continue
		}
		for _, issue := range v.ValidateAll(converted) {
			if issue.Severity == validator.SeverityError && !specReported(&issue, report) {
				failIssue(checkConvert, string(target), issue, ", with no report entry")
			}
		}
	}
	return failures
}

// specQuoted matches a quoted value in an issue message.
var specQuoted = regexp.MustCompile(`"[^"]*"`)

// specModel renders doc's typed model for comparison across a round trip.
// The encoder writes UTF-8 whatever the source declared, so the declared and
// detected encodings are left out: they are what a rewrite changes by design.
func specModel(doc *gedcom.Document) string {
	if doc.Header != nil {
		encoding, detected := doc.Header.Encoding, doc.Header.DetectedEncoding
		doc.Header.Encoding, doc.Header.DetectedEncoding = "", ""
		defer func() { doc.Header.Encoding, doc.Header.DetectedEncoding = encoding, detected }()
	}
	return decoder.SpecTypedModel(doc)
}

// specRawHolds reports whether a raw header or record tag of doc has value
// as its value once the CONC and CONT children that follow it are folded in.
func specRawHolds(doc *gedcom.Document, value string) bool {
	lists := make([][]*gedcom.Tag, 0, len(doc.Records)+1)
	if doc.Header != nil {
		lists = append(lists, doc.Header.Tags)
	}
	for _, record := range doc.Records {
		lists = append(lists, record.Tags)
	}
	for _, tags := range lists {
		for i, tag := range tags {
			folded := tag.Value
			for _, next := range tags[i+1:] {
				if next.Level != tag.Level+1 || (next.Tag != "CONC" && next.Tag != "CONT") {
					break
				}
				if next.Tag == "CONT" {
					folded += "\n"
				}
				folded += next.Value
			}
			if folded == value {
				return true
			}
		}
	}
	return false
}

// specRewrite decodes doc, encodes it -- from the records' entities when
// typed -- and decodes the result.
func specRewrite(doc string, typed bool) (string, *gedcom.Document, error) {
	first, err := decoder.Decode(strings.NewReader(doc))
	if err != nil {
		return "", nil, err
	}
	if typed {
		// Clearing a record's Tags is the documented way to make its entity
		// the source of the output. The header stays as decoded: most of its
		// typed fields are read views the encoder never writes (gedcom.Header).
		for _, record := range first.Records {
			record.Tags = nil
		}
	}
	var buf bytes.Buffer
	if err := encoder.Encode(&buf, first); err != nil {
		return "", nil, fmt.Errorf("encode: %w", err)
	}
	again, err := decoder.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return buf.String(), nil, fmt.Errorf("re-decode: %w\n%s", err, buf.String())
	}
	return buf.String(), again, nil
}

// specReported reports whether a grammar error in converted output has a
// conversion report entry: one in any channel whose path is in the error's
// record (or the header) and names the error's tag, or whose original is the
// error's value. The match does not tie the entry to the failing line: it
// relies on each generated record probing one structure, so a note on the
// same tag in the same record is about that structure.
func specReported(issue *validator.Issue, report *gedcom.ConversionReport) bool {
	tag, value := issue.Details["tag"], issue.Details["value"]
	for _, notes := range [][]gedcom.ConversionNote{
		report.Dropped, report.Normalized, report.Approximated, report.Preserved,
	} {
		for _, n := range notes {
			inRecord := strings.HasPrefix(n.Path, "Header")
			if issue.RecordXRef != "" {
				inRecord = strings.Contains(n.Path, issue.RecordXRef)
			}
			if !inRecord {
				continue
			}
			segments := strings.Split(n.Path, " > ")
			last, _, _ := strings.Cut(segments[len(segments)-1], "[")
			if (tag != "" && last == tag) || (value != "" && strings.Contains(n.Original, value)) {
				return true
			}
		}
	}
	return false
}

// specHasLine reports whether a GEDCOM text has a line at the dotted tag path.
func specHasLine(text, path string) bool {
	var stack []string
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		level := 0
		if _, err := fmt.Sscan(fields[0], &level); err != nil || level > len(stack) {
			continue
		}
		tag := fields[1]
		if strings.HasPrefix(tag, "@") && len(fields) > 2 {
			tag = fields[2]
		}
		stack = append(stack[:level], tag)
		if strings.Join(stack, ".") == path {
			return true
		}
	}
	return false
}

// specFirstDiff shows where two renderings of a typed model part.
func specFirstDiff(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	from := max(0, i-80)
	clip := func(s string) string {
		return s[from:min(len(s), i+120)]
	}
	return fmt.Sprintf("...%s\n  after  ...%s", clip(a), clip(b))
}
