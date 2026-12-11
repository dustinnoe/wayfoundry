package source

import (
	"io/fs"

	"github.com/dustinnoe/wayfoundry/wayfoundry-ui/testdata"
)

// DemoSource serves the embedded canonical issue-triage fixture bundle so
// WayFoundry-UI can launch and inspect a multi-graph run with zero external files.
type DemoSource struct{}

// NewDemoSource constructs a DemoSource backed by the embedded issue-triage bundle.
func NewDemoSource() *DemoSource {
	return &DemoSource{}
}

func (d *DemoSource) Info() Info {
	runs, _ := d.ListRuns()
	return Info{
		Mode:            "demo",
		Name:            "issue-triage (embedded demo)",
		ContractVersion: ContractVersion,
		HasFailure:      true,
		Runs:            runs,
	}
}

func (d *DemoSource) Manifest() ([]byte, error) {
	return fs.ReadFile(testdata.IssueTriage, "issue-triage/manifest.json")
}

func (d *DemoSource) ListRuns() ([]RunSummary, error) {
	data, err := fs.ReadFile(testdata.IssueTriage, "issue-triage/run-projection.json")
	if err != nil {
		return nil, err
	}
	return summaryFromProjectionBytes(data), nil
}

func (d *DemoSource) Events(_ string) ([]byte, error) {
	return fs.ReadFile(testdata.IssueTriage, "issue-triage/events.json")
}

func (d *DemoSource) RunProjection(_ string) ([]byte, error) {
	return fs.ReadFile(testdata.IssueTriage, "issue-triage/run-projection.json")
}

func (d *DemoSource) Approvals(_ string) ([]byte, error) {
	return fs.ReadFile(testdata.IssueTriage, "issue-triage/approvals.json")
}

func (d *DemoSource) Operations(_ string) ([]byte, error) {
	return fs.ReadFile(testdata.IssueTriage, "issue-triage/operations.json")
}

func (d *DemoSource) ToolOutcomes(_ string) ([]byte, error) {
	return fs.ReadFile(testdata.IssueTriage, "issue-triage/tool-outcomes.json")
}

func (d *DemoSource) Failure() ([]byte, bool, error) {
	data, err := fs.ReadFile(testdata.IssueTriage, "issue-triage/failure.json")
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (d *DemoSource) Close() error { return nil }
