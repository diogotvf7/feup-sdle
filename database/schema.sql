DROP TABLE IF EXISTS list;
DROP TABLE IF EXISTS product;

CREATE TABLE list (
    list_url varchar(255),
    list_owner varchar(255),
    finished boolean DEFAULT FALSE,
    PRIMARY KEY (list_url)
);

CREATE TABLE product (
    product_name varchar(255),
    quantity int,
    list_url varchar(255),
    PRIMARY KEY (product_name),
    FOREIGN KEY (list_url) REFERENCES list (list_url)
);