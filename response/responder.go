package response

import (
	"net/http"
	"log/slog"
)

type Responder struct {
	logger 	*slog.Logger
	codes	map[error]int
}

func NewResponder(logger *slog.Logger) *Responder {
	return &Responder{logger: logger, codes: make(map[error]int)}
}

func (r *Responder) AddError(err error, statusCode int) {

}

func (r *Responder)LoggedError(w http.ResponseWriter, err error, label string) {
	statusCode := 0
	r.logger.Error(label, "error", err)
	JSON(w, newResponseError(err, statusCode), statusCode)
}
/*
func (r *Responder) foo(err error) int {
	if unwrappedErr := errors.Unwrap(err); unwrappedErr != nil {
		code, ok := r.codes[unwrappedErr]
		if !ok {
			return http.StatusInternalServerError
		}
		return code
	}
	code, ok := r.codes[err]
	if !ok {
		return http.StatusInternalServerError
	}
	return code
}
*/
