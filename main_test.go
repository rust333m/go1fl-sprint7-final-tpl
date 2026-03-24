package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeWhenBadRequest(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
		city  string
	}{
		{0, 0, "moscow"},
		{1, 1, "moscow"},
		{2, 2, "moscow"},
		{100, 5, "moscow"},

		{0, 0, "tula"},
		{1, 1, "tula"},
		{2, 2, "tula"},
		{100, 3, "tula"},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		to := fmt.Sprintf("/cafe?count=%d&city=%s", v.count, v.city)
		req := httptest.NewRequest("GET", to, nil)

		handler.ServeHTTP(response, req)

		body := strings.TrimSpace(response.Body.String())

		var actual []string
		if body != "" {
			actual = strings.Split(body, ",")
		}

		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.want, len(actual))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		to := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search)
		req := httptest.NewRequest("GET", to, nil)

		handler.ServeHTTP(response, req)

		body := strings.TrimSpace(response.Body.String())
		var cafes []string
		if body != "" {
			cafes = strings.Split(body, ",")
		}

		var actual []string

		for _, cafe := range cafes[:] {
			if strings.Contains(strings.ToLower(cafe), v.search) {
				actual = append(actual, cafe)
			}
		}

		assert.Equal(t, v.wantCount, len(actual))
		require.Equal(t, http.StatusOK, response.Code)
	}
}
