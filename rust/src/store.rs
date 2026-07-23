use std::collections::HashMap;
use std::sync::Mutex;

use crate::models::{Product, ProductRequest};

pub struct ProductStore {
    inner: Mutex<Inner>,
}

struct Inner {
    products: HashMap<u32, Product>,
    next_id: u32,
}

impl ProductStore {
    pub fn new() -> Self {
        let store = ProductStore {
            inner: Mutex::new(Inner {
                products: HashMap::new(),
                next_id: 0,
            }),
        };
        store.add(ProductRequest {
            name: "Keyboard".to_string(),
            description: "Mechanical keyboard".to_string(),
            price: 89.90,
        });
        store.add(ProductRequest {
            name: "Monitor".to_string(),
            description: "27-inch 4K monitor".to_string(),
            price: 349.99,
        });
        store
    }

    pub fn get_all(&self) -> Vec<Product> {
        let inner = self.inner.lock().unwrap();
        let mut products: Vec<Product> = inner.products.values().cloned().collect();
        products.sort_by_key(|p| p.id);
        products
    }

    pub fn get_by_id(&self, id: u32) -> Option<Product> {
        let inner = self.inner.lock().unwrap();
        inner.products.get(&id).cloned()
    }

    pub fn add(&self, request: ProductRequest) -> Product {
        let mut inner = self.inner.lock().unwrap();
        inner.next_id += 1;
        let id = inner.next_id;
        let product = Product {
            id,
            name: request.name,
            description: request.description,
            price: request.price,
        };
        inner.products.insert(id, product.clone());
        product
    }

    pub fn update(&self, id: u32, request: ProductRequest) -> Option<Product> {
        let mut inner = self.inner.lock().unwrap();
        if !inner.products.contains_key(&id) {
            return None;
        }
        let product = Product {
            id,
            name: request.name,
            description: request.description,
            price: request.price,
        };
        inner.products.insert(id, product.clone());
        Some(product)
    }

    pub fn delete(&self, id: u32) -> bool {
        let mut inner = self.inner.lock().unwrap();
        inner.products.remove(&id).is_some()
    }
}
