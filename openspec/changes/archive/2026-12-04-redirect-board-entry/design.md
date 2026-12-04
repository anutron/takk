## Context

Onboarding and CLI output can advertise the board origin while one-use links already address `/decide` directly.

## Goals / Non-Goals

Both browser entry URLs lead to the existing data-free review shell. Access to board data continues through the existing authenticated API.

## Decisions

Register exact GET patterns for both aliases. Send a temporary redirect to an origin-relative location and preserve the original query. Use the existing no-store and no-referrer headers on the redirect.

## Risks / Trade-offs

An overly broad path pattern could redirect unknown URLs. Handler tests cover exact matching and method restrictions, and an end-to-end test follows the redirect against the CLI server.
