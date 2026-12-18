package porkbun

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPostSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte(`{"status": "SUCCESS", "yourIp": "1.2.3.4"}`))
	}))
	defer server.Close()

	type pingRes struct {
		YourIp string `json:"yourIp"`
	}

	client, _ := NewClient("key", "secret")
	response, err := post[pingRes](client, server.URL, client.Auth)
	if err != nil {
		t.Errorf("status mismatch: error when successful: %v", err)
	}
	if response.YourIp != "1.2.3.4" {
		t.Errorf("unexpected response: %+v", response)
	}
}

func TestPostRetryAfterError(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests++
		if requests == 1 {
			writer.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writer.Write([]byte(`{"status": "SUCCESS"}`))
	}))
	defer server.Close()

	client, _ := NewClient("key", "secret")
	client.rateLimit = 10 * time.Millisecond

	_, err := post[struct{}](client, server.URL, client.Auth)
	if err != nil {
		t.Errorf("status mismatch: error when successful: %v", err)
	}
	if requests != 2 {
		t.Errorf("unexpected number of requests: %d", requests)
	}
}

func TestPostRetryRespectsLimit(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests++
		writer.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client, _ := NewClient("key", "secret")
	client.rateLimit = 10 * time.Millisecond

	_, err := post[struct{}](client, server.URL, client.Auth)
	if err == nil {
		t.Error("status mismatch: no error when unsuccessful")
	}
	if requests != client.retryLimit {
		t.Errorf("unexpected number of requests: %d", requests)
	}
}

func TestPostFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Write([]byte(`{"status": "FAILURE", "message": "random error message"}`))
	}))
	defer server.Close()

	client, _ := NewClient("key", "secret")
	_, err := post[struct{}](client, server.URL, client.Auth)
	if err == nil {
		t.Error("status mismatch: no error when unsuccessful")
	}
}

func TestPostBadRequestIncludesMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusBadRequest)
		writer.Write([]byte(`{"status": "ERROR", "message": "Invalid domain."}`))
	}))
	defer server.Close()

	client, _ := NewClient("key", "secret")
	_, err := post[struct{}](client, server.URL, client.Auth)
	if err == nil {
		t.Fatal("status mismatch: no error when unsuccessful")
	}
	if !strings.Contains(err.Error(), "Invalid domain.") {
		t.Errorf("error missing Porkbun message: %v", err)
	}
	if !strings.Contains(err.Error(), "400") {
		t.Errorf("error missing status code: %v", err)
	}
}

func TestPostBadRequestWithoutBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	client, _ := NewClient("key", "secret")
	_, err := post[struct{}](client, server.URL, client.Auth)
	if err == nil {
		t.Fatal("status mismatch: no error when unsuccessful")
	}
	if err.Error() != "error 400" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNewClientValidatesCredentials(t *testing.T) {
	cases := []struct {
		name      string
		apiKey    string
		secretKey string
		wantErr   bool
	}{
		{"both set", "key", "secret", false},
		{"empty api key", "", "secret", true},
		{"empty secret key", "key", "", true},
		{"both empty", "", "", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, err := NewClient(c.apiKey, c.secretKey)

			if c.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if client != nil {
					t.Error("expected a nil client when credentials are missing")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if client == nil {
				t.Error("expected a client, got nil")
			}
		})
	}
}
