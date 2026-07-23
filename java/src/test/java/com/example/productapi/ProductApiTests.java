package com.example.productapi;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.delete;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import com.fasterxml.jackson.databind.ObjectMapper;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.AutoConfigureMockMvc;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.MvcResult;

@SpringBootTest
@AutoConfigureMockMvc
class ProductApiTests {

    @Autowired
    private MockMvc mockMvc;

    private final ObjectMapper objectMapper = new ObjectMapper();

    @Test
    void healthReturnsOk() throws Exception {
        mockMvc.perform(get("/health")).andExpect(status().isOk());
    }

    @Test
    void getProductsReturnsOk() throws Exception {
        mockMvc.perform(get("/products")).andExpect(status().isOk());
    }

    @Test
    void postThenGetReturnsCreatedProduct() throws Exception {
        String body = "{\"name\":\"Test Product\",\"description\":\"A product for testing\",\"price\":19.99}";

        MvcResult result = mockMvc.perform(post("/products")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(body))
                .andExpect(status().isCreated())
                .andReturn();

        Product created = objectMapper.readValue(result.getResponse().getContentAsString(), Product.class);

        mockMvc.perform(get("/products/" + created.id())).andExpect(status().isOk());
    }

    @Test
    void getUnknownProductReturnsNotFound() throws Exception {
        mockMvc.perform(get("/products/999999")).andExpect(status().isNotFound());
    }

    @Test
    void postInvalidProductReturnsBadRequest() throws Exception {
        String body = "{\"name\":\"\",\"description\":\"Missing name\",\"price\":10}";

        mockMvc.perform(post("/products")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(body))
                .andExpect(status().isBadRequest());
    }

    @Test
    void deleteProductReturnsNoContent() throws Exception {
        String body = "{\"name\":\"Temp Product\",\"description\":\"Will be deleted\",\"price\":5}";

        MvcResult result = mockMvc.perform(post("/products")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(body))
                .andExpect(status().isCreated())
                .andReturn();

        Product created = objectMapper.readValue(result.getResponse().getContentAsString(), Product.class);

        mockMvc.perform(delete("/products/" + created.id())).andExpect(status().isNoContent());
    }
}
