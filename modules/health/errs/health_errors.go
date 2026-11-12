package errs

import "go-starter/internal/pkg/utils"

var (
	ErrDatabaseUnavailable = utils.NewAppError("HEALTH_DB_UNAVAILABLE", "database connection unavailable")
)

func FormatDatabaseError(err error) string {
	return "error: " + err.Error()
}

var FieldLabels = map[string]string{}
