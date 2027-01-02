package cli

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/jamesonstone/kit/v3/internal/projectprofile"
	"github.com/spf13/cobra"
)

func TestProfileRulesSelectorUsesFreshContentAfterPrompt(t *testing.T) {
	profile := newCommandProfileFixture(t, projectprofile.External)
	resetRulesFlags(t)
	rulePath := rulesetPath(profile.ArtifactRoot, "profile-test")
	const localUpdate = "Local change made during the prompt."

	cmd := &cobra.Command{}
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetIn(&rulesSelectorUpdateReader{
		Reader: strings.NewReader("1\n"),
		update: func() {
			release, err := lockProfileArtifactMutation(context.Background(), profile)
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			before := readFile(t, rulePath)
			writeFile(t, rulePath, before+"\n"+localUpdate+"\n")
		},
	})
	if err := runRulesAdd(cmd, nil); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, rulePath)
	if !strings.Contains(got, localUpdate) || !strings.Contains(got, "status: optional") {
		t.Fatalf("selector should preserve fresh content and apply the chosen status:\n%s", got)
	}
}

type rulesSelectorUpdateReader struct {
	io.Reader
	update func()
}

func (r *rulesSelectorUpdateReader) Read(p []byte) (int, error) {
	if r.update != nil {
		r.update()
		r.update = nil
	}
	return r.Reader.Read(p)
}
