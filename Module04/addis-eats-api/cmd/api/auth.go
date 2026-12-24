package main

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/auth"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/validator"
)

type loginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func (in *loginRequest) Normalise() {
	in.Phone = validator.NormalisePhone(in.Phone)
}

func (in loginRequest) Validate(v *validator.Validator) {
	v.Check(in.Phone != "", "phone", "must be provided")
	if in.Phone != "" {
		v.Check(validator.Matches(in.Phone, validator.PhoneRx), "phone", "must be a valid TeleBirr number")
	}
	v.Check(in.Password != "", "password", "must be provided")
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (in refreshRequest) Validate(v *validator.Validator) {
	v.Check(in.RefreshToken != "", "refresh_token", "must be provided")
}

func (app *application) issueTokenPair(ctx context.Context, u user.User) (auth.TokenPair, error) {
	access, err := app.auth.NewAccessToken(u)
	if err != nil {
		return auth.TokenPair{}, err
	}
	rawRefresh, err := auth.NewRefreshToken()
	if err != nil {
		return auth.TokenPair{}, err
	}
	err = app.refresh.Save(ctx, auth.RefreshToken{
		Hash:      auth.HashToken(rawRefresh),
		UserID:    u.ID,
		ExpiresAt: time.Now().Add(auth.RefreshTokenTTL),
	})
	if err != nil {
		return auth.TokenPair{}, err
	}

	return auth.TokenPair{
		AccessToken:  access,
		TokenType:    "Bearer",
		ExpiresIn:    int(auth.AccessTokenTTL.Seconds()),
		RefreshToken: rawRefresh,
	}, nil
}

// login uses a dummy bcrypt hash when the phone does not exist so unknown phone
// and wrong password share status, body, and timing (Day 61).
// login godoc
// @Summary Log in
// @Tags auth
// @Param request body loginRequest true "Credentials"
// @Success 200 {object} map[string]any
// @Failure 400,401,422,429 {object} ErrorResponse
// @Router /v1/auth/login [post]
func (app *application) login(w http.ResponseWriter, r *http.Request) {
	var in loginRequest
	if err := decodeJSON(w, r, &in); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	in.Normalise()
	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	u, err := app.users.ByPhone(r.Context(), in.Phone)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(app.dummy, []byte(in.Password))
		app.invalidCredentials(w)
		return
	}

	if !u.PasswordMatches(in.Password) {
		app.invalidCredentials(w)
		return
	}

	pair, err := app.issueTokenPair(r.Context(), u)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]any{
			"access_token":  pair.AccessToken,
			"token_type":    pair.TokenType,
			"expires_in":    pair.ExpiresIn,
			"refresh_token": pair.RefreshToken,
			"user": map[string]string{
				"id":   u.ID,
				"role": string(u.Role),
			},
		},
	})
}

// refreshTokens rotates single-use refresh tokens (Day 61).
// refreshTokens godoc
// @Summary Rotate a refresh token
// @Tags auth
// @Param request body refreshRequest true "Token"
// @Success 200 {object} map[string]any
// @Failure 400,401,422 {object} ErrorResponse
// @Router /v1/auth/refresh [post]
func (app *application) refreshTokens(w http.ResponseWriter, r *http.Request) {
	var in refreshRequest
	if err := decodeJSON(w, r, &in); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	hash := auth.HashToken(in.RefreshToken)
	rt, err := app.refresh.Take(r.Context(), hash)
	if err != nil || rt.ExpiresAt.Before(time.Now()) {
		app.invalidCredentials(w)
		return
	}

	u, err := app.users.ByID(r.Context(), rt.UserID)
	if err != nil {
		app.invalidCredentials(w)
		return
	}

	pair, err := app.issueTokenPair(r.Context(), u)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": pair})
}
