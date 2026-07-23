function validateProductRequest(body) {
  if (typeof body.name !== "string" || body.name.trim() === "") {
    return "name is required";
  }
  if (typeof body.price !== "number" || body.price < 0) {
    return "price cannot be negative";
  }
  return null;
}

module.exports = { validateProductRequest };
