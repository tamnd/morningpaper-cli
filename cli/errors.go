package cli

import "strings"

// isNotFound reports whether err looks like a 404 / not-found response.
func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "http 404")
}

// mapFetchErr maps a library error to an ExitError with the right exit code.
func mapFetchErr(err error) error {
	if err == nil {
		return nil
	}
	if isNotFound(err) {
		return codeError(exitNoData, err)
	}
	return codeError(exitError, err)
}
