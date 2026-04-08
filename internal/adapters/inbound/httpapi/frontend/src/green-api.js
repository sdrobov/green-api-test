export function formatResponse(methodName, data) {
  return JSON.stringify(
    {
      method: methodName,
      data,
    },
    null,
    2,
  );
}

export function parseJsonSafely(rawBody) {
  if (!rawBody) {
    return {};
  }

  try {
    return JSON.parse(rawBody);
  } catch {
    return { raw: rawBody };
  }
}
