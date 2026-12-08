// Package create implements governed issue creation.
package create

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/dustinnoe/wayfoundry/wayfoundry"
	"github.com/dustinnoe/wayfoundry/wayfoundry/tool"
)

// Creates at most one issue in the normalized repository scope for a stable request ID.
var Tool = tool.Write[Input, Output](
	Run,
	tool.Scope("issues:{repository}"),
	tool.Idempotency(func(in Input) string {
		return in.Repository + ":" + in.RequestID
	}),
)

// Run produces a deterministic issue ID and URL for the approved issue request.
func Run(_ tool.Context, in Input) tool.Outcome[Output] {
	sum := sha256.Sum256([]byte(in.Repository + ":" + in.RequestID))
	shortID := hex.EncodeToString(sum[:4])
	issueID := "ISSUE-" + shortID
	return tool.OK(Output{
		IssueID: issueID,
		URL:     wayfoundry.URI(fmt.Sprintf("https://issues.example.invalid/%s/issues/%s", in.Repository, issueID)),
		Created: true,
	})
}
