class ProductStore {
  constructor() {
    this.products = new Map();
    this.nextId = 0;

    this.add({ name: "Keyboard", description: "Mechanical keyboard", price: 89.90 });
    this.add({ name: "Monitor", description: "27-inch 4K monitor", price: 349.99 });
  }

  getAll() {
    return [...this.products.values()].sort((a, b) => a.id - b.id);
  }

  getById(id) {
    return this.products.get(id);
  }

  add({ name, description, price }) {
    this.nextId += 1;
    const product = { id: this.nextId, name, description, price };
    this.products.set(product.id, product);
    return product;
  }

  update(id, { name, description, price }) {
    if (!this.products.has(id)) {
      return null;
    }
    const product = { id, name, description, price };
    this.products.set(id, product);
    return product;
  }

  delete(id) {
    return this.products.delete(id);
  }
}

module.exports = { ProductStore };
