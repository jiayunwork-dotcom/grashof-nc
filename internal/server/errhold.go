package server

import "net/http"

func statusForEval(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return classifiedStatus(err)
}

func classifiedStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return http.StatusInternalServerError
}
