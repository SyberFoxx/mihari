package hub

import (
	"testing"

	"github.com/SyberFoxx/mihari/internal/gitx"
)

func TestMissingLocallyIsThePoint(t *testing.T) {
	remote := []gitx.RemoteBranch{
		{Name: "main"}, {Name: "feat/a"}, {Name: "feat/b"},
	}
	local := []string{"main", "feat/a"}

	only := missingLocally(remote, local)
	if len(only) != 1 || only[0].Name != "feat/b" {
		t.Fatalf("only = %+v, want feat/b", only)
	}

	if got := missingLocally(remote, nil); len(got) != 3 {
		t.Errorf("with no local branches everything is missing, got %d", len(got))
	}
}

func TestParsePRsReadsWhatGitHubReturns(t *testing.T) {
	data := []byte(`[
		{"number":42,"title":"feat: the panel","headRefName":"feat/panel","isDraft":false},
		{"number":7,"title":"wip","headRefName":"wip/branch","isDraft":true}
	]`)

	prs, err := parsePRs(data)
	if err != nil {
		t.Fatalf("parsePRs: %v", err)
	}
	if len(prs) != 2 {
		t.Fatalf("got %d pull requests, want 2", len(prs))
	}
	if prs[0].Number != 42 || prs[0].Head != "feat/panel" || prs[0].Draft {
		t.Errorf("first PR wrong: %+v", prs[0])
	}
	if !prs[1].Draft {
		t.Errorf("the second PR is a draft: %+v", prs[1])
	}
}

func TestParsePRsSurvivesAnEmptyAnswer(t *testing.T) {
	prs, err := parsePRs([]byte("[]"))
	if err != nil || len(prs) != 0 {
		t.Errorf("prs=%v err=%v", prs, err)
	}
}
