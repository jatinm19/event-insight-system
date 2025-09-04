// Centralized API request utility

const buildQueryString = (query) => {
  if (!query) return "";
  const params = new URLSearchParams();
  Object.entries(query).forEach(([k, v]) => {
    if (v === undefined || v === null) return;
    params.append(k, String(v));
  });
  const qs = params.toString();
  return qs ? `?${qs}` : "";
};

export async function apiRequest({
  url,
  method = "GET",
  query,
  body,
  headers,
  timeoutMs = 6000,
}) {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), timeoutMs);

  const init = {
    method,
    headers: {
      "Content-Type": "application/json",
      ...(headers || {}),
    },
    signal: controller.signal,
  };

  if (body !== undefined && body !== null) {
    init.body = typeof body === "string" ? body : JSON.stringify(body);
  }

  const fullUrl = `${url}${buildQueryString(query)}`;

  try {
    const res = await fetch(fullUrl, init);
    const isJson = (res.headers.get("content-type") || "").includes(
      "application/json"
    );
    const data = isJson ? await res.json() : await res.text();

    if (!res.ok) {
      const message =
        isJson && data && data.error
          ? data.error
          : res.statusText || "Request failed";
      const err = new Error(message);
      err.status = res.status;
      err.data = data;
      throw err;
    }

    return data;
  } finally {
    clearTimeout(timeout);
  }
}
