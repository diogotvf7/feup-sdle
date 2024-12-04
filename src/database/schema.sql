DROP TABLE IF EXISTS product;
DROP TABLE IF EXISTS list;

CREATE TABLE list (
    id VARCHAR(255), 
    list_name VARCHAR(255) UNIQUE,
    user_id VARCHAR(255),
    finished boolean DEFAULT FALSE,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES user (user_id) ON DELETE CASCADE
);

CREATE TABLE product (
    product_name VARCHAR(255),
    quantity INT,
    list_name VARCHAR(255),
    PRIMARY KEY (product_name),
    FOREIGN KEY (list_name) REFERENCES list (list_name) ON DELETE CASCADE
);