const express = require("express");
const swaggerUi = require("swagger-ui-express");

const { ProductStore } = require("./store");
const { createRouter } = require("./routes");
const { openapiSpec } = require("./openapi");

function createApp() {
  const app = express();
  app.use(express.json());

  const store = new ProductStore();
  app.use(createRouter(store));

  app.get("/openapi.json", (req, res) => {
    res.status(200).json(openapiSpec);
  });
  app.use("/swagger", swaggerUi.serve, swaggerUi.setup(openapiSpec));

  app.use((err, req, res, next) => {
    if (err.type === "entity.parse.failed") {
      return res.status(400).json({ error: "invalid request body" });
    }
    next(err);
  });

  return app;
}

module.exports = { createApp };
