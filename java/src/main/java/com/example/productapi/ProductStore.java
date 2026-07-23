package com.example.productapi;

import java.util.Collection;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.stream.Collectors;
import org.springframework.stereotype.Component;

@Component
public class ProductStore {

    private final Map<Integer, Product> products = new ConcurrentHashMap<>();
    private final AtomicInteger nextId = new AtomicInteger(0);

    public ProductStore() {
        add(new ProductRequest("Keyboard", "Mechanical keyboard", 89.90));
        add(new ProductRequest("Monitor", "27-inch 4K monitor", 349.99));
    }

    public Collection<Product> getAll() {
        return products.values().stream()
                .sorted((a, b) -> Integer.compare(a.id(), b.id()))
                .collect(Collectors.toList());
    }

    public Product getById(int id) {
        return products.get(id);
    }

    public Product add(ProductRequest request) {
        int id = nextId.incrementAndGet();
        Product product = new Product(id, request.name(), request.description(), request.price());
        products.put(id, product);
        return product;
    }

    public Product update(int id, ProductRequest request) {
        if (!products.containsKey(id)) {
            return null;
        }
        Product updated = new Product(id, request.name(), request.description(), request.price());
        products.put(id, updated);
        return updated;
    }

    public boolean delete(int id) {
        return products.remove(id) != null;
    }
}
