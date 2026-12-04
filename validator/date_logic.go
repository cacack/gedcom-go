// date_logic.go provides date logic validation for detecting genealogically impossible
// or improbable date relationships in GEDCOM data.
//
// The DateLogicValidator detects issues such as:
//   - Death before birth
//   - Children born before parents
//   - Marriage before birth
//   - Impossible ages (e.g., >120 years)
//   - Unreasonable parent ages at child's birth
//   - Burial before death, christening before birth, marriage after death and
//     birth after a parent's death (event_order.go)
//   - A person who is their own ancestor (ancestry_cycle.go)
//
// Each issue carries the line of the event that comes too early or too late,
// read from Event.LineNumber: the death for DEATH_BEFORE_BIRTH and
// IMPOSSIBLE_AGE, the child's birth for CHILD_BEFORE_PARENT,
// UNREASONABLE_PARENT_AGE and BIRTH_AFTER_PARENT_DEATH, the marriage for
// MARRIAGE_BEFORE_BIRTH and MARRIAGE_AFTER_DEATH, and the burial or
// christening for BURIAL_BEFORE_DEATH and CHRISTENING_BEFORE_BIRTH. An event
// not read from a file has none, so the issue's LineNumber is then 0.
// ANCESTRY_CYCLE carries the individual's record line.

package validator

import (
	"context"
	"fmt"
	"math"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// DateLogicConfig contains configurable thresholds for date logic validation.
type DateLogicConfig struct {
	// MaxReasonableAge is the maximum reasonable lifespan in years.
	// Ages exceeding this generate a warning. Default: 120.
	MaxReasonableAge int

	// MinParentAge is the minimum reasonable age to become a parent.
	// Parents younger than this at child's birth generate a warning. Default: 12.
	MinParentAge int

	// MaxMotherAge is the maximum reasonable age for a mother at child's birth.
	// Mothers older than this generate a warning. Default: 55.
	MaxMotherAge int

	// MaxFatherAge is the maximum reasonable age for a father at child's birth.
	// Fathers older than this generate a warning. Default: 90.
	MaxFatherAge int
}

// DefaultDateLogicConfig returns a DateLogicConfig with reasonable defaults.
func DefaultDateLogicConfig() *DateLogicConfig {
	return &DateLogicConfig{
		MaxReasonableAge: 120,
		MinParentAge:     12,
		MaxMotherAge:     55,
		MaxFatherAge:     90,
	}
}

// DateLogicValidator validates date logic in GEDCOM documents.
type DateLogicValidator struct {
	config *DateLogicConfig
}

// NewDateLogicValidator creates a new DateLogicValidator with the given configuration.
// If config is nil, default values are used.
func NewDateLogicValidator(config *DateLogicConfig) *DateLogicValidator {
	if config == nil {
		config = DefaultDateLogicConfig()
	}
	// Apply defaults for any zero values
	if config.MaxReasonableAge == 0 {
		config.MaxReasonableAge = 120
	}
	if config.MinParentAge == 0 {
		config.MinParentAge = 12
	}
	if config.MaxMotherAge == 0 {
		config.MaxMotherAge = 55
	}
	if config.MaxFatherAge == 0 {
		config.MaxFatherAge = 90
	}
	return &DateLogicValidator{config: config}
}

// Validate runs all date logic validations on the document and returns any issues found.
func (v *DateLogicValidator) Validate(doc *gedcom.Document) []Issue {
	return v.validate(context.Background(), doc)
}

// validate is Validate stopping early, with the issues found so far, once ctx
// is done; it checks ctx before each individual.
func (v *DateLogicValidator) validate(ctx context.Context, doc *gedcom.Document) []Issue {
	if doc == nil {
		return nil
	}

	var issues []Issue
	for _, ind := range doc.Individuals() {
		if ctx.Err() != nil {
			break
		}
		issues = append(issues, v.ValidateIndividual(doc, ind)...)
	}
	if ctx.Err() == nil {
		issues = append(issues, checkAncestryCycles(ctx, doc)...)
	}
	return issues
}

// ValidateIndividual runs the per-individual date logic checks on a single
// individual. The ancestry cycle check (CodeAncestryCycle) needs the whole document and is
// run only by Validate.
func (v *DateLogicValidator) ValidateIndividual(doc *gedcom.Document, ind *gedcom.Individual) []Issue {
	if ind == nil {
		return nil
	}

	var issues []Issue

	// Check death before birth
	if issue := v.checkDeathBeforeBirth(ind); issue != nil {
		issues = append(issues, *issue)
	}

	// Check child born before parent
	issues = append(issues, v.checkChildBeforeParent(doc, ind)...)

	// Check marriage before birth
	issues = append(issues, v.checkMarriageBeforeBirth(doc, ind)...)

	// Check reasonable age (lifespan)
	if issue := v.checkReasonableAge(ind); issue != nil {
		issues = append(issues, *issue)
	}

	// Check reasonable parent age
	issues = append(issues, v.checkReasonableParentAge(doc, ind)...)

	// Check event order: burial, christening, marriage and birth against
	// death and birth
	issues = append(issues, v.checkBurialBeforeDeath(ind)...)
	issues = append(issues, v.checkChristeningBeforeBirth(ind)...)
	issues = append(issues, v.checkMarriageAfterDeath(doc, ind)...)
	issues = append(issues, v.checkBirthAfterParentDeath(doc, ind)...)

	return issues
}

// checkDeathBeforeBirth checks if an individual's death date is before their birth date.
// Returns an Issue whose severity comes from orderSeverity if detected, nil otherwise.
func (v *DateLogicValidator) checkDeathBeforeBirth(ind *gedcom.Individual) *Issue {
	birthDate := ind.BirthDate()
	deathDate := ind.DeathDate()

	// Skip if either date is missing
	if birthDate == nil || deathDate == nil {
		return nil
	}

	// Skip if either date has no year (can't compare meaningfully)
	if birthDate.Year == 0 || deathDate.Year == 0 {
		return nil
	}

	// Check if death is before birth
	if severity, found := orderSeverity(deathDate, birthDate); found {
		issue := NewIssue(
			severity,
			CodeDeathBeforeBirth,
			fmt.Sprintf("death date (%s) is %s birth date (%s)", deathDate.Original, orderVerb(severity), birthDate.Original),
			ind.XRef,
		).
			WithLineNumber(ind.DeathEvent().LineNumber).
			WithDetail("birth_date", birthDate.Original).
			WithDetail("death_date", deathDate.Original)
		return &issue
	}

	return nil
}

// checkChildBeforeParent checks if an individual was born before any of their
// birth parents (see birthParents), so an adoptive, foster or step parent born
// after the child is not reported.
// Returns an Issue for each parent born after the child, with severity from orderSeverity.
func (v *DateLogicValidator) checkChildBeforeParent(doc *gedcom.Document, ind *gedcom.Individual) []Issue {
	if doc == nil {
		return nil
	}

	childBirth := ind.BirthDate()
	if childBirth == nil || childBirth.Year == 0 {
		return nil
	}

	var issues []Issue
	for _, parent := range birthParents(doc, ind) {
		parentBirth := parent.BirthDate()
		if parentBirth == nil || parentBirth.Year == 0 {
			continue
		}

		// Child born before parent is impossible
		if severity, found := orderSeverity(childBirth, parentBirth); found {
			issue := NewIssue(
				severity,
				CodeChildBeforeParent,
				fmt.Sprintf("child born (%s) %s parent born (%s)", childBirth.Original, orderVerb(severity), parentBirth.Original),
				ind.XRef,
			).
				WithLineNumber(ind.BirthEvent().LineNumber).
				WithRelatedXRef(parent.XRef).
				WithDetail("child_birth", childBirth.Original).
				WithDetail("parent_birth", parentBirth.Original)
			issues = append(issues, issue)
		}
	}

	return issues
}

// checkMarriageBeforeBirth checks if an individual was married before they were born.
// Returns an Issue for each marriage dated before birth, with severity from orderSeverity.
func (v *DateLogicValidator) checkMarriageBeforeBirth(doc *gedcom.Document, ind *gedcom.Individual) []Issue {
	if doc == nil {
		return nil
	}

	birthDate := ind.BirthDate()
	if birthDate == nil || birthDate.Year == 0 {
		return nil
	}

	var issues []Issue

	// Check all families where this individual is a spouse, by the
	// reciprocal-link rule (gedcom.Individual.IsSpouseIn) the parent and
	// child checks follow too.
	for _, fam := range ind.FamiliesAsSpouse(doc) {

		// Look for marriage events. A negative assertion (NO MARR) records a
		// marriage that did not happen, so its date says nothing about birth.
		for _, event := range fam.OccurredEvents() {
			if event.Type != gedcom.EventMarriage {
				continue
			}

			marriageDate := event.ParsedDate
			if marriageDate == nil || marriageDate.Year == 0 {
				continue
			}

			// Marriage before birth is impossible
			if severity, found := orderSeverity(marriageDate, birthDate); found {
				issue := NewIssue(
					severity,
					CodeMarriageBeforeBirth,
					fmt.Sprintf("marriage date (%s) is %s birth date (%s)", marriageDate.Original, orderVerb(severity), birthDate.Original),
					ind.XRef,
				).
					WithLineNumber(event.LineNumber).
					WithRelatedXRef(fam.XRef).
					WithDetail("birth_date", birthDate.Original).
					WithDetail("marriage_date", marriageDate.Original)
				issues = append(issues, issue)
			}
		}
	}

	return issues
}

// orderSeverity reports whether date a may fall before date b, and how
// certain that is. It is SeverityError when the bounds prove it (a's latest day
// is before b's earliest; see gedcom.Date.Bounds), and SeverityWarning when
// Compare puts a first but the dates are too imprecise to prove it, as with
// "1503" against "2 FEB 1503". An approximate date (ABT, CAL or EST) on
// either side caps it at SeverityWarning even when the bounds are disjoint,
// since Bounds does not guess how far "about" reaches; INT names an exact
// date and is not capped. found is false when a is not before b by Compare,
// or the bounds prove it is not; severity is then SeverityInfo and must be
// ignored.
func orderSeverity(a, b *gedcom.Date) (severity Severity, found bool) {
	aEarliest, aLatest, aOK := a.Bounds()
	bEarliest, bLatest, bOK := b.Bounds()
	if aOK && bOK {
		if aLatest < bEarliest {
			if isApproximate(a) || isApproximate(b) {
				return SeverityWarning, true
			}
			return SeverityError, true
		}
		// The bounds prove a is not before b; checked ahead of IsBefore so
		// the bounds decide whenever they can, whatever Compare's sort order.
		if aEarliest >= bLatest {
			return SeverityInfo, false
		}
	}
	if a.IsBefore(b) {
		return SeverityWarning, true
	}
	return SeverityInfo, false
}

// isApproximate reports whether d carries an ABT, CAL or EST modifier. Only
// the top-level Modifier is checked: the date grammar does not let ABT, CAL or
// EST appear inside BET, FROM/TO, BEF or AFT, so ranges are never approximate.
func isApproximate(d *gedcom.Date) bool {
	switch d.Modifier {
	case gedcom.ModifierAbout, gedcom.ModifierCalculated, gedcom.ModifierEstimated:
		return true
	default:
		return false
	}
}

// orderVerb phrases an ordering issue's message for its severity.
func orderVerb(severity Severity) string {
	if severity == SeverityError {
		return "before"
	}
	return "possibly before"
}

// checkReasonableAge checks if an individual's lifespan exceeds the maximum reasonable age.
// Returns an Issue with Warning severity if the age at death, as maxAge reads
// it from gedcom.AgeAt, exceeds the configured maximum.
func (v *DateLogicValidator) checkReasonableAge(ind *gedcom.Individual) *Issue {
	birthDate := ind.BirthDate()
	deathDate := ind.DeathDate()

	// Skip if either date is missing
	if birthDate == nil || deathDate == nil {
		return nil
	}

	youngest, oldest, ok := gedcom.AgeAt(birthDate, deathDate)
	if !ok {
		return nil
	}

	// Check if age exceeds maximum
	if years, prefix := maxAge(youngest, oldest); years > v.config.MaxReasonableAge {
		issue := NewIssue(
			SeverityWarning,
			CodeImpossibleAge,
			fmt.Sprintf("age of %s%d years exceeds maximum reasonable age of %d",
				prefix, years, v.config.MaxReasonableAge),
			ind.XRef,
		).
			WithLineNumber(ind.DeathEvent().LineNumber).
			WithDetail("age", fmt.Sprintf("%d", years)).
			WithDetail("max_age", fmt.Sprintf("%d", v.config.MaxReasonableAge)).
			WithDetail("birth_date", birthDate.Original).
			WithDetail("death_date", deathDate.Original)
		return &issue
	}

	return nil
}

// checkReasonableParentAge checks if an individual was a reasonable age when their children were born.
// Only birth children count: a child whose FAMC to the family carries a
// non-birth pedigree (ADOPTED, FOSTER, OTHER, ...) is skipped, since a step,
// adoptive or foster parent's age says nothing about the child's birth.
// Returns Issues with Warning severity for each child where the parent's age was unreasonable.
func (v *DateLogicValidator) checkReasonableParentAge(doc *gedcom.Document, ind *gedcom.Individual) []Issue {
	if doc == nil {
		return nil
	}

	parentBirth := ind.BirthDate()
	if parentBirth == nil || parentBirth.Year == 0 {
		return nil
	}

	// Determine max age based on sex
	var maxParentAge int
	if ind.Sex == "F" {
		maxParentAge = v.config.MaxMotherAge
	} else {
		// Default to father's age for male or unknown sex
		maxParentAge = v.config.MaxFatherAge
	}

	var issues []Issue
	children := birthChildren(doc, ind)

	for _, child := range children {
		childBirth := child.BirthDate()
		if childBirth == nil || childBirth.Year == 0 {
			continue
		}

		// The range of the parent's age when the child was born
		youngest, oldest, ok := gedcom.AgeAt(parentBirth, childBirth)
		if !ok {
			continue
		}

		// Check if parent was too young: even the oldest age the dates allow
		// is below the minimum. An unbounded oldest age cannot be.
		if parentAge := oldest; parentAge < v.config.MinParentAge {
			prefix := ""
			if youngest != oldest {
				prefix = "at most "
			}
			issue := NewIssue(
				SeverityWarning,
				CodeUnreasonableParentAge,
				fmt.Sprintf("parent was %s%d years old at child's birth (minimum: %d)",
					prefix, parentAge, v.config.MinParentAge),
				ind.XRef,
			).
				WithLineNumber(child.BirthEvent().LineNumber).
				WithRelatedXRef(child.XRef).
				WithDetail("parent_age", fmt.Sprintf("%d", parentAge)).
				WithDetail("min_age", fmt.Sprintf("%d", v.config.MinParentAge)).
				WithDetail("parent_birth", parentBirth.Original).
				WithDetail("child_birth", childBirth.Original)
			issues = append(issues, issue)
		}

		// Check if parent was too old
		if parentAge, prefix := maxAge(youngest, oldest); parentAge > maxParentAge {
			parentType := "father"
			if ind.Sex == "F" {
				parentType = "mother"
			}
			issue := NewIssue(
				SeverityWarning,
				CodeUnreasonableParentAge,
				fmt.Sprintf("%s was %s%d years old at child's birth (maximum: %d)",
					parentType, prefix, parentAge, maxParentAge),
				ind.XRef,
			).
				WithLineNumber(child.BirthEvent().LineNumber).
				WithRelatedXRef(child.XRef).
				WithDetail("parent_age", fmt.Sprintf("%d", parentAge)).
				WithDetail("max_age", fmt.Sprintf("%d", maxParentAge)).
				WithDetail("parent_birth", parentBirth.Original).
				WithDetail("child_birth", childBirth.Original)
			issues = append(issues, issue)
		}
	}

	return issues
}

// birthChildren returns ind's children, as Individual.Children does, less any
// child linked to that family by a non-birth pedigree (see isBirthChildIn).
func birthChildren(doc *gedcom.Document, ind *gedcom.Individual) []*gedcom.Individual {
	var children []*gedcom.Individual
	for _, fam := range ind.FamiliesAsSpouse(doc) {
		for _, child := range fam.ChildrenIndividuals(doc) {
			if isBirthChildIn(child, fam) {
				children = append(children, child)
			}
		}
	}
	return children
}

// birthParents returns ind's parents, as Individual.Parents does, from only the
// families ind is a birth child of (see isBirthChildIn), each parent once.
// Every parent/child date check reads parents and children through
// birthParents and birthChildren, so all apply one pedigree rule.
func birthParents(doc *gedcom.Document, ind *gedcom.Individual) []*gedcom.Individual {
	var parents []*gedcom.Individual
	seen := map[string]bool{}
	for _, fam := range ind.FamiliesAsChild(doc) {
		if !isBirthChildIn(ind, fam) {
			continue
		}
		for _, parent := range []*gedcom.Individual{fam.HusbandIndividual(doc), fam.WifeIndividual(doc)} {
			if parent != nil && !seen[parent.XRef] {
				seen[parent.XRef] = true
				parents = append(parents, parent)
			}
		}
	}
	return parents
}

// isBirthChildIn reports whether any FAMC link from child to fam has a birth
// pedigree (see gedcom.IsBirthPedigree), as gedcom.BirthAncestorsWithGenerations
// does; a child with no FAMC link to fam counts as a birth child.
func isBirthChildIn(child *gedcom.Individual, fam *gedcom.Family) bool {
	linked := false
	for k := range child.ChildInFamilies {
		link := &child.ChildInFamilies[k]
		if link.FamilyXRef != fam.XRef {
			continue
		}
		if gedcom.IsBirthPedigree(link.Pedigree) {
			return true
		}
		linked = true
	}
	return !linked
}

// maxAge reads the age checked against a maximum from a gedcom.AgeAt range:
// the oldest age the dates allow, so a finding is reported when the age may
// exceed the maximum, or the youngest when an open-ended date (BEF, AFT, FROM,
// TO) leaves the oldest unbounded. prefix qualifies an inexact age for an
// issue message: "up to " or "at least ", or empty when the age is exact.
func maxAge(youngest, oldest int) (age int, prefix string) {
	switch oldest {
	case math.MaxInt:
		return youngest, "at least "
	case youngest:
		return oldest, ""
	default:
		return oldest, "up to "
	}
}
