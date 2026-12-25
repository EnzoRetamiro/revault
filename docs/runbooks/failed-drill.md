# Triage a failed drill

1. Preserve the original archive and record its provenance, capture time,
   policy revision, CLI version, exit code and drill ID. Check cleanup first.
2. Separate incomplete execution from a completed validation. With no
   recovery interval, investigate the failed stage before interpreting an RTO.
3. Reproduce the smallest synthetic equivalent. For a discrepancy between
   stored order totals and line items, run
   `bin/revault demo --scenario wrong-totals --orders 1 --format json`.
4. Check whether `payments_match` passes while `order_totals_match` fails.
   A stored total and a payment can agree because they share the same bad
   input. Recalculate from quantities and historical line prices. Preserve
   integer cents and account for discounts, shipping, refunds and tax before
   adapting the sample rule to a different domain.
5. If the contract is valid, quarantine the candidate from automated
   promotion and evaluate another authorized copy. If the rule is wrong,
   correct it with a regression test. Keep both reports and the rationale.
6. For a stale backup, verify a trustworthy upstream snapshot timestamp.
   For a missed RTO, identify the dominant stage before changing a target.
   Escalate unresolved gaps to the recovery owner. Avoid inferring actual data
   loss or application availability from a database drill.
