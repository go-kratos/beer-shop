# Architecture

Beer Shop is a deployable craft-beer storefront and administration application built with Kratos v3.

The former collection of incomplete microservice shells has been consolidated into a **modular monolith**. Authentication, catalog, cart, addresses, orders, payment, and administration remain separate domain modules, while checkout and inventory updates share one PostgreSQL transaction. Protobuf contracts and repository interfaces preserve clear boundaries for future service extraction.

## Stack

- Go 1.27, Kratos v3, GORM, PostgreSQL, optional Redis cache/rate limiting
- Protobuf-first HTTP and gRPC APIs with OpenAPI generation
- React 19, TypeScript 7, Vite 8, Ant Design 6
- TanStack Query for server state and Zustand for client state
- Multi-stage container builds, Docker Compose, and Nginx

## Layering

`service -> biz <- data` is the only allowed dependency direction. Domain objects and repository interfaces live in `internal/biz`; GORM persistence objects and implementations live in `internal/data`; Protobuf conversion and request validation live in `internal/service`.

Checkout runs in one database transaction: load the authenticated user's address and cart, lock products, validate current prices and stock, create order/item snapshots, decrement stock, and clear the cart. Any failure rolls everything back. Cancelling a pending-payment order restores stock in a transaction.

All monetary values are integer CNY cents. User IDs come from verified JWT claims rather than request payloads. Administrative operations require the ADMIN role. The mock payment provider exists solely to demonstrate the order lifecycle and never handles card numbers or CVV.

See [架构设计](design_cn.md), [API contract](refactor-contract.md), and [version matrix](versions.md) for the authoritative detailed documentation.
