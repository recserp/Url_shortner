const form = document.getElementById("shorten-form");
const urlInput = document.getElementById("long-url");
const submitBtn = document.getElementById("submit-btn");
const btnLabel = submitBtn.querySelector(".btn-label");
const errorBox = document.getElementById("error-box");
const resultBox = document.getElementById("result-box");
const resultStatus = document.getElementById("result-status");
const resultOriginal = document.getElementById("result-original");
const resultShortLink = document.getElementById("result-short-link");
const copyBtn = document.getElementById("copy-btn");
const openBtn = document.getElementById("open-btn");
const historyList = document.getElementById("history-list");
const linksCount = document.getElementById("links-count");

let currentShortURL = "";

function showError(message) {
  errorBox.textContent = message;
  errorBox.classList.remove("hidden");
}

function clearError() {
  errorBox.textContent = "";
  errorBox.classList.add("hidden");
}

function setLoading(isLoading) {
  submitBtn.disabled = isLoading;
  btnLabel.textContent = isLoading ? "Shortening..." : "Shorten";
}

function showResult(data) {
  currentShortURL = data.short_url;
  resultStatus.textContent = data.existed ? "Already existed" : "Created";
  resultStatus.classList.toggle("existed", Boolean(data.existed));
  resultOriginal.textContent = data.long_url;
  resultOriginal.title = data.long_url;
  resultShortLink.textContent = data.short_url;
  resultShortLink.href = data.short_url;
  openBtn.href = data.short_url;
  copyBtn.textContent = "Copy";
  resultBox.classList.remove("hidden");
}

async function copyToClipboard(text, buttonEl) {
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    const temp = document.createElement("textarea");
    temp.value = text;
    temp.style.position = "fixed";
    temp.style.opacity = "0";
    document.body.appendChild(temp);
    temp.select();
    document.execCommand("copy");
    document.body.removeChild(temp);
  }

  const originalLabel = buttonEl.textContent;
  buttonEl.textContent = "Copied!";
  setTimeout(() => {
    buttonEl.textContent = originalLabel;
  }, 1500);
}

function renderHistory(items) {
  linksCount.textContent = String(items.length);
  historyList.innerHTML = "";

  if (!items.length) {
    const empty = document.createElement("p");
    empty.className = "empty-state";
    empty.textContent = "No links shortened yet. Your links will appear here.";
    historyList.appendChild(empty);
    return;
  }

  for (const item of items) {
    const row = document.createElement("div");
    row.className = "history-item";

    const urlsCol = document.createElement("div");
    urlsCol.className = "history-item-urls";

    const shortLink = document.createElement("a");
    shortLink.className = "history-short";
    shortLink.href = item.short_url;
    shortLink.target = "_blank";
    shortLink.rel = "noopener noreferrer";
    shortLink.textContent = item.short_url;

    const longText = document.createElement("p");
    longText.className = "history-long";
    longText.title = item.long_url;
    longText.textContent = item.long_url;

    urlsCol.appendChild(shortLink);
    urlsCol.appendChild(longText);

    const copyItemBtn = document.createElement("button");
    copyItemBtn.type = "button";
    copyItemBtn.className = "btn btn-outline";
    copyItemBtn.textContent = "Copy";
    copyItemBtn.addEventListener("click", () => copyToClipboard(item.short_url, copyItemBtn));

    row.appendChild(urlsCol);
    row.appendChild(copyItemBtn);
    historyList.appendChild(row);
  }
}

async function loadHistory() {
  try {
    const res = await fetch("/api/urls");
    if (!res.ok) return;
    const data = await res.json();
    if (Array.isArray(data)) {
      renderHistory(data);
    }
  } catch (err) {
    console.error("Failed to load links:", err);
  }
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  clearError();

  const rawURL = urlInput.value.trim();
  if (!rawURL) {
    showError("Please enter a URL to shorten.");
    urlInput.focus();
    return;
  }

  setLoading(true);
  try {
    const res = await fetch("/api/shorten", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ long_url: rawURL }),
    });

    const data = await res.json();
    if (!res.ok) {
      showError(data.error || "Something went wrong. Please try again.");
      return;
    }

    showResult(data);
    urlInput.value = "";
    await loadHistory();
  } catch {
    showError("Could not connect to the backend server. Make sure the Go server is running.");
  } finally {
    setLoading(false);
  }
});

copyBtn.addEventListener("click", () => {
  if (currentShortURL) {
    copyToClipboard(currentShortURL, copyBtn);
  }
});

loadHistory();
