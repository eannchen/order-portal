# PORTAL-101 · Clarify the outcome of a repeat cancellation

| Field | Value |
| --- | --- |
| Issue type | Story |
| Status | To Do |

## User story

As a customer, I want to know whether my order is already cancelled when I submit another cancellation request, so I know whether to expect a delivery or take further action.

## Customer report

> I had my order open in two tabs. I cancelled it in one, then went back to the other tab, where it still showed as pending. I clicked **Cancel order** there and saw “Order cannot be cancelled.” Did my cancellation go through, or is my order still coming?

## Steps to reproduce

1. Open the same pending order in two browser tabs.
2. In the first tab, click **Cancel order** and confirm the page shows **Cancelled**.
3. Switch to the second tab without refreshing and click **Cancel order**.

**Observed:** The second tab shows “Order cannot be cancelled” even though the order was already cancelled.

## Acceptance criteria

- When a customer submits a cancellation request for an already cancelled order, the page clearly confirms that the order is cancelled.
- Submitting another request leaves the original cancellation in place.
- A cancellation request for a shipped order is rejected, and the order remains shipped.
