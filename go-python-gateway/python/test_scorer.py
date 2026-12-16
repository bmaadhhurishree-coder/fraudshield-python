import unittest

from scorer import score


class ScoringTests(unittest.TestCase):
    def setUp(self):
        self.tx = dict(transaction_id="tx-1", amount_cents=1000,
                       country="US", home_country="US", device_trusted=True)

    def test_approve(self):
        self.assertEqual(score(self.tx)["decision"], "approve")
        self.assertEqual(score(self.tx)["risk_score"], 0)

    def test_review_boundary(self):
        self.tx["amount_cents"] = 100_000
        self.assertEqual(score(self.tx)["decision"], "review")
        self.assertEqual(score(self.tx)["risk_score"], 40)

    def test_block(self):
        self.tx.update(amount_cents=200_000, country="CA", device_trusted=False)
        result = score(self.tx)
        self.assertEqual(result["decision"], "block")
        self.assertEqual(result["risk_score"], 100)
        self.assertEqual(len(result["reasons"]), 3)

    def test_invalid_values(self):
        for update in ({"amount_cents": True}, {"amount_cents": -1},
                       {"country": "usa"}, {"device_trusted": "true"},
                       {"transaction_id": ""}, {"extra": 1}):
            with self.subTest(update=update), self.assertRaises(ValueError):
                score({**self.tx, **update})

    def test_missing_field(self):
        del self.tx["country"]
        with self.assertRaises(ValueError):
            score(self.tx)


if __name__ == "__main__":
    unittest.main()
