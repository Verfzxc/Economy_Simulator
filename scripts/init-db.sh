
set -e

DATABASES=(
  "auth_db"
  "company_db"
  "inventory_db"
  "product_db"
  "factory_db"
  "market_db"
  "matching_db"
  "transaction_db"
  "simulation_db"
  "bot_db"
  "economy_db"
  "analytics_db"
)

for db in "${DATABASES[@]}"; do
  echo "Creating database: $db"
  psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "postgres" <<-EOSQL
    CREATE DATABASE "$db";
    GRANT ALL PRIVILEGES ON DATABASE "$db" TO "$POSTGRES_USER";
EOSQL
done

echo "Creating tables..."

# auth_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "auth_db" <<-EOSQL
    CREATE TABLE users (
        id UUID PRIMARY KEY,
        nickname VARCHAR(255),
        login VARCHAR(255) UNIQUE,
        password_hash VARCHAR(255),
        created_at TIMESTAMP
    );
EOSQL

# company_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "company_db" <<-EOSQL
    CREATE TABLE companies (
        id UUID PRIMARY KEY,
        owner_id UUID,
        name VARCHAR(255),
        balance BIGINT,
        rating INT,
        created_at TIMESTAMP
    );
EOSQL

# inventory_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "inventory_db" <<-EOSQL
    CREATE TABLE inventories (
        id UUID PRIMARY KEY,
        company_id UUID,
        resource_id VARCHAR(255),
        quantity INT
    );
EOSQL

# product_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "product_db" <<-EOSQL
    CREATE TABLE products (
        id UUID PRIMARY KEY,
        name VARCHAR(255),
        base_price INT
    );
EOSQL

# factory_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "factory_db" <<-EOSQL
    CREATE TABLE factories (
        id UUID PRIMARY KEY,
        company_id UUID,
        resource_id VARCHAR(255),
        production_rate INT,
        cost_per_tick INT
    );
EOSQL

# market_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "market_db" <<-EOSQL
    CREATE TABLE orders (
        id UUID PRIMARY KEY,
        company_id UUID,
        resource_id VARCHAR(255),
        order_type BOOLEAN,
        quantity INT,
        price INT,
        created_at TIMESTAMP
    );
EOSQL

# matching_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "matching_db" <<-EOSQL
    CREATE TABLE deals (
        id UUID PRIMARY KEY,
        buy_order_id UUID,
        sell_order_id UUID,
        price INT,
        quantity INT,
        created_at TIMESTAMP
    );
EOSQL

# transaction_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "transaction_db" <<-EOSQL
    CREATE TABLE transactions (
        id UUID PRIMARY KEY,
        company_id UUID,
        type VARCHAR(255),
        entity_id UUID,
        amount INT,
        created_at TIMESTAMP
    );
EOSQL

# simulation_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "simulation_db" <<-EOSQL
    CREATE TABLE ticks (
        id UUID PRIMARY KEY,
        tick_number INT,
        created_at TIMESTAMP
    );
EOSQL

# bot_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "bot_db" <<-EOSQL
    CREATE TABLE bots (
        id UUID PRIMARY KEY,
        company_id UUID,
        strategy VARCHAR(255)
    );
EOSQL

# economy_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "economy_db" <<-EOSQL
    CREATE TABLE resource_prices (
        resource_id VARCHAR(255) PRIMARY KEY,
        price INT,
        updated_at TIMESTAMP
    );
EOSQL

# analytics_db
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "analytics_db" <<-EOSQL
    CREATE TABLE metrics (
        id UUID PRIMARY KEY,
        metric_name VARCHAR(255),
        value FLOAT,
        created_at TIMESTAMP
    );
EOSQL

echo "All databases and tables created successfully."
