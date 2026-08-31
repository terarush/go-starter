package errs

import "ruang-tukar/internal/pkg/utils"

// i18n error codes — emitted as error.code so the frontend can map them
// to translations. Prefix AUTH_ distinguishes this module's keys.
const (
	CodeUserNotFound     = "AUTH_USER_NOT_FOUND"
	CodeEmailAlreadyUsed = "AUTH_EMAIL_ALREADY_USED"
	CodeInvalidPassword  = "AUTH_INVALID_PASSWORD"
	CodeUsernameTaken    = "AUTH_USERNAME_TAKEN"
)

var (
	ErrUserNotFound     = utils.NewAppError(CodeUserNotFound, "User not found")
	ErrEmailAlreadyUsed = utils.NewAppError(CodeEmailAlreadyUsed, "Email already registered")
	ErrInvalidPassword  = utils.NewAppError(CodeInvalidPassword, "Invalid password")
	ErrUsernameTaken    = utils.NewAppError(CodeUsernameTaken, "Username already taken")
)

var FieldLabels = map[string]string{
	"Name":            "Nama",
	"FirstName":       "Nama Depan",
	"LastName":        "Nama Belakang",
	"Username":        "Username",
	"Email":           "Email",
	"Password":        "Kata Sandi",
	"ConfirmPassword": "Konfirmasi Kata Sandi",
}