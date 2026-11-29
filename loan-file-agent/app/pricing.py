"""Per-model token prices, used to show the cost of each document read.

Source: the `claude-api` skill's "Current Models" table (cached 2026-11-03), read 2026-11-29.
claude-haiku-5-5: USD 0.10 per million input tokens, USD 0.50 per million output tokens,
for prompts up to 100K tokens (USD 0.50 / 2.50 beyond; one document read stays far below that).
Check the current price list before quoting these numbers outside the workshop.
"""

PRICES = {  # model id: (USD per million input tokens, USD per million output tokens)
    "claude-haiku-5-5": (0.10, 0.50),
}


def cost_usd(model, input_tokens: int, output_tokens: int):
    """USD cost of one call, or None if the model's price is unknown (UI shows 'n/a')."""
    if model not in PRICES:
        return None
    p_in, p_out = PRICES[model]
    return round((input_tokens * p_in + output_tokens * p_out) / 1_000_000, 6)
