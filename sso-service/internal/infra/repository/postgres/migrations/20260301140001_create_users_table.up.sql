CREATE TYPE "users_role_enum" AS ENUM ('admin', 'client');

CREATE TABLE "users" (
    "id" BIGSERIAL PRIMARY KEY,
    "name" VARCHAR NOT NULL,
    "email" VARCHAR NOT NULL,
    "password" VARCHAR NOT NULL,
    "role" users_role_enum DEFAULT 'client',
    "created_at" TIMESTAMP NOT NULL DEFAULT(now()),
    "updated_at" TIMESTAMP NOT NULL DEFAULT(now())
);

CREATE UNIQUE INDEX "email" ON "users" ("email");