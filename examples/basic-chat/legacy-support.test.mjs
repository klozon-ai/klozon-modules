import assert from "node:assert/strict";
import test from "node:test";
import { legacySupport } from "./legacy-support.mjs";

const request = body => new Request("https://site.example/api/v1/support/chat", {
  method: "POST", headers: { "Content-Type": "application/json", Authorization: "untrusted" },
  body: JSON.stringify(body),
});
const stream = () => new Response('event: sources\ndata: {"sources":[{"title":"FAQ","href":"/faq"}]}\n\nevent: delta\ndata: "ok"\n\nevent: done\ndata: {"id":"one"}\n\n',
  { headers: { "Content-Type": "text/event-stream" } });

test("2.1 answer uses only the public payload and legacy source shape", async () => {
  const handler = legacySupport({ publicOrigin: "https://api.example", fetch(url, init) {
    assert.equal(url.href, "https://api.example/api/v1/ai/chat");
    assert.deepEqual(JSON.parse(init.body), { message: "question", lang: "en" });
    assert.equal(new Headers(init.headers).has("authorization"), false);
    return stream();
  } });
  const response = await handler(request({ action: "answer", message: "question", lang: "en",
    previous: "private", channel: "direct", measure: true }));
  assert.match(await response.text(), /"name":"FAQ","href":"\/faq".*"workflow":false/);
  for (const fields of [{action:"lead"}, {action:"plan"}, {action:"other"}, {sessionId:"123"}, {workflow:"other"}]) {
    assert.ok((await handler(request({message:"question", ...fields}))).status >= 400);
  }
});
test("business mappings never downgrade to anonymous answers", async () => {
  const handler = legacySupport({ actions: { plan: stream, lead: () => Response.json({ok:true}) } });
  assert.equal((await handler(request({action:"answer"}))).status, 403);
  assert.equal((await handler(request({action:"lead"}))).status, 400);
  assert.equal((await handler(request({action:"lead", consent:true}))).status, 200);
  assert.match(await (await handler(request({action:"plan"}))).text(), /"workflow":true/);
  assert.throws(() => legacySupport({publicOrigin:"https://api.example", actions:{}}));
});
