package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"video_upload/internal/logic"
)

type AccountHandler struct {
	accountLogic logic.Account
}

func NewAccountHandler(accountLogic logic.Account) *AccountHandler {
	return &AccountHandler{accountLogic: accountLogic}
}

type accountRequest struct {
	AccountName string `json:"account_name"`
	Password    string `json:"password"`
}

type accountResponse struct {
	AccountID   uint64 `json:"account_id"`
	AccountName string `json:"account_name"`
}

type sessionResponse struct {
	Token string `json:"token"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, err error) {
	if errors.Is(err, logic.ErrInvalidCredentials) || errors.Is(err, logic.ErrInvalidToken) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	
	log.Printf("internal error: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	// 1. Đọc JSON từ body vào struct
	var req accountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	// 2. Kiểm tra dữ liệu
	if req.AccountName == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "account_name and password are required"})
		return
	}

	// 3. Gọi logic
	output, err := h.accountLogic.CreateAccount(r.Context(), logic.CreateAccountParams{
		AccountName: req.AccountName,
		Password:    req.Password,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	// 4. Trả kết quả
	writeJSON(w, http.StatusCreated, accountResponse{
		AccountID:   output.AccountID,
		AccountName: output.AccountName,
	})
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")

	output, err := h.accountLogic.GetAccount(r.Context(), logic.GetAccountParams{Token: token})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, accountResponse{
		AccountID:   output.AccountID,
		AccountName: output.AccountName,
	})
}

func (h *AccountHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	var req accountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	output, err := h.accountLogic.CreateSession(r.Context(), logic.CreateSessionParams{
		AccountName: req.AccountName,
		Password:    req.Password,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, sessionResponse{Token: output.Token})
}