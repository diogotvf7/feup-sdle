DROP TABLE IF EXISTS product;
DROP TABLE IF EXISTS list;

CREATE TABLE list (
    list_url VARCHAR(255),
    user_id VARCHAR(255),
    finished boolean DEFAULT FALSE,
    PRIMARY KEY (list_url),
    FOREIGN KEY (user_id) REFERENCES user (user_id) ON DELETE CASCADE
);

CREATE TABLE product (
    product_name VARCHAR(255),
    quantity INT,
    list_url VARCHAR(255),
    PRIMARY KEY (product_name),
    FOREIGN KEY (list_url) REFERENCES list (list_url) ON DELETE CASCADE
);

