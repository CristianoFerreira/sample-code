package main

import (
	"sort"
	"sync"
)

// ProductStore is a simple in-memory, mutex-guarded product repository.
type ProductStore struct {
	mu       sync.Mutex
	products map[int]Product
	nextID   int
}

func NewProductStore() *ProductStore {
	store := &ProductStore{products: make(map[int]Product)}
	store.Add(ProductRequest{Name: "Keyboard", Description: "Mechanical keyboard", Price: 89.90})
	store.Add(ProductRequest{Name: "Monitor", Description: "27-inch 4K monitor", Price: 349.99})
	return store
}

func (s *ProductStore) GetAll() []Product {
	s.mu.Lock()
	defer s.mu.Unlock()

	products := make([]Product, 0, len(s.products))
	for _, p := range s.products {
		products = append(products, p)
	}
	sort.Slice(products, func(i, j int) bool { return products[i].ID < products[j].ID })
	return products
}

func (s *ProductStore) GetByID(id int) (Product, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.products[id]
	return p, ok
}

func (s *ProductStore) Add(req ProductRequest) Product {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	product := Product{ID: s.nextID, Name: req.Name, Description: req.Description, Price: req.Price}
	s.products[product.ID] = product
	return product
}

func (s *ProductStore) Update(id int, req ProductRequest) (Product, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.products[id]; !ok {
		return Product{}, false
	}
	product := Product{ID: id, Name: req.Name, Description: req.Description, Price: req.Price}
	s.products[id] = product
	return product, true
}

func (s *ProductStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.products[id]; !ok {
		return false
	}
	delete(s.products, id)
	return true
}
