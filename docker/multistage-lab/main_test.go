package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHelloHandler(t *testing.T) {
    request := httptest.NewRequest(http.MethodGet, "/", nil)
    response := httptest.NewRecorder()

    helloHandler(response, request)

    if response.Code != http.StatusOK {
        t.Errorf("Expected status %d, got %d",
            http.StatusOK, response.Code)
    }

    expected := "Hello from Docker Multi-stage Build Lab!\n"

    if response.Body.String() != expected {
        t.Errorf("Expected body %q, got %q",
            expected, response.Body.String())
    }
}
