const request = require("supertest");
const { createApp } = require("../src/app");

describe("Product API", () => {
  let app;

  beforeEach(() => {
    app = createApp();
  });

  test("GET /health returns 200", async () => {
    const response = await request(app).get("/health");
    expect(response.status).toBe(200);
  });

  test("GET /products returns 200", async () => {
    const response = await request(app).get("/products");
    expect(response.status).toBe(200);
  });

  test("POST /products creates a product, then GET returns it", async () => {
    const payload = { name: "Test Product", description: "A product for testing", price: 19.99 };

    const postResponse = await request(app).post("/products").send(payload);
    expect(postResponse.status).toBe(201);

    const getResponse = await request(app).get(`/products/${postResponse.body.id}`);
    expect(getResponse.status).toBe(200);
  });

  test("GET /products/:id for unknown product returns 404", async () => {
    const response = await request(app).get("/products/999999");
    expect(response.status).toBe(404);
  });

  test("POST /products with invalid input returns 400", async () => {
    const payload = { name: "", description: "Missing name", price: 10 };
    const response = await request(app).post("/products").send(payload);
    expect(response.status).toBe(400);
  });

  test("DELETE /products/:id returns 204", async () => {
    const payload = { name: "Temp Product", description: "Will be deleted", price: 5 };
    const postResponse = await request(app).post("/products").send(payload);

    const deleteResponse = await request(app).delete(`/products/${postResponse.body.id}`);
    expect(deleteResponse.status).toBe(204);
  });
});
