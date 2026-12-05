package web

import (
	"net/http"

	"github.com/pkg/errors"

	"tochkru-golang/internal/app/templates"
)

func (web *Web) IndexPageHandler(_ http.ResponseWriter, _ *http.Request) (string, error) {
	tags, err := web.s.GetTagsMap()
	if err != nil {
		return "", errors.Wrap(err, "web.IndexPageHandler")
	}
	teamMembers, err := web.s.GetTeamMembersMap()
	if err != nil {
		return "", errors.Wrap(err, "web.IndexPageHandler")
	}
	projects, err := web.s.GetProjectsByLanguage(LanguageRu)
	if err != nil {
		return "", errors.Wrap(err, "web.IndexPageHandler")
	}
	topTags, err := web.s.GetTopTags()
	if err != nil {
		return "", errors.Wrap(err, "web.IndexPageHandler")
	}
	articles, err := web.s.GetArticlesByLanguage(LanguageRu)
	if err != nil {
		return "", errors.Wrap(err, "web.IndexPageHandler")
	}
	return templates.IndexPage(projects, articles, tags, teamMembers, topTags), nil
}
