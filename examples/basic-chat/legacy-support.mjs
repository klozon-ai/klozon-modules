// Server only. Mount explicitly before the generic /api proxy.
import { legacyChatResponse } from "@klozon-ai/ai-chat";

const reject = status => new Response(null, { status, headers: { "Cache-Control": "no-store" } });
const publicFields = new Set(["action", "channel", "measure", "message", "lang", "previous"]);

// Choose exactly one policy per site. A business site supplies its own authorized
// handlers and never sends a failed or unmapped request to public chat.
export function legacySupport({ publicOrigin, actions, fetch: send = globalThis.fetch }) {
  if (Boolean(publicOrigin) === Boolean(actions)) throw new Error("Choose one support policy");
  const target = publicOrigin && new URL("/api/v1/ai/chat", publicOrigin);
  if (target && (target.username || target.password ||
      !(target.protocol === "https:" || (target.protocol === "http:" &&
        ["localhost", "127.0.0.1", "[::1]"].includes(target.hostname))))) {
    throw new Error("Expected a trusted HTTPS or loopback API origin");
  }
  return async request => {
    if (request.method !== "POST") return reject(405);
    const url = new URL(request.url);
    if (url.search || url.pathname !== "/api/v1/support/chat") return reject(404);
    if (request.headers.has("origin") && request.headers.get("origin") !== url.origin) return reject(403);
    if (!/^application\/json(?:\s*;|$)/i.test(request.headers.get("content-type") || "")) return reject(415);
    let body;
    try {
      const bytes = new Uint8Array(12000);
      let size = 0;
      for await (const chunk of request.body) {
        if (size + chunk.length > bytes.length) return reject(413);
        bytes.set(chunk, size);
        size += chunk.length;
      }
      body = JSON.parse(new TextDecoder().decode(bytes.subarray(0, size)));
    } catch { return reject(400); }
    if (!body || typeof body !== "object" || Array.isArray(body)) return reject(400);
    const { action = "answer", message, lang } = body;
    if (typeof action !== "string" || !["answer", "plan", "lead", "feedback", "handoff"].includes(action)) return reject(400);
    if (target) {
      if (action !== "answer" || Object.keys(body).some(key => !publicFields.has(key))) return reject(403);
      if (typeof message !== "string" || !message.trim() ||
          (lang !== undefined && lang !== "zh" && lang !== "en")) return reject(400);
      // Old previous/channel/measure values are never forwarded to public chat.
      const response = await send(target, {
        method: "POST", credentials: "omit", redirect: "error", signal: request.signal,
        headers: { "Content-Type": "application/json", Accept: "text/event-stream" },
        body: JSON.stringify({ message, lang }),
      });
      return legacyChatResponse(response, false);
    }
    if (!Object.hasOwn(actions, action) || typeof actions[action] !== "function") return reject(403);
    if (action === "lead" && body.consent !== true) return reject(400);
    const response = await actions[action](body, request.signal);
    if (action === "answer" || action === "plan") return legacyChatResponse(response, true);
    return response; // Site handler owns authorization, validation and the legacy JSON receipt.
  };
}
