mod models;
mod routes;
mod store;

use std::sync::Arc;

use utoipa::OpenApi;
use utoipa_swagger_ui::SwaggerUi;

use models::{Product, ProductRequest};
use routes::product_routes;
use store::ProductStore;

#[derive(OpenApi)]
#[openapi(
    paths(
        routes::health,
        routes::get_products,
        routes::get_product,
        routes::create_product,
        routes::update_product,
        routes::delete_product,
    ),
    components(schemas(Product, ProductRequest))
)]
struct ApiDoc;

pub fn app() -> axum::Router {
    let store = Arc::new(ProductStore::new());

    product_routes()
        .with_state(store)
        .merge(SwaggerUi::new("/swagger").url("/openapi.json", ApiDoc::openapi()))
}
