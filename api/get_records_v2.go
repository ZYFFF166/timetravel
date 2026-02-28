package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (a *API) GetRecordsV2(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := mux.Vars(r)["id"]

	idNumber, err := strconv.Atoi(id)
	if err != nil || idNumber <= 0 {
		err := writeError(w, "invalid id; id must be a positive number", http.StatusBadRequest)
		logError(err)
		return
	}

	versionStr := r.URL.Query().Get("version")
	if versionStr == "" {
		record, err := a.records.GetRecord(ctx, idNumber)
		if err != nil {
			err := writeError(w, fmt.Sprintf("record of id %v does not exist", idNumber), http.StatusBadRequest)
			logError(err)
			return
		}
		err = writeJSON(w, record, http.StatusOK)
		logError(err)
		return
	}

	version, err := strconv.Atoi(versionStr)
	if err != nil || version <= 0 {
		err := writeError(w, "invalid version; version must be a positive number", http.StatusBadRequest)
		logError(err)
		return
	}

	record, err := a.records.GetRecordVersion(ctx, idNumber, version)
	if err != nil {
		err := writeError(w, fmt.Sprintf("record of id %v with version %v does not exist", idNumber, version), http.StatusBadRequest)
		logError(err)
		return
	}

	err = writeJSON(w, record, http.StatusOK)
	logError(err)
}

func (a *API) GetRecordVersionsV2(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := mux.Vars(r)["id"]

	idNumber, err := strconv.Atoi(id)
	if err != nil || idNumber <= 0 {
		err := writeError(w, "invalid id; id must be a positive number", http.StatusBadRequest)
		logError(err)
		return
	}

	versions, err := a.records.ListRecordVersions(ctx, idNumber)
	if err != nil {
		err := writeError(w, "could not retrieve record versions", http.StatusInternalServerError)
		logError(err)
		return
	}

	err = writeJSON(w, map[string]interface{}{
		"id":       idNumber,
		"versions": versions,
	}, http.StatusOK)
	logError(err)
}