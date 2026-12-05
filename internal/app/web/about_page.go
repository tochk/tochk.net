package web

import (
	"net/http"

	"github.com/pkg/errors"

	"tochkru-golang/internal/app/templates"
)

func (web *Web) AboutPageHandler(_ http.ResponseWriter, _ *http.Request) (string, error) {
	topTags, err := web.s.GetTopTags()
	if err != nil {
		return "", errors.Wrap(err, "web.ProjectsPageHandler")
	}
	return templates.AboutPage(topTags), nil
}
