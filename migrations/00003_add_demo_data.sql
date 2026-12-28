-- +goose Up
insert into app_user (id, username, password)
values (1, 'user',   '$2a$10$/isY34asNF7m6SQ2DHfHYeWeckxvXScbgtGoXo2CAJqpiAFDAXyl2'),
       (2, 'user_2', '$2a$10$/isY34asNF7m6SQ2DHfHYeWeckxvXScbgtGoXo2CAJqpiAFDAXyl2');

insert into category (id, name)
values (1, 'Category 1'),
       (2, 'Category 2');

insert into product (id, user_id, category_id, name, description, status)
values (1, 1, 1,    'Product 1', '', 'HIDDEN'),
       (2, 1, null, 'Product 2', '', 'ON_REVIEW'),
       (3, 2, null, 'Product 3', '', 'HIDDEN');

select setval(pg_get_serial_sequence('app_user', 'id'), (select max(id) from app_user));
select setval(pg_get_serial_sequence('category', 'id'), (select max(id) from category));
select setval(pg_get_serial_sequence('product', 'id'), (select max(id) from product));

-- +goose Down
delete from review;
delete from product_change;
delete from product;
delete from category;
delete from app_user;
