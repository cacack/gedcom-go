// event_order.go holds the event-order checks of DateLogicValidator: a burial
// or cremation before death, a christening or baptism before birth, a
// marriage after a spouse's death, and a birth after a birth parent's death.
//
// Unlike the three ordering codes in date_logic.go, these report only an
// order gedcom.Date.Bounds proves, so year-only dates in the same year (a
// burial in "1850", a death on "5 MAR 1850") are never reported.

package validator

import (
	"fmt"
	"math"

	"github.com/cacack/gedcom-go/v3/gedcom"
)

// posthumousBirthDays is how many days after a father's death his child may
// be born before CodeBirthAfterParentDeath reports it: about ten months of
// gestation. A mother's death allows none. The margin is added to the latest
// bound of the death date and compared with the earliest bound of the birth
// date, so a birth exactly posthumousBirthDays after the death is not reported.
const posthumousBirthDays = 300

// provenOrderSeverity reports whether Bounds proves that date a ends more
// than margin days before date b begins. It is SeverityError, or
// SeverityWarning when either date is approximate (ABT, CAL or EST; see
// isApproximate). found is false when either date is nil or has no bounds, an
// open end (BEF, AFT, FROM, TO) leaves the order unproven, or the dates may
// overlap; severity must then be ignored.
func provenOrderSeverity(a, b *gedcom.Date, margin int) (severity Severity, found bool) {
	if a == nil || b == nil {
		return SeverityInfo, false
	}
	_, aLatest, aOK := a.Bounds()
	bEarliest, _, bOK := b.Bounds()
	if !aOK || !bOK || aLatest == math.MaxInt || bEarliest == math.MinInt {
		return SeverityInfo, false
	}
	if aLatest+margin >= bEarliest {
		return SeverityInfo, false
	}
	if isApproximate(a) || isApproximate(b) {
		return SeverityWarning, true
	}
	return SeverityError, true
}

// checkBurialBeforeDeath reports each BURI or CREM event of ind dated before
// its death.
func (v *DateLogicValidator) checkBurialBeforeDeath(ind *gedcom.Individual) []Issue {
	deathDate := ind.DeathDate()
	if deathDate == nil {
		return nil
	}
	var issues []Issue
	for _, event := range ind.OccurredEvents() {
		if event.Type != gedcom.EventBurial && event.Type != gedcom.EventCremation {
			continue
		}
		severity, found := provenOrderSeverity(event.ParsedDate, deathDate, 0)
		if !found {
			continue
		}
		issues = append(issues, NewIssue(
			severity,
			CodeBurialBeforeDeath,
			fmt.Sprintf("%s date (%s) is before death date (%s)", event.Type, event.ParsedDate.Original, deathDate.Original),
			ind.XRef,
		).
			WithLineNumber(event.LineNumber).
			WithDetail("event", string(event.Type)).
			WithDetail("event_date", event.ParsedDate.Original).
			WithDetail("death_date", deathDate.Original))
	}
	return issues
}

// checkChristeningBeforeBirth reports each CHR or BAPM event of ind dated
// before its birth.
func (v *DateLogicValidator) checkChristeningBeforeBirth(ind *gedcom.Individual) []Issue {
	birthDate := ind.BirthDate()
	if birthDate == nil {
		return nil
	}
	var issues []Issue
	for _, event := range ind.OccurredEvents() {
		if event.Type != gedcom.EventChristening && event.Type != gedcom.EventBaptism {
			continue
		}
		severity, found := provenOrderSeverity(event.ParsedDate, birthDate, 0)
		if !found {
			continue
		}
		issues = append(issues, NewIssue(
			severity,
			CodeChristeningBeforeBirth,
			fmt.Sprintf("%s date (%s) is before birth date (%s)", event.Type, event.ParsedDate.Original, birthDate.Original),
			ind.XRef,
		).
			WithLineNumber(event.LineNumber).
			WithDetail("event", string(event.Type)).
			WithDetail("event_date", event.ParsedDate.Original).
			WithDetail("birth_date", birthDate.Original))
	}
	return issues
}

// checkMarriageAfterDeath reports each marriage, in a family where ind is a
// spouse, dated after ind's death.
func (v *DateLogicValidator) checkMarriageAfterDeath(doc *gedcom.Document, ind *gedcom.Individual) []Issue {
	if doc == nil {
		return nil
	}
	deathDate := ind.DeathDate()
	if deathDate == nil {
		return nil
	}
	var issues []Issue
	for _, fam := range ind.FamiliesAsSpouse(doc) {
		for _, event := range fam.OccurredEvents() {
			if event.Type != gedcom.EventMarriage {
				continue
			}
			severity, found := provenOrderSeverity(deathDate, event.ParsedDate, 0)
			if !found {
				continue
			}
			issues = append(issues, NewIssue(
				severity,
				CodeMarriageAfterDeath,
				fmt.Sprintf("marriage date (%s) is after death date (%s)", event.ParsedDate.Original, deathDate.Original),
				ind.XRef,
			).
				WithLineNumber(event.LineNumber).
				WithRelatedXRef(fam.XRef).
				WithDetail("death_date", deathDate.Original).
				WithDetail("marriage_date", event.ParsedDate.Original))
		}
	}
	return issues
}

// checkBirthAfterParentDeath reports each birth parent of ind who died before
// ind was born: a mother at any time before, a father (or a parent of unknown
// sex) more than posthumousBirthDays before. Parents are read from the
// families ind is a birth child of (see isBirthChildIn), so an adoptive or
// foster parent is not checked.
func (v *DateLogicValidator) checkBirthAfterParentDeath(doc *gedcom.Document, ind *gedcom.Individual) []Issue {
	if doc == nil {
		return nil
	}
	birthDate := ind.BirthDate()
	if birthDate == nil {
		return nil
	}
	var issues []Issue
	seen := map[string]bool{}
	for _, fam := range ind.FamiliesAsChild(doc) {
		if !isBirthChildIn(ind, fam) {
			continue
		}
		for _, parent := range []*gedcom.Individual{fam.HusbandIndividual(doc), fam.WifeIndividual(doc)} {
			if parent == nil || seen[parent.XRef] {
				continue
			}
			seen[parent.XRef] = true
			deathDate := parent.DeathDate()
			margin, parentType := posthumousBirthDays, "parent"
			switch parent.Sex {
			case "F":
				margin, parentType = 0, "mother"
			case "M":
				parentType = "father"
			}
			severity, found := provenOrderSeverity(deathDate, birthDate, margin)
			if !found {
				continue
			}
			issues = append(issues, NewIssue(
				severity,
				CodeBirthAfterParentDeath,
				fmt.Sprintf("child born (%s) after %s died (%s)", birthDate.Original, parentType, deathDate.Original),
				ind.XRef,
			).
				WithLineNumber(ind.BirthEvent().LineNumber).
				WithRelatedXRef(parent.XRef).
				WithDetail("child_birth", birthDate.Original).
				WithDetail("parent_death", deathDate.Original))
		}
	}
	return issues
}
