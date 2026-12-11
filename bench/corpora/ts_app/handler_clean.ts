// Known-clean TypeScript fixture for FirmCode false-positive evaluation.

const ALLOWED_ORIGIN = process.env.ALLOWED_ORIGIN ?? "https://app.firmcode.dev";

export function buildHeaders(token: string) {
  return {
    "Access-Control-Allow-Origin": ALLOWED_ORIGIN,
    Authorization: `Bearer ${token}`,
  };
}

export function parsePayload(raw: string): unknown {
  return JSON.parse(raw);
}
