const express = require("express");
const { validateProductRequest } = require("./models");

function createRouter(store) {
  const router = express.Router();

  /**
   * @openapi
   * /health:
   *   get:
   *     summary: Health check
   *     responses:
   *       200:
   *         description: Service is healthy
   */
  router.get("/health", (req, res) => {
    res.status(200).json({ status: "ok" });
  });

  /**
   * @openapi
   * /products:
   *   get:
   *     summary: List products
   *     responses:
   *       200:
   *         description: List of products
   *   post:
   *     summary: Create a product
   *     requestBody:
   *       required: true
   *       content:
   *         application/json:
   *           schema:
   *             $ref: '#/components/schemas/ProductRequest'
   *     responses:
   *       201:
   *         description: Product created
   *       400:
   *         description: Invalid product
   */
  router.get("/products", (req, res) => {
    res.status(200).json(store.getAll());
  });

  router.post("/products", (req, res) => {
    const error = validateProductRequest(req.body);
    if (error) {
      return res.status(400).json({ error });
    }

    const created = store.add(req.body);
    res.location(`/products/${created.id}`);
    res.status(201).json(created);
  });

  /**
   * @openapi
   * /products/{id}:
   *   get:
   *     summary: Get a product
   *     parameters:
   *       - name: id
   *         in: path
   *         required: true
   *         schema:
   *           type: integer
   *     responses:
   *       200:
   *         description: Product found
   *       404:
   *         description: Product not found
   *   put:
   *     summary: Update a product
   *     parameters:
   *       - name: id
   *         in: path
   *         required: true
   *         schema:
   *           type: integer
   *     requestBody:
   *       required: true
   *       content:
   *         application/json:
   *           schema:
   *             $ref: '#/components/schemas/ProductRequest'
   *     responses:
   *       200:
   *         description: Product updated
   *       404:
   *         description: Product not found
   *       400:
   *         description: Invalid product
   *   delete:
   *     summary: Delete a product
   *     parameters:
   *       - name: id
   *         in: path
   *         required: true
   *         schema:
   *           type: integer
   *     responses:
   *       204:
   *         description: Product deleted
   *       404:
   *         description: Product not found
   */
  router.get("/products/:id", (req, res) => {
    const product = store.getById(Number(req.params.id));
    if (!product) {
      return res.status(404).end();
    }
    res.status(200).json(product);
  });

  router.put("/products/:id", (req, res) => {
    const error = validateProductRequest(req.body);
    if (error) {
      return res.status(400).json({ error });
    }

    const updated = store.update(Number(req.params.id), req.body);
    if (!updated) {
      return res.status(404).end();
    }
    res.status(200).json(updated);
  });

  router.delete("/products/:id", (req, res) => {
    const deleted = store.delete(Number(req.params.id));
    if (!deleted) {
      return res.status(404).end();
    }
    res.status(204).end();
  });

  return router;
}

module.exports = { createRouter };
