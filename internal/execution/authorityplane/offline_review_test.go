package authorityplane_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"

	"capsule.local/capsule/internal/execution/authorityplane"
	"capsule.local/capsule/internal/execution/brokerapproval"
)

// TestOfflineReviewBundle emits only complete, ineligible public projections.
// The offline builder checks the test exit and pins the pair before rendering.
func TestOfflineReviewBundle(t *testing.T) {
	supervisor, records := authorityplane.PreviewRecords(t)
	trusted := brokerapproval.TrustedSupervisorContext(supervisor)
	const now = 1_785_456_000
	var views []brokerapproval.Projection
	for i, r := range records {
		view, err := brokerapproval.BuildProjection(r.ID, r, trusted, now)
		if err != nil {
			t.Fatal(err)
		}
		if view.ApprovalEligible || view.InlineJSON.ContentBytesShown || view.Interaction.InstalledUIEvidence {
			t.Fatal("unexpected approval or content")
		}
		if _, err := brokerapproval.BuildProjection(records[1-i].ID, r, trusted, now); err == nil {
			t.Fatal("accepted crossed locator")
		}
		views = append(views, view)
	}
	data, err := json.Marshal(views)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("OFFLINE_REVIEW_V1", base64.StdEncoding.EncodeToString(data))
}
