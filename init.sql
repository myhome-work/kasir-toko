create table if not exists barang (
id serial primary key,
nama varchar(100) not null,
harga int not null check (harga >= 0),
stok int not null default 0 check (stok >= 0)
);

create table if not exists transaksi (
id serial primary key,
barang_id int not null references barang(id),
jumlah int not null check (jumlah > 0),
total_harga int not null
);

insert into barang (nama, harga, stok) values
('Kopi Susu', 20000, 20),
('Teh Tarik', 12000, 25);
