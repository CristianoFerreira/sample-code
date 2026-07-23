#[tokio::main]
async fn main() {
    let app = rust_product_api::app();

    let listener = tokio::net::TcpListener::bind("0.0.0.0:5003").await.unwrap();
    println!("Listening on http://0.0.0.0:5003");
    axum::serve(listener, app).await.unwrap();
}
