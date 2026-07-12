package server

import (
	"net/http"

	"github.com/gorilla/mux"
)

const DATEFORMAT = "20060102"

var (
	webDir = "./web"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/api/nextdate").Methods("GET").HandlerFunc(s.httpHandlers.HandleNextDate)
	router.Path("/api/task").Methods("POST").HandlerFunc(s.httpHandlers.HandleCreateTask)
	router.Path("/api/tasks").Methods("GET").HandlerFunc(s.httpHandlers.HandlerGetTasks)
	router.Path("/api/task").Methods("GET").HandlerFunc(s.httpHandlers.HandlerGetTaskInfo)
	router.Path("/api/task").Methods("PUT").HandlerFunc(s.httpHandlers.HandlerEditTask)
	router.Path("/api/task/done").Methods("POST").HandlerFunc(s.httpHandlers.HandleTaskDone)
	router.Path("/api/task").Methods("DELETE").HandlerFunc(s.httpHandlers.HandleDeleteTask)

	router.PathPrefix("/").Handler(http.FileServer(http.Dir(webDir)))

	return http.ListenAndServe(":7540", router)
}
