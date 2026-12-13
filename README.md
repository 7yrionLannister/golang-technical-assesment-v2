# golang-technical-assesment-v2

## Overview
This is a Golang-based microservice designed to report the energy consumption of a set of electricity meters.

## Prerequisites
- Go 1.24.x
- Docker

## Configuration

[.env.example](.env.example) contains example variables which you can use to start the service locally.

## Running the application

### Local development

To run the application locally, you can use the following commands:
```bash
make docker-up
make run
```

This will start the application on `localhost:8181`.

You can check [the API specification file](./internal/interface/api/spec/openapi.yaml) to know how to interact with the API.
Whenever you change the OpenAPI specification files or the interfaces mocked with counterfeiter you have to run the following command to have the generated code be up-to-date.

```bash
make generate
```

## Testing

Run the tests using:
```sh
make test
```

Repository integration tests run against an isolated schema in Postgres. Start the database and set `TEST_DATABASE_URL` to enable them:
```sh
make docker-up
TEST_DATABASE_URL="postgres://dev-user:dev-password@localhost:5432/meters?sslmode=disable" \
  go test ./internal/application/repository -run PostgresIntegration
```

<!-- TODO: k6 integration tests -->
