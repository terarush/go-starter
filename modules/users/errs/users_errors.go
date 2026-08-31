package errs

import "ruang-tukar/internal/pkg/utils"

// i18n error codes — emitted as error.code so the frontend can map them
// to translations. Prefix USER_ distinguishes this module's keys.
const (
	CodeUserNotFound     = "USER_NOT_FOUND"
	CodeEmailAlreadyUsed = "USER_EMAIL_ALREADY_USED"
)

var (
	ErrUserNotFound     = utils.NewAppError(CodeUserNotFound, "User not found")
	ErrEmailAlreadyUsed = utils.NewAppError(CodeEmailAlreadyUsed, "Email already registered")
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