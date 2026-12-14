package authorityplane_test

import (
	"testing"

	"capsule.local/capsule/internal/execution/authorityplane"
	"capsule.local/capsule/internal/execution/brokerapproval"
)

func TestOfflinePreview(t *testing.T) {
	supervisor, records := authorityplane.PreviewRecords(t)
	trusted := brokerapproval.TrustedSupervisorContext(supervisor)
	const now = 1_785_456_000 // public fixture time, not host time
	expected := []string{`export default function (value) { return value; }\n`, `export default function (value) { return 1 \x3c 2; }\n`}
	for i, r := range records {
		view, err := brokerapproval.BuildProjection(r.ID, r, trusted, now)
		if err != nil {
			t.Fatal(err)
		}
		if view.Source.EscapedExactContent != expected[i] || view.InlineJSON.ContentBytesShown || view.Interaction.InstalledUIEvidence || len(view.Warnings) == 0 || view.Limits.WallTimeMS != 5000 || view.RegistrationSequence != uint64(i+1) {
			t.Fatal("incorrect Broker projection")
		}
		if _, err := brokerapproval.BuildProjection(records[1-i].ID, r, trusted, now); err == nil {
			t.Fatal("accepted crossed locator")
		}
		t.Logf("SIMULATED REVIEW ONLY · %s · registration %s\nplan %s\n%s\ninput %d bytes (hidden), digest %s\nwall %d ms, output %d bytes", view.Source.Entrypoint, view.RegistrationIDHex, view.PlanDigestHex, view.Source.EscapedExactContent, view.InlineJSON.ByteLength, view.InlineJSON.DigestHex, view.Limits.WallTimeMS, view.Limits.OutputMaxJSONBytes)
		for _, warning := range view.Warnings {
			t.Log(warning)
		}
	}
	t.Log("Crossed locators refused. No approval, execution or receipt.")
}
