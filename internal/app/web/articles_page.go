package web

import (
	"net/http"

	"github.com/pkg/errors"

	"tochkru-golang/internal/app/templates"
)

func (web *Web) ArticlesPageHandler(_ http.ResponseWriter, _ *http.Request) (string, error) {
	tags, err := web.s.GetTagsMap()
	if err != nil {
		return "", errors.Wrap(err, "web.ArticlesPageHandler")
	}
	teamMembers, err := web.s.GetTeamMembersMap()
	if err != nil {
		return "", errors.Wrap(err, "web.ArticlesPageHandler")
	}
	topTags, err := web.s.GetTopTags()
	if err != nil {
		return "", errors.Wrap(err, "web.ArticlesPageHandler")
	}
	articles, err := web.s.GetArticlesByLanguage(LanguageRu)
	if err != nil {
		return "", errors.Wrap(err, "web.ArticlesPageHandler")
	}
	return templates.ArticlesPage(articles, tags, teamMembers, topTags), nil
}
