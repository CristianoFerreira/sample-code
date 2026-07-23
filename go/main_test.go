package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func testServer() *httptest.Server {
	store := NewProductStore()
	return httptest.NewServer(newRouter(store))
}

func TestHealthReturnsOK(t *testing.T) {
	server := testServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestGetProductsReturnsOK(t *testing.T) {
	server := testServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/products")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestPostThenGetReturnsCreatedProduct(t *testing.T) {
	server := testServer()
	defer server.Close()

	payload := []byte(`{"name":"Test Product","description":"A product for testing","price":19.99}`)
	resp, err := http.Post(server.URL+"/products", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var created Product
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	getResp, err := http.Get(server.URL + "/products/" + strconv.Itoa(created.ID))
	if err != nil {
		t.Fatal(err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", getResp.StatusCode)
	}
}

func TestGetUnknownProductReturnsNotFound(t *testing.T) {
	server := testServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/products/999999")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestPostInvalidProductReturnsBadRequest(t *testing.T) {
	server := testServer()
	defer server.Close()

	payload := []byte(`{"name":"","description":"Missing name","price":10}`)
	resp, err := http.Post(server.URL+"/products", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestDeleteProductReturnsNoContent(t *testing.T) {
	server := testServer()
	defer server.Close()

	payload := []byte(`{"name":"Temp Product","description":"Will be deleted","price":5}`)
	resp, err := http.Post(server.URL+"/products", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var created Product
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodDelete, server.URL+"/products/"+strconv.Itoa(created.ID), nil)
	if err != nil {
		t.Fatal(err)
	}

	deleteResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer deleteResp.Body.Close()

	if deleteResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", deleteResp.StatusCode)
	}
}
