package classify

import (
	"context"
	"regexp"
	"strings"

	"github.com/dharundds/jobtrack/internal/store"
	"github.com/rs/zerolog"
)

// Phrases that only a rejection uses. Deliberately narrower than the seeded
// rules, which match "unfortunately" and would hit many acknowledgements.
var clearRejectionRe = regexp.MustCompile(`(?i)((will not|won't) be (moving forward|proceeding)|not (to )?(be )?(mov(e|ing)|proceed(ing)?) (forward|further|with your)|not to (move|proceed)|regret to inform|(mov(e|ing)|proceed(ing)?) (forward )?with (an)?other (candidate|applicant)|pursue (an)?other (candidate|applicant)|decided to pursue other|(identified|selected|chosen) another candidate|(you have|you were|you are|you've) not been selected|no longer (being )?(under )?consider(ation|ed|ing)|position has (now )?been filled|proceed with others\b|received other applicants|we('ve| have) decided that,? while)`)

var sentenceSplitRe = regexp.MustCompile(`[.!?\n]+`)

var conditionalRe = regexp.MustCompile(`(?i)\bif\b`)

// IsClearRejection reports whether the text states a rejection outright, ignoring
// conditional sentences such as "if you are not selected to move forward".
func IsClearRejection(text string) bool {
	text = strings.ReplaceAll(text, "’", "'")
	for _, sentence := range sentenceSplitRe.Split(text, -1) {
		if clearRejectionRe.MatchString(sentence) && !conditionalRe.MatchString(sentence) {
			return true
		}
	}
	return false
}

// BodyFetcher returns the plain text of one mailbox message.
type BodyFetcher func(ctx context.Context, gmailID string) (string, error)

// BackfillBodies re-reads messages stored without text and records any rejection
// that the classifier could not see. It never moves messages between
// applications and leaves manually set statuses alone.
func BackfillBodies(ctx context.Context, st *store.Store, fetch BodyFetcher, accountEmail string, log zerolog.Logger) (filled, rejected, failed int, err error) {
	missing, err := st.ListMessagesMissingBody(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	for _, m := range missing {
		body, ferr := fetch(ctx, m.GmailID)
		if ferr != nil {
			if ctx.Err() != nil {
				return filled, rejected, failed, ctx.Err()
			}
			log.Debug().Err(ferr).Int64("message_id", m.ID).Msg("backfill body")
			failed++
			continue
		}
		if body == "" {
			continue
		}
		if err := st.SetMessageBody(ctx, m.ID, body); err != nil {
			return filled, rejected, failed, err
		}
		filled++

		row, err := st.GetMessage(ctx, m.ID)
		if err != nil {
			return filled, rejected, failed, err
		}
		if !IsClearRejection(row.Subject + "\n" + row.BodyExcerpt) {
			continue
		}
		// Job alerts and social mail are filtered out by the usual refinement.
		if RefineResult(emailInputFromMessage(*row, accountEmail), Result{EventType: EventRejected}).EventType != EventRejected {
			continue
		}
		appID, err := st.MarkMessageRejected(ctx, m.ID)
		if err != nil {
			return filled, rejected, failed, err
		}
		if appID == 0 {
			continue
		}
		rejected++
		if err := RecomputeApplicationStatusFromEvents(ctx, st, appID); err != nil {
			return filled, rejected, failed, err
		}
	}
	return filled, rejected, failed, nil
}
