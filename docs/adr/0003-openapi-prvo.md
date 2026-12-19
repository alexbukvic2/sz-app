# OpenAPI spec kao jedini ugovor API-ja

Backend (Go), mobilna aplikacija (KMP) i web panel (TypeScript) troše isti API. Ugovor je `api/openapi.yaml`, iz koga se generišu Go server stubovi (oapi-codegen), Kotlin klijent i TypeScript klijent. CI pada ako generisani kod nije usklađen sa specom. gRPC/Connect je odbačen zbog slabije podrške u browseru i KMP-u, a ručno pisani DTO-ovi na tri strane zbog neizbežnog razilaženja.
