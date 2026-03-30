package handler

import (
	"errors"
	"net/http"

	"github.com/diegoagtz/parking/services/identity/application"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	signInUC       *application.LoginUseCase
	signUpUC       *application.SignupUseCase
	googleSignInUC *application.GoogleSignInUseCase
	appleSignInUC  *application.AppleSignInUseCase
	refreshTokenUC *application.RefreshTokenUseCase
	signOutUC      *application.SignOutUseCase
}

func NewAuthHandler(
	signInUC *application.LoginUseCase,
	signUpUC *application.SignupUseCase,
	googleSignInUC *application.GoogleSignInUseCase,
	appleSignInUC *application.AppleSignInUseCase,
	refreshTokenUC *application.RefreshTokenUseCase,
	signOutUC *application.SignOutUseCase,
) *AuthHandler {
	return &AuthHandler{
		signInUC:       signInUC,
		signUpUC:       signUpUC,
		googleSignInUC: googleSignInUC,
		appleSignInUC:  appleSignInUC,
		refreshTokenUC: refreshTokenUC,
		signOutUC:      signOutUC,
	}
}

// SignIn godoc
// @Summary      Sign in with email and password
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body      application.LoginInput true "Login credentials"
// @Success      200  {object}  application.LoginOutput
// @Failure      400  {object}  api.ErrorResponse
// @Failure      401  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /auth/signin/email [post]
func (h *AuthHandler) SignIn(c *gin.Context) {
	var input application.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("invalid_input", err.Error()))
		return
	}

	output, err := h.signInUC.Execute(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, application.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, errorResponse("invalid_credentials", err.Error()))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, output)
}

// SignUp godoc
// @Summary      Register a new driver account
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body      application.SignupInput true "Registration data"
// @Success      201  {object}  application.LoginOutput
// @Failure      400  {object}  api.ErrorResponse
// @Failure      409  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /auth/signup/email [post]
func (h *AuthHandler) SignUp(c *gin.Context) {
	var input application.SignupInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("invalid_input", err.Error()))
		return
	}

	output, err := h.signUpUC.Execute(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, application.ErrEmailAlreadyRegistered) {
			c.JSON(http.StatusConflict, errorResponse("email_taken", err.Error()))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusCreated, output)
}

// GoogleSignIn godoc
// @Summary      Sign in with Google
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body      application.GoogleSignInInput true "Google ID token"
// @Success      200  {object}  application.LoginOutput
// @Failure      400  {object}  api.ErrorResponse
// @Failure      501  {object}  api.ErrorResponse
// @Router       /auth/signin/google [post]
func (h *AuthHandler) GoogleSignIn(c *gin.Context) {
	var input application.GoogleSignInInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("invalid_input", err.Error()))
		return
	}

	output, err := h.googleSignInUC.Execute(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, application.ErrNotImplemented) {
			c.JSON(http.StatusNotImplemented, errorResponse("not_implemented", err.Error()))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, output)
}

// AppleSignIn godoc
// @Summary      Sign in with Apple
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body      application.AppleSignInInput true "Apple identity token"
// @Success      200  {object}  application.LoginOutput
// @Failure      400  {object}  api.ErrorResponse
// @Failure      501  {object}  api.ErrorResponse
// @Router       /auth/signin/apple [post]
func (h *AuthHandler) AppleSignIn(c *gin.Context) {
	var input application.AppleSignInInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("invalid_input", err.Error()))
		return
	}

	output, err := h.appleSignInUC.Execute(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, application.ErrNotImplemented) {
			c.JSON(http.StatusNotImplemented, errorResponse("not_implemented", err.Error()))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, output)
}

// RefreshToken godoc
// @Summary      Refresh access token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body      application.RefreshTokenInput true "Refresh token"
// @Success      200  {object}  application.RefreshTokenOutput
// @Failure      400  {object}  api.ErrorResponse
// @Failure      401  {object}  api.ErrorResponse
// @Failure      501  {object}  api.ErrorResponse
// @Router       /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var input application.RefreshTokenInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("invalid_input", err.Error()))
		return
	}

	output, err := h.refreshTokenUC.Execute(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, application.ErrNotImplemented):
			c.JSON(http.StatusNotImplemented, errorResponse("not_implemented", err.Error()))
		case errors.Is(err, application.ErrInvalidRefreshToken):
			c.JSON(http.StatusUnauthorized, errorResponse("invalid_token", "invalid or expired refresh token"))
		default:
			_ = c.Error(err)
			c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		}
		return
	}

	c.JSON(http.StatusOK, output)
}

// SignOut godoc
// @Summary      Sign out and revoke refresh token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body      application.SignOutInput true "Refresh token to revoke"
// @Success      204  "No Content"
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /auth/signout [post]
func (h *AuthHandler) SignOut(c *gin.Context) {
	var input application.SignOutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("invalid_input", err.Error()))
		return
	}

	if err := h.signOutUC.Execute(c.Request.Context(), input); err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func errorResponse(code, message string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": message}}
}
