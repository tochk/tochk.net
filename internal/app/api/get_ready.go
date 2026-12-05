package api

import (
	"encoding/json"
	"net/http"

	log "github.com/sirupsen/logrus"
)

type GetReadyResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func (a *API) GetReadyHandler(w http.ResponseWriter, _ *http.Request) {
	if err := a.s.Ready(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Error("error on /ready: ", err)
		data, err := json.Marshal(GetReadyResponse{
			Status:  "error",
			Service: "tochknet",
		})
		if err != nil {
			log.Error("can't unmarshal json: ", err)
		}
		_, _ = w.Write(data)
		return
	}

	data, err := json.Marshal(GetReadyResponse{
		Status:  "ok",
		Service: "tochknet",
	})
	if err != nil {
		log.Error("can't unmarshal json: ", err)
	}

	_, _ = w.Write(data)
}
