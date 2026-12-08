# Architecture

## Scope

A Go starter that validates draft, review, approval, rework, and archive transitions. It does not store documents, users, or signatures.

## Design

The starter keeps domain logic in a small library and exposes a deterministic command-line example. Inputs and validation are explicit; no external service or credential is required.

## Production considerations

Before adapting this prototype for production, define persistence, authentication, observability, operational limits, threat model, and integration tests for the target environment.
