const swaggerJsdoc = require("swagger-jsdoc");
const path = require("path");

const openapiSpec = swaggerJsdoc({
  definition: {
    openapi: "3.0.3",
    info: { title: "Product API", version: "1.0.0" },
    components: {
      schemas: {
        Product: {
          type: "object",
          properties: {
            id: { type: "integer" },
            name: { type: "string" },
            description: { type: "string" },
            price: { type: "number" },
          },
        },
        ProductRequest: {
          type: "object",
          required: ["name", "price"],
          properties: {
            name: { type: "string" },
            description: { type: "string" },
            price: { type: "number" },
          },
        },
      },
    },
  },
  apis: [path.join(__dirname, "routes.js")],
});

module.exports = { openapiSpec };
