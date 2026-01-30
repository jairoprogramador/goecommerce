// Package docs Go E-commerce API - Swagger / OpenAPI 2.0
// Generar de nuevo con: swag init -g cmd/api/main.go --parseDependency --parseInternal
package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "swagger": "2.0",
  "info": {
    "title": "Go E-commerce API",
    "version": "1.0",
    "description": "API REST para productos y pedidos. Soporta Idempotency Key en POST /orders."
  },
  "host": "localhost:8080",
  "basePath": "/",
  "schemes": ["http"],
  "paths": {
    "/products": {
      "get": {
        "tags": ["products"],
        "summary": "Listar productos",
        "produces": ["application/json"],
        "responses": {
          "200": { "description": "OK", "schema": { "type": "array", "items": { "$ref": "#/definitions/ProductResponse" } } }
        }
      },
      "post": {
        "tags": ["products"],
        "summary": "Crear producto",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "name": "body", "in": "body", "required": true, "schema": { "$ref": "#/definitions/CreateProductRequest" } }
        ],
        "responses": {
          "201": { "description": "Creado", "schema": { "$ref": "#/definitions/ProductResponse" } },
          "400": { "description": "Input inválido", "schema": { "$ref": "#/definitions/Error" } },
          "422": { "description": "Regla de dominio violada", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    },
    "/products/{id}": {
      "get": {
        "tags": ["products"],
        "summary": "Obtener producto por ID",
        "produces": ["application/json"],
        "parameters": [
          { "name": "id", "in": "path", "required": true, "type": "string", "format": "uuid", "description": "UUID del producto" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/ProductResponse" } },
          "400": { "description": "ID inválido", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Producto no encontrado", "schema": { "$ref": "#/definitions/Error" } }
        }
      },
      "put": {
        "tags": ["products"],
        "summary": "Actualizar producto",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "name": "id", "in": "path", "required": true, "type": "string", "format": "uuid" },
          { "name": "body", "in": "body", "required": true, "schema": { "$ref": "#/definitions/UpdateProductRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/ProductResponse" } },
          "400": { "description": "Input inválido", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Producto no encontrado", "schema": { "$ref": "#/definitions/Error" } },
          "422": { "description": "Regla de dominio violada", "schema": { "$ref": "#/definitions/Error" } }
        }
      },
      "delete": {
        "tags": ["products"],
        "summary": "Eliminar producto",
        "parameters": [
          { "name": "id", "in": "path", "required": true, "type": "string", "format": "uuid" }
        ],
        "responses": {
          "204": { "description": "No content" },
          "400": { "description": "ID inválido", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Producto no encontrado", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    },
    "/orders": {
      "post": {
        "tags": ["orders"],
        "summary": "Crear pedido",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "name": "Idempotency-Key", "in": "header", "required": false, "type": "string", "description": "Clave única para evitar pedidos duplicados (reintentos)" },
          { "name": "body", "in": "body", "required": true, "schema": { "$ref": "#/definitions/CreatePedidoRequest" } }
        ],
        "responses": {
          "201": { "description": "Creado", "schema": { "$ref": "#/definitions/PedidoResponse" } },
          "400": { "description": "Input inválido", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Producto no encontrado", "schema": { "$ref": "#/definitions/Error" } },
          "409": { "description": "Stock insuficiente", "schema": { "$ref": "#/definitions/Error" } },
          "422": { "description": "Regla de dominio violada", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    },
    "/orders/{id}": {
      "get": {
        "tags": ["orders"],
        "summary": "Obtener pedido por ID",
        "produces": ["application/json"],
        "parameters": [
          { "name": "id", "in": "path", "required": true, "type": "string", "format": "uuid", "description": "UUID del pedido" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/PedidoResponse" } },
          "400": { "description": "ID inválido", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Pedido no encontrado", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    }
  },
  "definitions": {
    "Error": {
      "type": "object",
      "properties": { "error": { "type": "string" } }
    },
    "CreateProductRequest": {
      "type": "object",
      "required": ["name", "price", "stock"],
      "properties": {
        "name": { "type": "string", "example": "Laptop" },
        "price": { "type": "number", "example": 999 },
        "stock": { "type": "integer", "example": 10 }
      }
    },
    "UpdateProductRequest": {
      "type": "object",
      "required": ["name", "price", "stock"],
      "properties": {
        "name": { "type": "string" },
        "price": { "type": "number" },
        "stock": { "type": "integer" }
      }
    },
    "ProductResponse": {
      "type": "object",
      "properties": {
        "id": { "type": "string", "format": "uuid" },
        "name": { "type": "string" },
        "price": { "type": "number" },
        "stock": { "type": "integer" },
        "created_at": { "type": "string", "format": "date-time" }
      }
    },
    "CreatePedidoRequest": {
      "type": "object",
      "required": ["items"],
      "properties": {
        "items": {
          "type": "array",
          "items": {
            "type": "object",
            "required": ["product_id", "quantity"],
            "properties": {
              "product_id": { "type": "string", "format": "uuid" },
              "quantity": { "type": "integer", "minimum": 1 }
            }
          }
        }
      }
    },
    "PedidoItemResp": {
      "type": "object",
      "properties": {
        "product_id": { "type": "string" },
        "quantity": { "type": "integer" },
        "unit_price": { "type": "number" },
        "subtotal": { "type": "number" }
      }
    },
    "PedidoResponse": {
      "type": "object",
      "properties": {
        "id": { "type": "string", "format": "uuid" },
        "items": { "type": "array", "items": { "$ref": "#/definitions/PedidoItemResp" } },
        "total": { "type": "number" },
        "created_at": { "type": "string", "format": "date-time" }
      }
    }
  }
}`

// SwaggerInfo exporta la especificación para que gin-swagger la sirva.
var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "localhost:8080",
	BasePath:         "/",
	Schemes:          []string{"http"},
	Title:            "Go E-commerce API",
	Description:      "API REST para productos y pedidos. Soporta Idempotency Key en POST /orders.",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
