use std::sync::Arc;

use axum::extract::{Path, State};
use axum::http::{HeaderValue, StatusCode};
use axum::response::{IntoResponse, Response};
use axum::routing::get;
use axum::{Json, Router};
use serde_json::json;

use crate::models::{Product, ProductRequest};
use crate::store::ProductStore;

pub type SharedStore = Arc<ProductStore>;

pub fn product_routes() -> Router<SharedStore> {
    Router::new()
        .route("/health", get(health))
        .route("/products", get(get_products).post(create_product))
        .route(
            "/products/{id}",
            get(get_product).put(update_product).delete(delete_product),
        )
}

#[utoipa::path(get, path = "/health", responses((status = 200, description = "Service is healthy")))]
pub async fn health() -> impl IntoResponse {
    Json(json!({ "status": "ok" }))
}

#[utoipa::path(get, path = "/products", responses((status = 200, description = "List of products", body = [Product])))]
pub async fn get_products(State(store): State<SharedStore>) -> impl IntoResponse {
    Json(store.get_all())
}

#[utoipa::path(get, path = "/products/{id}", responses(
    (status = 200, description = "Product found", body = Product),
    (status = 404, description = "Product not found")
))]
pub async fn get_product(State(store): State<SharedStore>, Path(id): Path<u32>) -> Response {
    match store.get_by_id(id) {
        Some(product) => Json(product).into_response(),
        None => StatusCode::NOT_FOUND.into_response(),
    }
}

#[utoipa::path(post, path = "/products", request_body = ProductRequest, responses(
    (status = 201, description = "Product created", body = Product),
    (status = 400, description = "Invalid product")
))]
pub async fn create_product(
    State(store): State<SharedStore>,
    Json(request): Json<ProductRequest>,
) -> Response {
    if let Some(error) = request.validate() {
        return (StatusCode::BAD_REQUEST, Json(json!({ "error": error }))).into_response();
    }

    let created = store.add(request);
    let location = format!("/products/{}", created.id);
    let mut response = (StatusCode::CREATED, Json(created)).into_response();
    if let Ok(value) = HeaderValue::from_str(&location) {
        response.headers_mut().insert("Location", value);
    }
    response
}

#[utoipa::path(put, path = "/products/{id}", request_body = ProductRequest, responses(
    (status = 200, description = "Product updated", body = Product),
    (status = 404, description = "Product not found"),
    (status = 400, description = "Invalid product")
))]
pub async fn update_product(
    State(store): State<SharedStore>,
    Path(id): Path<u32>,
    Json(request): Json<ProductRequest>,
) -> Response {
    if let Some(error) = request.validate() {
        return (StatusCode::BAD_REQUEST, Json(json!({ "error": error }))).into_response();
    }

    match store.update(id, request) {
        Some(product) => Json(product).into_response(),
        None => StatusCode::NOT_FOUND.into_response(),
    }
}

#[utoipa::path(delete, path = "/products/{id}", responses(
    (status = 204, description = "Product deleted"),
    (status = 404, description = "Product not found")
))]
pub async fn delete_product(State(store): State<SharedStore>, Path(id): Path<u32>) -> Response {
    if store.delete(id) {
        StatusCode::NO_CONTENT.into_response()
    } else {
        StatusCode::NOT_FOUND.into_response()
    }
}
