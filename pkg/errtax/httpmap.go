package errtax

type Code string

const (
	INTERNAL_SERVER_ERROR Code = "INTERNAL_SERVER_ERROR"
	BAD_REQUEST           Code = "BAD_REQUEST"
	NOT_FOUND             Code = "NOT_FOUND"
	CONFLICT              Code = "CONFLICT"
	UNAUTHORIZED          Code = "UNAUTHORIZED"
	FORBIDDEN             Code = "FORBIDDEN"
)

func HTTPStatus(code Code) int {
	switch code {
	case INTERNAL_SERVER_ERROR:
		return 500
	case BAD_REQUEST:
		return 400
	case NOT_FOUND:
		return 404
	case CONFLICT:
		return 409
	case UNAUTHORIZED:
		return 401
	case FORBIDDEN:
		return 403
	default:
		return 500
	}
}
