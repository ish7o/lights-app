package api

import (
	"encoding/json"
	"net/http"
	"time"

	"lights-app/internal/mqtt"
	"lights-app/internal/switches"

	"github.com/google/uuid"
)

type Router struct {
	service *switches.Service
	mqtt    *mqtt.Client
}

func NewRouter() http.Handler {
	r := &Router{
		service: switches.NewService(),
		mqtt:    mqtt.NewClient("tcp://localhost:1883"),
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", r.healthHandler)
	mux.HandleFunc("/switches", r.switchesHandler)

	return mux
}

func (r *Router) healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (r *Router) switchesHandler(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodPost:
		r.createSwitch(w, req)
	case http.MethodGet:
		r.listSwitches(w)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

type createSwitchRequest struct {
	Name string `json:"name"`
}

func (r *Router) createSwitch(w http.ResponseWriter, req *http.Request) {
	var body createSwitchRequest
	err := json.NewDecoder(req.Body).Decode(&body)
	if err != nil || body.Name == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	id := uuid.New().String()

	r.mqtt.PublishRegister(id, body.Name)

	ackID, ok := r.mqtt.WaitForAck(3 * time.Second)
	if !ok || ackID != id {
		http.Error(w, "device did not confirm registration", http.StatusGatewayTimeout)
		return
	}

	sw := r.service.CreateWithID(id, body.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sw)
}

func (r *Router) listSwitches(w http.ResponseWriter) {
	switches := r.service.GetAll()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(switches)
}
