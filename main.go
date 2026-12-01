package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type Server struct {
	Port int

	mu    sync.Mutex //мьютекс для защиты данных
	count int        //счетчик
}

type StatusResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type MetricRequest struct {
	DeviceId string `json:"device_id"`
	Message  string `json:"message"`
}

type ErrorObject struct {
	Code    int    `json:"code"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

// middlewaer-handler проверка на get-запрос
func onlyGet(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			sendJsonError(w, "Only GET method is allowed", http.StatusMethodNotAllowed)
			//http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		next.ServeHTTP(w, r) //вызываю следующегго обработчика

	})
}

// Вспомогательная функция для ошибок
func sendJsonError(w http.ResponseWriter, errMsg string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	//принимает числом ошибку и передает в будущем в http.StatusText()
	w.WriteHeader(statusCode)

	dataErrors := ErrorObject{
		Code: statusCode,
		//примет ошибку из WriteHeader() и вернет текстом ошибку
		Error:   http.StatusText(statusCode),
		Message: errMsg,
	}
	json.NewEncoder(w).Encode(dataErrors)
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]any{
		"status": "pong",
	})
}

func forHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	data := StatusResponse{
		Status:  "active",
		Message: "The server has started successfully and is accepting requests",
	}

	json.NewEncoder(w).Encode(data)
}

func (s *Server) apiMetricHandler(w http.ResponseWriter, r *http.Request) {
	//проверка, если придет get-запрос на api/metric
	if r.Method != http.MethodPost {
		sendJsonError(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		//http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		//StatusMethodNotAllowed - 405 Method Not Allowed
		return
	}

	var incomingData MetricRequest

	err := json.NewDecoder(r.Body).Decode(&incomingData)
	if err != nil {
		sendJsonError(w, err.Error(), http.StatusBadRequest)
		//http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	//проверка device_id на пустые поля и количество символов
	if incomingData.DeviceId == "" || len(incomingData.DeviceId) < 3 {
		sendJsonError(w, "device_id must be at least 3 characters long", http.StatusBadRequest)
		//http.Error(w, "device_id must be at least 3 characters long", http.StatusBadRequest)
		//StatusBadRequest - 400 Bad Request
		return
	}

	if incomingData.Message == "" {
		sendJsonError(w, "message cannot be empty", http.StatusBadRequest)
		//http.Error(w, "message cannot be empty", http.StatusBadRequest)
		return
	}

	fmt.Printf("Получен POST-запрос!\nID устройства: %s;\nСообщение: %s\n", incomingData.DeviceId, incomingData.Message)

	//лочим мьютексом
	s.mu.Lock()
	s.count++     //производим безопасный инкремент
	s.mu.Unlock() //разблокируем

	w.Header().Set("Content-Type", "application/json")

	//тут не создавал отдельную струкрутуру как data, попробовал так
	json.NewEncoder(w).Encode(map[string]any{
		"status": "success",
		"info":   "Data successfully received by the server!",
	})

}

func (s *Server) statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	s.mu.Lock()
	currentCount := s.count //забираем значение в локальню переменную
	s.mu.Unlock()

	json.NewEncoder(w).Encode(map[string]any{
		"total_metrics": currentCount,
	})

}

func (s *Server) Run() {

	http.HandleFunc("/status", forHandler)
	http.HandleFunc("/api/metric", s.apiMetricHandler)

	http.Handle("/api/stats", onlyGet(http.HandlerFunc(s.statsHandler))) //для счетчика
	http.Handle("/api/ping", onlyGet(http.HandlerFunc(pingHandler)))

	fmt.Printf("Start server on port: %d...\n", s.Port)
	fmt.Println()

	fullPort := fmt.Sprintf(":%d", s.Port)

	err := http.ListenAndServe(fullPort, nil)
	if err != nil {
		fmt.Println("Server startup error", err)
	}
}

func main() {
	var inputPort int

	fmt.Println("Введите порт: ")
	fmt.Scan(&inputPort)

	server := Server{
		Port: inputPort,
	}
	server.Run()

}
