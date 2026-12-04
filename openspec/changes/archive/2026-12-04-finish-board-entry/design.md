## Context

Onboarding begins on the localhost hostname. Its browser session cookie stays with that host when the user follows the FYI to the HTTPS hostname.

## Goals / Non-Goals

Give users a concrete recovery command and a sample prompt they can paste into their agent. Use the existing local reviewer credential and single-use review link to enter the preferred origin.

## Decisions

Print the existing quickstart command with the demo and browser disabled. The command mints a fresh review link from the current preferences. Reuse the same copy control and prompt in the review shell and the first-post card.

## Risks / Trade-offs

Opening the domain in a new browser session requires a terminal command once. Draft recovery remains on the hostname where the user wrote the drafts.
