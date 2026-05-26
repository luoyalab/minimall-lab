# ADR 0001: Service Architecture

## Status

Accepted.

## Context

The project needs to be small enough to study, but realistic enough to model production microservice concerns.

## Decision

- Use Gin only at the external API gateway.
- Use generated gRPC/protobuf contracts for internal service calls.
- Use etcd leases for service discovery.
- Use MySQL logical databases for service-owned data.
- Use NATS for async domain events.
- Use the transactional outbox pattern for durable event publishing.
- Use JSON structured logs with trace propagation.

## Consequences

- The service boundaries are explicit and testable.
- Local development requires more infrastructure than a toy monolith.
- The project can evolve toward Kubernetes, OpenTelemetry, and stronger database migrations without changing the core boundaries.
