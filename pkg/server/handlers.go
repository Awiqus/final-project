package server

import (
	"encoding/json"
	"errors"
	"final-project/pkg/db"
	"final-project/pkg/service"
	"net/http"
	"strconv"
	"time"
)

type TaskResp struct {
	Tasks []*db.Task `json:"tasks"`
	Task  *db.Task   `json:"task"`
}

type HTTPHandlers struct{}

func NewHTTPHandlers() *HTTPHandlers {
	return &HTTPHandlers{}
}

func (h *HTTPHandlers) HandleNextDate(w http.ResponseWriter, r *http.Request) {
	dateStr := r.URL.Query().Get("date")
	nowStr := r.URL.Query().Get("now")
	repeatRule := r.URL.Query().Get("repeat")

	now := time.Now()
	if nowStr != "" {
		timeNowParsed, err := time.Parse(DATEFORMAT, nowStr)
		if err != nil {
			http.Error(w, `{"error":"incorrect 'now' format, expected `+DATEFORMAT+`"}`, http.StatusBadRequest)
			return
		}
		now = timeNowParsed
	}

	if dateStr == "" {
		http.Error(w, `{"error":"'date' parameter is required"}`, http.StatusBadRequest)
		return
	}

	if repeatRule == "" {
		http.Error(w, `{"error":"'repeat' parameter is required"}`, http.StatusBadRequest)
		return
	}

	nextDate, err := service.NextDate(now, dateStr, repeatRule)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrorFormatOfDstartIsIncorrect) ||
			errors.Is(err, service.ErrorRepetitionRuleIsIncorrect) ||
			errors.Is(err, service.ErrorRuleForRepetitionIsEmpty) {
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}

	w.Write([]byte(nextDate))
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

func checkDate(task *db.Task) error {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if task.Date == "" {
		task.Date = today.Format(DATEFORMAT)
	}

	t, err := time.Parse(DATEFORMAT, task.Date)
	if err != nil {
		return errors.New("the date format is incorrect, expected: 20060102")
	}

	var nextDate string
	if task.Repeat != "" {
		nextDate, err = service.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if today.After(t) {
		if task.Repeat == "" {
			task.Date = today.Format(DATEFORMAT)
		} else {
			task.Date = nextDate
		}
	}

	return nil
}

func (h *HTTPHandlers) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "error decoding JSON: " + err.Error()})
		return
	}

	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title could not be empty"})
		return
	}

	if err := checkDate(&task); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, service.ErrorFormatOfDstartIsIncorrect) ||
			errors.Is(err, service.ErrorRepetitionRuleIsIncorrect) ||
			errors.Is(err, service.ErrorRuleForRepetitionIsEmpty) {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error while saving the task: " + err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"id": strconv.FormatInt(id, 10)})
}

func (h *HTTPHandlers) HandlerGetTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, TaskResp{
		Tasks: tasks,
	})
}

func (h *HTTPHandlers) HandlerGetTaskInfo(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is missing from the request"})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "задача не найдена" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *HTTPHandlers) HandlerEditTask(w http.ResponseWriter, r *http.Request) {
	var updateTask db.Task
	if err := json.NewDecoder(r.Body).Decode(&updateTask); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if updateTask.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is missing from the request"})
		return
	}
	if updateTask.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title cannot be empty"})
		return
	}

	if err := checkDate(&updateTask); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateTask(&updateTask); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}

func (h *HTTPHandlers) HandleTaskDone(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is missing from the request"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if task.Repeat == "" {
		err := db.DeleteTask(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	} else {
		date, err := service.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		err = db.UpdateDate(date, id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func (h *HTTPHandlers) HandleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is missing from the request"})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}
