package kit

import _ "embed"

// ApplicationCardWorkflow is the canonical GitHub Actions workflow installed
// by Kit from the same file it uses in its own repository.
//
//go:embed .github/workflows/readme-application-card.yml
var ApplicationCardWorkflow string
