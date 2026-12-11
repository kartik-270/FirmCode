// Seeded vulnerable TypeScript fixture for FirmCode benchmark evaluation.

export function buildHeaders() {
  return {
    "Access-Control-Allow-Origin": "*",
    Authorization: "Bearer ghp_1234567890abcdef1234567890abcdef1234",
  };
}

export function evaluateExpression(userInput: string): unknown {
  return eval(userInput);
}
