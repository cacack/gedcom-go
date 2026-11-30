package gedcom

import (
	"math"
	"time"
)

// DefaultLivingMaxAge is the age threshold, in years, that
// [Individual.PresumedLiving] applies when LivingConfig.MaxAge is not set.
const DefaultLivingMaxAge = 110

// LivingConfig configures [Individual.PresumedLiving].
type LivingConfig struct {
	// MaxAge is the age threshold in years: a dated event more than MaxAge
	// years before ReferenceYear rules out a living individual. Zero or
	// negative means DefaultLivingMaxAge.
	MaxAge int

	// ReferenceYear is the Gregorian year the test is made in. Zero means
	// the current year; set it to make results reproducible, as in tests.
	ReferenceYear int
}

// LivingReason names the rule that decided [Individual.PresumedLiving].
type LivingReason string

const (
	// LivingReasonDeath: the individual has a death, burial or cremation
	// event (DEAT, BURI, CREM), with or without a date, including the bare
	// death flag "1 DEAT Y". Not living.
	LivingReasonDeath LivingReason = "death"

	// LivingReasonOldEvent: one of the individual's own events or
	// attributes is dated more than MaxAge years before ReferenceYear.
	// Not living.
	LivingReasonOldEvent LivingReason = "old-event"

	// LivingReasonOldFamilyEvent: an event of a family the individual is a
	// spouse in (marriage, divorce, ...) is dated more than MaxAge years
	// before ReferenceYear. Not living.
	LivingReasonOldFamilyEvent LivingReason = "old-family-event"

	// LivingReasonOldChildEvent: an event or attribute of one of the
	// individual's children (a birth, say) is dated more than MaxAge years
	// before ReferenceYear, so the individual was born before it. Not living.
	LivingReasonOldChildEvent LivingReason = "old-child-event"

	// LivingReasonWithinThreshold: at least one date could be placed, but
	// none is more than MaxAge years before ReferenceYear. Presumed living.
	LivingReasonWithinThreshold LivingReason = "within-threshold"

	// LivingReasonNoDates: no date that can be placed in time was found,
	// so the individual is presumed living, the protective default.
	LivingReasonNoDates LivingReason = "no-dates"
)

// PresumedLiving reports whether the individual is presumed to be living, and
// which rule decided: one documented test that consumers who publish or share
// tree data can adopt before redacting. It compares whole years and consults
// close relatives, so it can differ from a consumer's own rule (one based on
// birth date alone, say). The rules, in order:
//
//  1. A death, burial or cremation event (DEAT, BURI, CREM), dated or not,
//     including the death flag "1 DEAT Y": not living (LivingReasonDeath).
//  2. A dated event or attribute of the individual's own more than
//     cfg.MaxAge years before cfg.ReferenceYear: not living
//     (LivingReasonOldEvent).
//  3. The same for an event of a family the individual is a spouse in
//     (LivingReasonOldFamilyEvent).
//  4. The same for an event or attribute of one of the individual's
//     children (LivingReasonOldChildEvent).
//  5. Otherwise presumed living: LivingReasonWithinThreshold when some date
//     could be placed, LivingReasonNoDates when none could. An individual
//     with no dates at all is presumed living, the protective default.
//
// The families and children are those FamiliesAsSpouse and Children
// return, so a family link counts only when both sides record it (the
// reciprocal-link rule, see IsSpouseIn).
//
// Only those close relatives are consulted. Parents' and spouses' dates are
// not: they bound the individual's birth only by assuming an age gap, and
// the test assumes nothing. Negative assertions (NO DEAT, IsNegative) are
// ignored, and so are LDS ordinances, which can be performed by proxy.
//
// An event counts as more than MaxAge years old when the latest year its
// date can denote ([Date.Bounds], in the proleptic Gregorian calendar) is
// more than MaxAge years before ReferenceYear: with the default of 110 and a
// reference year of 2026, a birth in 1915 or earlier decides, one in 1916
// does not, and "AFT 1800" never does. Only the parsed date (ParsedDate,
// which the decoder fills) is read: a phrase date, one Bounds cannot place,
// or an Event or Attribute built with Date but no ParsedDate is treated as no
// date. A nil individual is presumed living (LivingReasonNoDates).
//
// Rules 3 and 4 need doc. With a nil doc only the individual's own record is
// read, so LivingReasonWithinThreshold and LivingReasonNoDates then mean that
// relatives were not consulted, not that they had no old dates.
func (i *Individual) PresumedLiving(doc *Document, cfg LivingConfig) (bool, LivingReason) {
	d := i.PresumedLivingDecision(doc, cfg)
	return d.Living, d.Reason
}

// LivingDecision is the outcome of [Individual.PresumedLivingDecision]: the
// result and rule of [Individual.PresumedLiving], plus the event that decided.
type LivingDecision struct {
	// Living and Reason are what PresumedLiving returns.
	Living bool
	Reason LivingReason

	// Tag is the deciding event's or attribute's tag ("BIRT", "MARR",
	// "OCCU", ...). For LivingReasonDeath it is "DEAT" when the individual
	// has one, otherwise "BURI" or "CREM". Empty for
	// LivingReasonWithinThreshold and LivingReasonNoDates.
	Tag string

	// Date is the deciding event's DATE as written (its Date field), which
	// may be empty for LivingReasonDeath.
	Date string

	// XRef is the record the deciding event is on: the individual for
	// LivingReasonDeath and LivingReasonOldEvent, the spouse family for
	// LivingReasonOldFamilyEvent, the child for LivingReasonOldChildEvent.
	XRef string
}

// PresumedLivingDecision applies the rules of [Individual.PresumedLiving]
// and also reports the event that decided, so a caller can say why someone
// is presumed dead ("child @I2@ born 3 MAR 1901") or tell a death by burial
// only from one with a DEAT. Where several events would decide under the
// same rule, the first in record order is reported, the individual's events
// before their attributes.
func (i *Individual) PresumedLivingDecision(doc *Document, cfg LivingConfig) LivingDecision {
	if i == nil {
		return LivingDecision{Living: true, Reason: LivingReasonNoDates}
	}
	if death := i.livingDeathEvent(); death != nil {
		return LivingDecision{Reason: LivingReasonDeath, Tag: string(death.Type), Date: death.Date, XRef: i.XRef}
	}

	maxAge := cfg.MaxAge
	if maxAge <= 0 {
		maxAge = DefaultLivingMaxAge
	}
	refYear := cfg.ReferenceYear
	if refYear == 0 {
		refYear = time.Now().Year()
	}
	s := livingScan{cutoffYear: refYear - maxAge}

	if tag, date, ok := s.individual(i); ok {
		return LivingDecision{Reason: LivingReasonOldEvent, Tag: tag, Date: date, XRef: i.XRef}
	}
	for _, fam := range i.FamiliesAsSpouse(doc) {
		if tag, date, ok := s.events(fam.OccurredEvents()); ok {
			return LivingDecision{Reason: LivingReasonOldFamilyEvent, Tag: tag, Date: date, XRef: fam.XRef}
		}
	}
	for _, child := range i.Children(doc) {
		if tag, date, ok := s.individual(child); ok {
			return LivingDecision{Reason: LivingReasonOldChildEvent, Tag: tag, Date: date, XRef: child.XRef}
		}
	}
	if s.dated {
		return LivingDecision{Living: true, Reason: LivingReasonWithinThreshold}
	}
	return LivingDecision{Living: true, Reason: LivingReasonNoDates}
}

// livingDeathEvent returns the individual's first occurred DEAT, or failing
// that its first BURI or CREM, or nil when it has none.
func (i *Individual) livingDeathEvent() *Event {
	var disposal *Event
	for _, event := range i.OccurredEvents() {
		switch event.Type {
		case EventDeath:
			return event
		case EventBurial, EventCremation:
			if disposal == nil {
				disposal = event
			}
		}
	}
	return disposal
}

// livingScan looks for a date before cutoffYear, remembering whether any date
// could be placed at all.
type livingScan struct {
	cutoffYear int
	dated      bool
}

// individual reports the tag and date of the first of ind's occurred events
// or attributes dated before the cutoff, and whether there is one.
func (s *livingScan) individual(ind *Individual) (tag, date string, ok bool) {
	if tag, date, ok := s.events(ind.OccurredEvents()); ok {
		return tag, date, true
	}
	for _, attr := range ind.Attributes {
		if attr != nil && s.old(attr.ParsedDate) {
			return string(attr.Type), attr.Date, true
		}
	}
	return "", "", false
}

// events reports the tag and date of the first event dated before the
// cutoff, and whether there is one.
func (s *livingScan) events(events []*Event) (tag, date string, ok bool) {
	for _, event := range events {
		if s.old(event.ParsedDate) {
			return string(event.Type), event.Date, true
		}
	}
	return "", "", false
}

// old reports whether the latest year d can denote is before the cutoff.
func (s *livingScan) old(d *Date) bool {
	_, latest, ok := d.Bounds()
	if !ok {
		return false
	}
	s.dated = true
	if latest == math.MaxInt {
		return false
	}
	year, _, _ := JDNToGregorian(latest)
	return year < s.cutoffYear
}
