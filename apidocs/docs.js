// The page: Scalar on this service's OpenAPI, calling this service only.
// It is served as <base>/v1/docs, where base is empty or a proxy's prefix.
const base = location.pathname.replace(/\/v1\/docs\/?$/, "");

// Beside the UI, on the same origin: calls are tried with the token of who is signed in there,
// and the page has the same theme.
function signedIn() {
  const pasted = sessionStorage.getItem("cedana.token");
  if (pasted) return pasted;
  const user = Object.keys(sessionStorage).find((key) => key.startsWith("oidc.user:"));
  return user ? JSON.parse(sessionStorage.getItem(user)).access_token : "";
}
const theme = localStorage.getItem("cedana-ui-theme") ?? "system";

Scalar.createApiReference("#docs", {
  url: "docs/openapi.json",
  servers: [{ url: location.origin + base }],
  authentication: {
    preferredSecurityScheme: "token",
    securitySchemes: { token: { token: signedIn() } },
  },
  theme: "none",
  withDefaultFonts: false,
  ...(theme === "system" ? {} : { darkMode: theme === "dark" }),
  operationTitleSource: "summary",
  defaultHttpClient: { targetKey: "shell", clientKey: "curl" },
  hideModels: true,
  documentDownloadType: "json",
  // What reaches Scalar's own services, or hands the page to an AI's.
  telemetry: false,
  hideOpenInAiLinks: true,
  hideClientButton: true,
  showDeveloperTools: "never",
  agent: { disabled: true },
  mcp: { disabled: true },
});
