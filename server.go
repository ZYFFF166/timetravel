package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	apipkg "github.com/rainbowmga/timetravel/api"
	"github.com/rainbowmga/timetravel/service"
)

// logError logs all non-nil errors
func logError(err error) {
	if err != nil {
		log.Printf("error: %v", err)
	}
}

func main() {
	router := mux.NewRouter()

	// service := service.NewInMemoryRecordService()
	// api := api.NewAPI(&service)
	/******/
	recordService, err := service.NewSQLiteRecordService("timetravel.db")
	if err != nil {
		log.Fatalf("failed to init sqlite record service: %v", err)
	}
	defer func() {
		if err := recordService.Close(); err != nil {
			log.Printf("close db error: %v", err)
		}
	}()

	// apiHandler := api.NewAPI(recordService)
	// /******/
	// apiRoute := router.PathPrefix("/api/v1").Subrouter()
	// apiRoute.Path("/health").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	err := json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	// 	logError(err)
	// })
	// //api.CreateRoutes(apiRoute)
	// apiHandler.CreateRoutes(apiRoute)

	apiHandler := apipkg.NewAPI(recordService)

	apiRouteV1 := router.PathPrefix("/api/v1").Subrouter()
	apiRouteV1.Path("/health").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := json.NewEncoder(w).Encode(map[string]bool{"ok": true})
		logError(err)
	})
	apiHandler.CreateRoutes(apiRouteV1)

	apiRouteV2 := router.PathPrefix("/api/v2").Subrouter()
	apiHandler.CreateRoutesV2(apiRouteV2)

	address := "127.0.0.1:8000"
	srv := &http.Server{
		Handler:      router,
		Addr:         address,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Printf("listening on %s", address)
	log.Fatal(srv.ListenAndServe())
}
