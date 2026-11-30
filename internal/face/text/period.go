package text

import (
	"time"

	"github.com/vrppaul/paranin/internal/document"
)

// Days are written in digits, as ISO 8601 writes them, as months are (document.MonthLayout), so no language's month
// names are needed.
const dayLayout = time.DateOnly

// versionText writes the day the version read came out, or the site's word for a draft; blank on a page with no
// version.
func versionText(head document.Head) string {
	switch version := versionOf(head).(type) {
	case document.VersionOut:
		return dayText(version.Day)
	case document.VersionOlder:
		return dayText(version.Day)
	case document.VersionDraft:
		return version.Word
	}
	return ""
}

// versionNote is the note under the version's day, which each face writes with its own link: for an older version, a
// link to the newer one; for a translation older than its original, a link to the original; else none.
func versionNote(head document.Head) []document.Span {
	switch version := versionOf(head).(type) {
	case document.VersionOlder:
		return version.NewerSpans(dayText(version.Newer.Day))
	case document.VersionOut:
		if version.Outdated != nil {
			return version.Outdated.Spans()
		}
	case document.VersionDraft:
	}
	return nil
}

// versionOf returns a post's version, and nil on any other page.
func versionOf(head document.Head) document.Version {
	if post, isPost := head.Kind.(document.HeadPost); isPost {
		return post.Version
	}
	return nil
}

// dayText writes the day of a moment, in its own zone; blank for the zero time.
func dayText(moment time.Time) string {
	if moment.IsZero() {
		return ""
	}
	return moment.Format(dayLayout)
}

// periodText writes a period's start and end; each face escapes the result as its format needs.
func periodText(period document.Period) string {
	return monthText(period.Start) + rangeDash + monthText(period.End)
}

func monthText(month document.Month) string {
	switch typed := month.(type) {
	case document.KnownMonth:
		return typed.Start.Format(document.MonthLayout)
	case document.CurrentMonth:
		return typed.Text
	}
	return ""
}
