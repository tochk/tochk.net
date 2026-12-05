package web

import (
	"net/http"

	"github.com/pkg/errors"

	"tochkru-golang/internal/app/templates"
)

func (web *Web) TeamPageHandler(_ http.ResponseWriter, _ *http.Request) (string, error) {
	topTags, err := web.s.GetTopTags()
	if err != nil {
		return "", errors.Wrap(err, "web.ProjectsPageHandler")
	}

	teamMembers, err := web.s.GetTeamMembers()
	if err != nil {
		return "", errors.Wrap(err, "web.ProjectsPageHandler")
	}

	return templates.TeamPage(teamMembers, topTags), nil
}
