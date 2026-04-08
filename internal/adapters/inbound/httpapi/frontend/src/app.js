import {
  formatResponse,
  parseJsonSafely,
} from "./green-api.js";

const themeStorageKey = "green-api-theme";
const systemThemeMedia = window.matchMedia("(prefers-color-scheme: dark)");
const themeModes = new Set(["system", "light", "dark"]);

const elements = {
  messageChatId: document.querySelector("#messageChatId"),
  messageText: document.querySelector("#messageText"),
  fileChatId: document.querySelector("#fileChatId"),
  fileUrl: document.querySelector("#fileUrl"),
  fileName: document.querySelector("#fileName"),
  fileCaption: document.querySelector("#fileCaption"),
  response: document.querySelector("#response"),
  statusBadge: document.querySelector("#statusBadge"),
  themeHint: document.querySelector("#themeHint"),
  buttons: document.querySelectorAll("button[data-action]"),
  themeButtons: document.querySelectorAll("button[data-theme-mode]"),
};

const handlers = {
  async getSettings() {
    return callBackendAction("getSettings");
  },
  async getStateInstance() {
    return callBackendAction("getStateInstance");
  },
  async sendMessage() {
    return callBackendAction("sendMessage", {
      chatId: elements.messageChatId.value,
      message: elements.messageText.value,
    });
  },
  async sendFileByUrl() {
    return callBackendAction("sendFileByUrl", {
      chatId: elements.fileChatId.value,
      urlFile: elements.fileUrl.value,
      fileName: elements.fileName.value,
      caption: elements.fileCaption.value,
    });
  },
};

initializeThemeControls();

for (const button of elements.themeButtons) {
  button.addEventListener("click", () => {
    setThemeMode(button.dataset.themeMode);
  });
}

if (typeof systemThemeMedia.addEventListener === "function") {
  systemThemeMedia.addEventListener("change", handleSystemThemeChange);
} else {
  systemThemeMedia.addListener(handleSystemThemeChange);
}

for (const button of elements.buttons) {
  button.addEventListener("click", async () => {
    const action = button.dataset.action;
    const handler = handlers[action];

    if (!handler) {
      return;
    }

    setBusyState(true, `Calling backend for ${action}...`, "loading");

    try {
      const data = await handler();
      elements.response.value = formatResponse(data.method ?? action, data.data ?? data);
      setBusyState(false, `${action} completed`, "success");
    } catch (error) {
      const details = error?.response ?? {
        method: action,
        data: { message: error.message },
      };
      elements.response.value = formatResponse(
        details.method ?? action,
        details.data ?? details,
      );
      setBusyState(false, `${action} failed`, "error");
    }
  });
}

function setBusyState(isBusy, label, tone) {
  for (const button of elements.buttons) {
    button.disabled = isBusy;
  }

  elements.statusBadge.textContent = label;
  elements.statusBadge.className = `status status-${tone}`;
}

async function callBackendAction(action, payload) {
  const response = await fetch(`/api/methods/${action}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  });
  const rawBody = await response.text();
  const data = parseJsonSafely(rawBody);

  if (!response.ok) {
    const error = new Error(`Request failed with status ${response.status}.`);
    error.response = data;
    throw error;
  }

  return data;
}

function initializeThemeControls() {
  const currentMode = normalizeThemeMode(document.documentElement.dataset.themeMode);
  applyThemeMode(currentMode);
}

function setThemeMode(mode) {
  const nextMode = normalizeThemeMode(mode);

  try {
    if (nextMode === "system") {
      window.localStorage.removeItem(themeStorageKey);
    } else {
      window.localStorage.setItem(themeStorageKey, nextMode);
    }
  } catch {
    // Ignore storage failures and keep the in-memory theme state.
  }

  applyThemeMode(nextMode);
}

function applyThemeMode(mode) {
  const resolvedTheme = resolveTheme(mode);

  document.documentElement.dataset.themeMode = mode;
  document.documentElement.dataset.theme = resolvedTheme;
  document.documentElement.style.colorScheme = resolvedTheme;

  for (const button of elements.themeButtons) {
    button.setAttribute("aria-pressed", String(button.dataset.themeMode === mode));
  }

  if (elements.themeHint) {
    elements.themeHint.textContent = buildThemeHint(mode, resolvedTheme);
  }
}

function handleSystemThemeChange() {
  if (normalizeThemeMode(document.documentElement.dataset.themeMode) !== "system") {
    return;
  }

  applyThemeMode("system");
}

function normalizeThemeMode(mode) {
  return themeModes.has(mode) ? mode : "system";
}

function resolveTheme(mode) {
  if (mode === "system") {
    return systemThemeMedia.matches ? "dark" : "light";
  }

  return mode;
}

function buildThemeHint(mode, resolvedTheme) {
  const resolvedLabel = resolvedTheme === "dark" ? "темная" : "светлая";

  if (mode === "system") {
    return `Авто: используется ${resolvedLabel} тема системы`;
  }

  return `Выбрана ${resolvedLabel} тема`;
}
