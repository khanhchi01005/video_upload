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
	return &AccountHandler{
		accountLogic: accountLogic,
	}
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
	SessionID string `json:"session_id"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, err error) {
	if errors.Is(err, logic.ErrInvalidCredentials) || errors.Is(err, logic.ErrInvalidSession) {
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

func sessionIDFromRequest(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	output, err := h.accountLogic.GetAccount(r.Context(), logic.GetAccountParams{
		SessionID: sessionIDFromRequest(r),
	})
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

		writeJSON(w, http.StatusCreated, sessionResponse{SessionID: output.SessionID})
}

func (h *AccountHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	err := h.accountLogic.DeleteSession(r.Context(), logic.DeleteSessionParams{
		SessionID: sessionIDFromRequest(r),
	})
	if err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}