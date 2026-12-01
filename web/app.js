const CONDITIONS = ["New", "Used", "Refurbished"];
const STATUSES = ["Active", "Completed"];

const $ = (id) => document.getElementById(id);
let currentAuctionId = null;
let pollTimer = null;

async function api(method, path, body) {
  const res = await fetch(path, {
    method,
    headers: body ? { "Content-Type": "application/json" } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  });
  const text = await res.text();
  const data = text ? JSON.parse(text) : null;
  if (!res.ok) {
    const causes = (data?.causes || []).map((c) => `${c.field}: ${c.message}`).join("; ");
    throw new Error([data?.message || `HTTP ${res.status}`, causes].filter(Boolean).join(" - "));
  }
  return data;
}

function show(text, ok = false) {
  const el = $("message");
  el.textContent = text;
  el.className = ok ? "ok" : "";
  el.hidden = false;
  clearTimeout(show.t);
  show.t = setTimeout(() => (el.hidden = true), 6000);
}

async function run(fn) {
  try {
    await fn();
  } catch (e) {
    show(e.message);
  }
}

const money = (n) => Number(n).toFixed(2);
const when = (t) => new Date(t).toLocaleString();

function li(text, onClick) {
  const el = document.createElement("li");
  el.textContent = text;
  if (onClick) {
    el.className = "clickable";
    el.onclick = onClick;
  }
  return el;
}

// ---- user ----
function currentUser() {
  return JSON.parse(localStorage.getItem("user") || "null");
}

function renderUser() {
  const u = currentUser();
  $("current-user").textContent = u ? `User: ${u.name} (${u.id.slice(0, 8)}…)` : "No user";
}

$("user-form").onsubmit = (e) =>
  run(async () => {
    e.preventDefault();
    const user = await api("POST", "/user", { name: e.target.name.value });
    localStorage.setItem("user", JSON.stringify(user));
    renderUser();
    e.target.reset();
    show("User created", true);
  });

// ---- auctions ----
async function loadAuctions() {
  const f = $("filter-form");
  const params = new URLSearchParams({ status: f.status.value });
  if (f.category.value) params.set("category", f.category.value);
  if (f.productName.value) params.set("productName", f.productName.value);

  const auctions = await api("GET", `/auctions?${params}`);
  const list = $("auction-list");
  list.replaceChildren();
  if (!auctions.length) list.append(li("No auctions found"));
  for (const a of auctions) {
    list.append(li(`${a.product_name} · ${a.category} · ${CONDITIONS[a.condition]}`, () => openAuction(a.id)));
  }
}

$("filter-form").onsubmit = (e) => run(async () => { e.preventDefault(); await loadAuctions(); });

$("auction-form").onsubmit = (e) =>
  run(async () => {
    e.preventDefault();
    const f = e.target;
    await api("POST", "/auctions", {
      product_name: f.product_name.value,
      category: f.category.value,
      description: f.description.value,
      condition: Number(f.condition.value),
    });
    f.reset();
    show("Auction created", true);
    await loadAuctions();
  });

// ---- detail ----
async function openAuction(id) {
  currentAuctionId = id;
  $("detail-section").hidden = false;
  await refreshDetail();
  clearInterval(pollTimer);
  pollTimer = setInterval(() => run(refreshDetail), 5000);
}

async function refreshDetail() {
  if (!currentAuctionId) return;
  const [auction, winner, bids] = await Promise.all([
    api("GET", `/auctions/${currentAuctionId}`),
    api("GET", `/auction/winner/${currentAuctionId}`),
    api("GET", `/bid/${currentAuctionId}`),
  ]);

  $("detail-title").textContent = auction.product_name;
  $("detail-info").textContent =
    `${auction.category} · ${CONDITIONS[auction.condition]} · ${STATUSES[auction.status]} · ${auction.description}`;

  $("winning-bid").textContent = winner.bid
    ? `${money(winner.bid.amount)} by ${winner.bid.user_id.slice(0, 8)}… at ${when(winner.bid.timestamp)}`
    : "None yet";

  const list = $("bid-list");
  list.replaceChildren();
  if (!bids.length) list.append(li("No bids yet"));
  for (const b of bids) {
    list.append(li(`${money(b.amount)} by ${b.user_id.slice(0, 8)}… at ${when(b.timestamp)}`));
  }
}

$("bid-form").onsubmit = (e) =>
  run(async () => {
    e.preventDefault();
    const user = currentUser();
    if (!user) throw new Error("Create a user first");
    await api("POST", "/bid", {
      user_id: user.id,
      auction_id: currentAuctionId,
      amount: Number(e.target.amount.value),
    });
    e.target.reset();
    show("Bid sent. It will show up in a few seconds.", true);
  });

renderUser();
run(loadAuctions);
