package controllers

import (
	"encoding/json"
	"net/http"
	"notarisapp/services"
)

type controller struct {
	userService *services.UserService
}

func NewBassicController(userService *services.UserService) *controller {
	return &controller{
		userService: userService,
	}
}

func sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
func (c *controller) Signup(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Username    string `json:"username"`
		Email       string `json:"email"`
		Password    string `json:"password"`
		CompanyName string `json:"companyName"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		sendErrorResponse(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err = c.userService.Signup(req.Username, req.Email, req.Password)
	if err != nil {
		switch err.Error() {
		case "email already registered":
			sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		case "username already taken":
			sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		case "too many OTP requests. Please wait 5 minutes before requesting again":
			sendErrorResponse(w, err.Error(), http.StatusTooManyRequests)
		default:
			sendErrorResponse(w, "signup failed: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Signup success, please check your email to verify",
	})
}

func (c *controller) Signin(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		sendErrorResponse(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err = c.userService.Signin(req.Email, req.Password)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Signin success",
		"email":   req.Email,
	})
}

func (c *controller) ConfirmVerify(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Email   string `json:"email"`
		OTPCode string `json:"otpCode"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendErrorResponse(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		sendErrorResponse(w, "email is required", http.StatusBadRequest)
		return
	}

	if req.OTPCode == "" {
		sendErrorResponse(w, "OTP code is required", http.StatusBadRequest)
		return
	}

	if len(req.OTPCode) != 4 {
		sendErrorResponse(w, "OTP code must be 4 digits", http.StatusBadRequest)
		return
	}

	err = c.userService.ConfirmVerify(req.Email, req.OTPCode)
	if err != nil {
		switch err.Error() {
		case "user not found":
			sendErrorResponse(w, "user not found", http.StatusNotFound)
		case "the code is not valid":
			sendErrorResponse(w, "the verification code is not valid", http.StatusBadRequest)
		case "the code has been expired":
			sendErrorResponse(w, "the verification code has expired, please request a new one", http.StatusBadRequest)
		default:
			sendErrorResponse(w, "verification failed: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Email verified successfully",
	})
}

func (c *controller) ResendOTP(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Email string `json:"email"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendErrorResponse(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		sendErrorResponse(w, "email is required", http.StatusBadRequest)
		return
	}

	err = c.userService.ResendOTP(req.Email)
	if err != nil {
		switch err.Error() {
		case "user not found":
			sendErrorResponse(w, "user not found", http.StatusNotFound)
		case "account already verified":
			sendErrorResponse(w, "account already verified", http.StatusBadRequest)
		case "too many OTP requests. Please wait 5 minutes before requesting again":
			sendErrorResponse(w, err.Error(), http.StatusTooManyRequests)
		default:
			sendErrorResponse(w, "failed to resend verification code: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "New verification code has been sent to your email",
	})
}

func (c *controller) ToForgotPassword(w http.ResponseWriter, r *http.Request) {

	type Request struct {
		Email string `json:"email"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendErrorResponse(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		sendErrorResponse(w, "email is required", http.StatusBadRequest)
		return
	}

	err = c.userService.ToForgotPassword(req.Email)
	if err != nil {
		switch err.Error() {
		case "email not registered":
			sendErrorResponse(w, "email not registered", http.StatusNotFound)
		case "please wait 5 minutes before requesting again":
			sendErrorResponse(w, err.Error(), http.StatusTooManyRequests)
		default:
			sendErrorResponse(w, "failed to send reset code: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Reset password code sent to your email",
	})
}

func (c *controller) ResetPassword(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Email       string `json:"email"`
		Code        string `json:"code"`
		NewPassword string `json:"newPassword"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendErrorResponse(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Code == "" || req.NewPassword == "" {
		sendErrorResponse(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Code) != 5 {
		sendErrorResponse(w, "invalid code format", http.StatusBadRequest)
		return
	}

	err = c.userService.ResetPassword(req.Email, req.Code, req.NewPassword)
	if err != nil {
		switch err.Error() {
		case "user not found":
			sendErrorResponse(w, "user not found", http.StatusNotFound)
		case "invalid code":
			sendErrorResponse(w, "invalid reset code", http.StatusBadRequest)
		case "code expired":
			sendErrorResponse(w, "reset code expired, please request a new one", http.StatusBadRequest)
		default:
			sendErrorResponse(w, "failed to reset password: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Password reset success, please login",
	})
}
