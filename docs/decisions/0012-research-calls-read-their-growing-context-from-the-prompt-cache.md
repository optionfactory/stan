# 0012. Research calls read their growing context from the prompt cache

Status: accepted

## Context

A research call is one request in which the model searches and reads pages on Anthropic's
servers, step after step. Every step reads the whole conversation again: the brief, the
task, and every search result and page read so far. The first real call (see 0011) took 14
steps and was billed 353,731 input tokens with no cache reads. At pay-as-you-go prices for
Claude Opus 5.5 that is about 1.6 USD a call and about 34 USD a week for a brief of 20
points, above the weekly budget of 50 USD once the number of searches goes up.

## Decision

Every research call carries the top-level cache marker (`cache_control` of type
`ephemeral`), which the API moves to the last cacheable block at each step, so each step
reads the previous steps from the cache and pays the full input price only for what is new.
The same call also allows 15 web searches and 15 web fetches instead of 10, and caps each
fetched page at 8,000 tokens instead of 20,000.

Measured on the same topic and dates as 0011 (one call, 11 steps): 24 uncached input
tokens, 211,794 tokens read from the cache, 40,685 written to it, 6,435 output tokens, 8
searches and 10 fetches. That is about 0.45 USD at pay-as-you-go prices, against 1.6 USD
without the cache, and it returned 5 news items inside the week against 3.

## Consequences

- A week of 20 research calls and one synthesis costs about 10 USD at pay-as-you-go
  prices, which leaves room for more searches or more points in the brief within the
  budget.
- The cache lives five minutes. A step that comes more than five minutes after the
  previous one pays the context again; in the measured call no step did.
- Anything that changes the system prompt or the tool list between steps would break the
  cache. Both are fixed for the whole call.
- A page longer than 8,000 tokens is read only in part. If reports start missing facts
  that sit deep in long official documents, this limit is the first to raise.
