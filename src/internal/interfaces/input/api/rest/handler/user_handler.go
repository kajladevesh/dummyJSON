package userhandler

import (
	customErrors "dummyjson/src/internal/core/errors"
	"dummyjson/src/internal/core/user"

	"encoding/json"
	"fmt"
	"net/http"
)

type UserHandler struct {
	userService user.Service
}

func NewUserHandler(userService user.Service) UserHandler {
	return UserHandler{userService: userService}
}

func (u *UserHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var requestData user.User

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	loginResponse, err := u.userService.LoginUser(requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		fmt.Println("Error in login response ")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    loginResponse.AccessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	w.Header().Set("Content-Type", "application/json")

	// Encode the loginResponse as JSON and write it to the response body
	err = json.NewEncoder(w).Encode(loginResponse)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error encoding response"))
		fmt.Println("Error encoding login response:", err)
		return
	}

}

func (u *UserHandler) HandleAuthentication(w http.ResponseWriter, r *http.Request) {

	// Get the cookie
	cookie, err := r.Cookie("access_token")
	if err != nil {
		http.Error(w, "Access token missing", http.StatusUnauthorized)
		return
	}
	token := cookie.Value

	// Pass token to usecase
	userData, err := u.userService.GetUserByToken(token)
	if err != nil {
		customErrors.MapAndWriteError(w, err)
		return
	}

	// Respond with user data
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(userData)
	if err != nil {
		customErrors.MapAndWriteError(w, customErrors.ErrInternalServer)

		return
	}
}
