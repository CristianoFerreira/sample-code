package main

import "net/http"

// openapiSpec is a hand-written OpenAPI 3.0 document.
//
// Unlike the other stacks, the Go example uses only the standard library
// (no web framework), so there is no framework facility to generate this
// spec from route annotations. See README.md for details.
const openapiSpec = `{
  "openapi": "3.0.3",
  "info": { "title": "Product API", "version": "1.0.0" },
  "paths": {
    "/health": {
      "get": {
        "summary": "Health check",
        "responses": { "200": { "description": "Service is healthy" } }
      }
    },
    "/products": {
      "get": {
        "summary": "List products",
        "responses": { "200": { "description": "List of products" } }
      },
      "post": {
        "summary": "Create a product",
        "requestBody": {
          "required": true,
          "content": { "application/json": { "schema": { "$ref": "#/components/schemas/ProductRequest" } } }
        },
        "responses": {
          "201": { "description": "Product created" },
          "400": { "description": "Invalid product" }
        }
      }
    },
    "/products/{id}": {
      "get": {
        "summary": "Get a product",
        "parameters": [ { "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } } ],
        "responses": {
          "200": { "description": "Product found" },
          "404": { "description": "Product not found" }
        }
      },
      "put": {
        "summary": "Update a product",
        "parameters": [ { "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } } ],
        "requestBody": {
          "required": true,
          "content": { "application/json": { "schema": { "$ref": "#/components/schemas/ProductRequest" } } }
        },
        "responses": {
          "200": { "description": "Product updated" },
          "404": { "description": "Product not found" },
          "400": { "description": "Invalid product" }
        }
      },
      "delete": {
        "summary": "Delete a product",
        "parameters": [ { "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } } ],
        "responses": {
          "204": { "description": "Product deleted" },
          "404": { "description": "Product not found" }
        }
      }
    }
  },
  "components": {
    "schemas": {
      "Product": {
        "type": "object",
        "properties": {
          "id": { "type": "integer" },
          "name": { "type": "string" },
          "description": { "type": "string" },
          "price": { "type": "number" }
        }
      },
      "ProductRequest": {
        "type": "object",
        "properties": {
          "name": { "type": "string" },
          "description": { "type": "string" },
          "price": { "type": "number" }
        },
        "required": ["name", "price"]
      }
    }
  }
}`

// swaggerUIPage renders a minimal Swagger UI page pointed at /openapi.json.
// The stdlib has no bundled Swagger UI assets, so this page loads them from
// the public unpkg CDN — the one deliberate exception to the "no external
// runtime dependencies" rule in this example. See README.md.
const swaggerUIPage = `<!DOCTYPE html>
<html>
<head>
  <title>Product API — Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({ url: "/openapi.json", dom_id: "#swagger-ui" });
    };
  </script>
</body>
</html>`

func openapiHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(openapiSpec))
}

func swaggerUIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	_, _ = w.Write([]byte(swaggerUIPage))
}
