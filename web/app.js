// This page is scoped to one order.
const orderURL = "/api/orders/ORD-1001";
const orderStatus = document.querySelector("#order-status");
const orderHeading = document.querySelector("#order-heading");
const orderDescription = document.querySelector("#order-description");
const cancelButton = document.querySelector("#cancel-order");
const checkButton = document.querySelector("#check-status");
const notice = document.querySelector("#notice");

const dateFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "medium",
});

// Keep the customer-facing copy for each status together.
const orderLabels = {
  pending: {
    status: "Pending",
    heading: "Manage cancellation",
    description: "You can cancel your order before it ships.",
  },
  shipped: {
    status: "Shipped",
    heading: "Order shipped",
    description: "This order has already shipped.",
  },
  cancelled: {
    status: "Cancelled",
    heading: "Order cancelled",
    description: "",
  },
};

// An undefined status means the page needs to fetch or recheck the order.
let displayedStatus;

// Only show actions that apply to the latest confirmed order status.
function renderActions({ busy = false } = {}) {
  cancelButton.hidden = displayedStatus !== "pending";
  cancelButton.disabled = busy;
  checkButton.hidden = displayedStatus !== undefined;
  checkButton.disabled = busy;
}

// Update the badge, heading, and description from the same API response.
function renderOrder(order) {
  if (!Object.hasOwn(orderLabels, order.status)) {
    throw new Error("Unexpected order status");
  }

  const { status, heading, description } = orderLabels[order.status];
  const descriptionText = order.status === "cancelled" && order.cancelledAt
    ? `Cancelled on ${dateFormat.format(new Date(order.cancelledAt))}.`
    : description;

  displayedStatus = order.status;
  orderStatus.textContent = status;
  orderStatus.dataset.status = order.status;
  orderHeading.textContent = heading;
  orderDescription.textContent = descriptionText;
}

// Clear the previous status because it may be stale after a failed request.
function showError(message) {
  displayedStatus = undefined;
  delete orderStatus.dataset.status;
  orderStatus.textContent = "Status unconfirmed";
  orderHeading.textContent = "Manage cancellation";
  orderDescription.textContent = "";
  notice.textContent = message;
}

// Use the same request and response handling for cancellation and status checks.
async function requestOrder(url, method = "GET") {
  renderActions({ busy: true });

  // Keep the response so the error message can distinguish a network failure from unreadable JSON.
  let response;
  try {
    // Read the current order state without reusing a cached response.
    response = await fetch(url, { method, cache: "no-store" });
    const result = await response.json();

    // Fetch resolves for HTTP errors, which can still carry a customer-facing message.
    if (response.ok) {
      renderOrder(result);
      notice.textContent = "";
    } else {
      showError(result?.message || "The request failed.");
    }
  } catch {
    showError(response ? "Couldn’t read the server response." : "Couldn’t reach the order service.");
  } finally {
    renderActions();
  }
}

// Fetch the order on page load or when the customer checks its status.
function loadOrder() {
  return requestOrder(orderURL);
}

// Submit a cancellation for the order displayed on this page.
function cancelOrder() {
  return requestOrder(`${orderURL}/cancel`, "POST");
}

cancelButton.addEventListener("click", cancelOrder);
checkButton.addEventListener("click", loadOrder);
loadOrder();
