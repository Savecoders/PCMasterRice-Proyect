# Orders

The transactional outbox slice in Phase 1 will introduce the first order use case. Keep dependencies pointing inward:

- `domain/`: order invariants, state transitions, and domain events.
- `application/`: use cases and the ports they consume.
- `infrastructure/`: PostgreSQL and external service adapters.

Phase 0 does not define an order model or connect to PostgreSQL, RabbitMQ, or Stripe.
