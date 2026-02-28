package api

import (
	"github.com/gorilla/mux"
	"github.com/rainbowmga/timetravel/service"
)

type API struct {
	records service.VersionedRecordService
}

func NewAPI(records service.VersionedRecordService) *API {
	return &API{records: records}
}

// generates all api routes
func (a *API) CreateRoutes(routes *mux.Router) {
	routes.Path("/records/{id}").HandlerFunc(a.GetRecords).Methods("GET")
	routes.Path("/records/{id}").HandlerFunc(a.PostRecords).Methods("POST")
}

// generates all v2 api routes
func (a *API) CreateRoutesV2(routes *mux.Router) {
	routes.Path("/records/{id}").HandlerFunc(a.GetRecordsV2).Methods("GET")
	routes.Path("/records/{id}").HandlerFunc(a.PostRecords).Methods("POST")
	routes.Path("/records/{id}/versions").HandlerFunc(a.GetRecordVersionsV2).Methods("GET")
}