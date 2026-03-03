-- Create databases
CREATE DATABASE accessra_management;
CREATE DATABASE accessra_tenants;

-- Connect to management database
\c accessra_management;

-- Create extension if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Connect to tenants database
\c accessra_tenants;

-- Create extension if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
