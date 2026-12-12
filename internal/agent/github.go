package agent

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// The GitHub widgets: one GraphQL query (cost 1 of the 5000 points an hour) and the unread notifications, every
// two minutes, with the gh CLI already signed in on this computer. Nothing is written to GitHub.
const ghQuery = `query {
  viewer { login }
  rev: search(query: "is:open is:pr review-requested:@me archived:false sort:updated-desc", type: ISSUE, first: 40) { issueCount nodes { ... on PullRequest { number title url isDraft updatedAt repository { nameWithOwner } author { login } } } }
  mine: search(query: "is:open is:pr author:@me archived:false sort:updated-desc", type: ISSUE, first: 40) { issueCount nodes { ... on PullRequest { number title url isDraft updatedAt reviewDecision repository { nameWithOwner } commits(last: 1) { nodes { commit { statusCheckRollup { state } } } } } } }
  iss: search(query: "is:open is:issue assignee:@me archived:false sort:updated-desc", type: ISSUE, first: 40) { issueCount nodes { ... on Issue { number title url updatedAt repository { nameWithOwner } labels(first: 3) { nodes { name } } } } }
}`

type ghNode struct {
	Number         int       `json:"number"`
	Title          string    `json:"title"`
	URL            string    `json:"url"`
	IsDraft        bool      `json:"isDraft"`
	UpdatedAt      time.Time `json:"updatedAt"`
	ReviewDecision string    `json:"reviewDecision"`
	Repository     struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"repository"`
	Author *struct {
		Login string `json:"login"`
	} `json:"author"`
	Commits struct {
		Nodes []struct {
			Commit struct {
				StatusCheckRollup *struct {
					State string `json:"state"`
				} `json:"statusCheckRollup"`
			} `json:"commit"`
		} `json:"nodes"`
	} `json:"commits"`
	Labels struct {
		Nodes []struct {
			Name string `json:"name"`
		} `json:"nodes"`
	} `json:"labels"`
}

type ghSearch struct {
	IssueCount int      `json:"issueCount"`
	Nodes      []ghNode `json:"nodes"`
}

func (a *Agent) githubLoop(ctx context.Context) {
	for {
		if a.cfg.GitHub {
			g := readGitHub(ctx)
			a.mu.Lock()
			a.github = g
			a.mu.Unlock()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Minute):
		}
	}
}

func readGitHub(ctx context.Context) *model.GitHub {
	g := &model.GitHub{At: time.Now().UnixMilli(), Reviews: []model.GHItem{}, Mine: []model.GHItem{}, Issues: []model.GHItem{}, Notifs: []model.GHItem{}}
	bin, err := exec.LookPath("gh")
	if err != nil {
		g.Err = "o gh não está instalado neste computador"
		return g
	}
	cctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "api", "graphql", "-f", "query="+ghQuery).Output()
	if err != nil {
		g.Err = "o gh não conseguiu ler o GitHub (rode gh auth status neste computador)"
		return g
	}
	var res struct {
		Data struct {
			Viewer struct {
				Login string `json:"login"`
			} `json:"viewer"`
			Rev, Mine, Iss ghSearch
		} `json:"data"`
	}
	if json.Unmarshal(out, &res) != nil {
		g.Err = "resposta inesperada do GitHub"
		return g
	}
	d := res.Data
	g.Login = d.Viewer.Login
	g.ReviewsN, g.MineN, g.IssuesN = d.Rev.IssueCount, d.Mine.IssueCount, d.Iss.IssueCount
	for _, n := range d.Rev.Nodes {
		if it, ok := ghItem(n); ok {
			if n.Author != nil {
				it.Author = n.Author.Login
			}
			g.Reviews = append(g.Reviews, it)
		}
	}
	for _, n := range d.Mine.Nodes {
		if it, ok := ghItem(n); ok {
			if len(n.Commits.Nodes) > 0 && n.Commits.Nodes[0].Commit.StatusCheckRollup != nil {
				it.CI = map[string]string{"SUCCESS": "success", "FAILURE": "failure", "ERROR": "failure", "PENDING": "pending", "EXPECTED": "pending"}[n.Commits.Nodes[0].Commit.StatusCheckRollup.State]
			}
			it.Review = map[string]string{"APPROVED": "approved", "CHANGES_REQUESTED": "changes", "REVIEW_REQUIRED": "required"}[n.ReviewDecision]
			g.Mine = append(g.Mine, it)
		}
	}
	for _, n := range d.Iss.Nodes {
		if it, ok := ghItem(n); ok {
			for _, l := range n.Labels.Nodes {
				it.Labels = append(it.Labels, clip(l.Name, 30))
			}
			g.Issues = append(g.Issues, it)
		}
	}
	g.Notifs, g.NotifsN = ghNotifications(cctx, bin)
	return g
}

func ghItem(n ghNode) (model.GHItem, bool) {
	if !strings.HasPrefix(n.URL, "https://github.com/") || n.Repository.NameWithOwner == "" {
		return model.GHItem{}, false
	}
	return model.GHItem{Repo: n.Repository.NameWithOwner, Number: n.Number, Title: clip(n.Title, 200), URL: n.URL, Draft: n.IsDraft, Updated: n.UpdatedAt.UnixMilli()}, true
}

func ghNotifications(ctx context.Context, bin string) ([]model.GHItem, int) {
	out, err := exec.CommandContext(ctx, bin, "api", "notifications?per_page=50").Output()
	if err != nil {
		return []model.GHItem{}, 0
	}
	var ns []struct {
		Reason    string    `json:"reason"`
		UpdatedAt time.Time `json:"updated_at"`
		Subject   struct {
			Title string `json:"title"`
			URL   string `json:"url"`
			Type  string `json:"type"`
		} `json:"subject"`
		Repository struct {
			FullName string `json:"full_name"`
			HTMLURL  string `json:"html_url"`
		} `json:"repository"`
	}
	if json.Unmarshal(out, &ns) != nil {
		return []model.GHItem{}, 0
	}
	items := []model.GHItem{}
	for i, n := range ns {
		if i >= 40 {
			break
		}
		items = append(items, model.GHItem{Repo: n.Repository.FullName, Title: clip(n.Subject.Title, 200), URL: htmlURL(n.Subject.URL, n.Repository.HTMLURL),
			Kind: n.Subject.Type, Reason: n.Reason, Updated: n.UpdatedAt.UnixMilli()})
	}
	return items, len(ns)
}

// htmlURL turns an API address (api.github.com/repos/o/r/pulls/1) into the page (github.com/o/r/pull/1).
func htmlURL(api, repo string) string {
	u := strings.Replace(api, "https://api.github.com/repos/", "https://github.com/", 1)
	u = strings.Replace(u, "/pulls/", "/pull/", 1)
	if strings.HasPrefix(u, "https://github.com/") && !strings.Contains(u, "/commits/") && !strings.Contains(u, "/releases/") {
		return u
	}
	if strings.HasPrefix(repo, "https://github.com/") {
		return repo
	}
	return "https://github.com/notifications"
}
