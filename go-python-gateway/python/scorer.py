"""Deterministic transaction risk scoring; no external dependencies."""
import re

FIELDS = {"transaction_id", "amount_cents", "country", "home_country", "device_trusted"}


def score(transaction):
    if not isinstance(transaction, dict) or set(transaction) != FIELDS:
        raise ValueError("expected transaction_id, amount_cents, country, home_country, device_trusted")
    identifier = transaction["transaction_id"]
    amount = transaction["amount_cents"]
    if not isinstance(identifier, str) or not re.fullmatch(r"[A-Za-z0-9_-]{1,64}", identifier):
        raise ValueError("invalid transaction_id")
    if type(amount) is not int or not 1 <= amount <= 100_000_000:
        raise ValueError("amount_cents must be an integer between 1 and 100000000")
    for field in ("country", "home_country"):
        if not isinstance(transaction[field], str) or not re.fullmatch(r"[A-Z]{2}", transaction[field]):
            raise ValueError(f"{field} must be a two-letter uppercase country code")
    if type(transaction["device_trusted"]) is not bool:
        raise ValueError("device_trusted must be boolean")

    points, reasons = 0, []
    if amount >= 100_000:
        points += 40
        reasons.append("high_amount")
    if transaction["country"] != transaction["home_country"]:
        points += 30
        reasons.append("cross_border")
    if not transaction["device_trusted"]:
        points += 30
        reasons.append("untrusted_device")
    decision = "block" if points >= 80 else "review" if points >= 40 else "approve"
    return {"transaction_id": identifier, "risk_score": points, "decision": decision,
            "reasons": reasons, "rule_version": "1.0"}
