-- Create Order database if not exists
CREATE DATABASE IF NOT EXISTS orders
CHARACTER SET utf8mb4
COLLATE utf8mb4_unicode_ci;

-- Create Inventory database if not exists
CREATE DATABASE IF NOT EXISTS inventory
CHARACTER SET utf8mb4
COLLATE utf8mb4_unicode_ci;

-- Optional: create users with privileges (replace 'root' / '1234' with your credentials)
-- GRANT ALL PRIVILEGES ON orders.* TO 'root'@'%' IDENTIFIED BY '1234';
-- GRANT ALL PRIVILEGES ON inventory.* TO 'root'@'%' IDENTIFIED BY '1234';
-- FLUSH PRIVILEGES;