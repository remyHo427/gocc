package error_handler

type BaseErrorHandler struct {
	err []error
}

func New() *BaseErrorHandler {
	return &BaseErrorHandler{
		err: []error{},
	}
}
func (h *BaseErrorHandler) AddError(e error) {
	h.err = append(h.err, e)
}
func (h *BaseErrorHandler) GetErrors() ([]error, bool) {
	return h.err, len(h.err) != 0
}
