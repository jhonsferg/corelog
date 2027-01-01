package domain

import "github.com/jhonsferg/corelog/platform/apperror"

// Errors of the federated sign-in. Codes are stable: the web app maps the redirect codes to messages.
var (
	ErrAccountNotFound  = apperror.WithCode(apperror.KindNotFound, "auth.account_not_found", "la cuenta no existe")
	ErrProviderDisabled = apperror.WithCode(apperror.KindNotFound, "auth.provider_disabled", "el proveedor no esta habilitado")
	ErrRedirectInvalid  = apperror.WithCode(apperror.KindValidation, "auth.redirect_invalid", "redirect_to debe ser una ruta interna")
	ErrStateInvalid     = apperror.WithCode(apperror.KindUnauthorized, "auth.state_invalid", "la sesion de acceso expiro o no es valida: intenta de nuevo")
	ErrProviderDenied   = apperror.WithCode(apperror.KindUnauthorized, "auth.provider_denied", "el proveedor cancelo el acceso")
	ErrEmailUnverified  = apperror.WithCode(apperror.KindUnauthorized, "auth.email_unverified", "el proveedor no confirma tu correo electronico")
	ErrAccountDisabled  = apperror.WithCode(apperror.KindForbidden, "auth.account_disabled", "la cuenta esta desactivada")
	ErrAccountExists    = apperror.WithCode(apperror.KindConflict, "auth.account_exists", "ya existe una cuenta con este correo: inicia sesion con tu contraseña y vincula el proveedor desde tu perfil")
	ErrSignInFailed     = apperror.WithCode(apperror.KindUnauthorized, "auth.sign_in_failed", "no pudimos iniciar sesion con el proveedor")
	ErrLinkFailed       = apperror.WithCode(apperror.KindConflict, "auth.link_failed", "no pudimos vincular la cuenta del proveedor")
	ErrIdentityNotFound = apperror.WithCode(apperror.KindNotFound, "auth.identity_not_found", "el proveedor no esta vinculado a tu cuenta")
	ErrLastSignInMethod = apperror.WithCode(apperror.KindConflict, "auth.last_sign_in_method", "no puedes quitar el ultimo metodo para iniciar sesion")
	ErrSignupExpired    = apperror.WithCode(apperror.KindUnauthorized, "auth.signup_expired", "el registro expiro: inicia sesion con el proveedor de nuevo")
	ErrChallengeExpired = apperror.WithCode(apperror.KindUnauthorized, "auth.challenge_expired", "el desafio de inicio de sesion expiro: inicia sesion de nuevo")
	ErrIdentityTaken    = apperror.WithCode(apperror.KindConflict, "auth.identity_taken", "esta cuenta del proveedor ya esta vinculada")
	ErrReauthRequired   = apperror.WithCode(apperror.KindForbidden, "auth.reauth_required", "inicia sesion de nuevo para vincular una cuenta")
)
