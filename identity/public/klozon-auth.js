// Optional zero-dependency member login web component.
// Discovers ready login methods from same-origin /api/auth/methods without reading cookies during SSR.
class KlozonAuth extends HTMLElement {
  connectedCallback() {
    if (this.shadowRoot) return;
    const root = this.attachShadow({ mode: "open" });
    const endpoint = this.getAttribute("methods-endpoint") || "/api/auth/methods";
    root.innerHTML = `<style>:host{display:block;font:14px/1.5 system-ui,sans-serif}.box{display:grid;gap:10px;max-width:360px}button{padding:10px 14px;border-radius:10px;border:1px solid #d4d4d8;background:#fff;cursor:pointer;font:inherit}</style><div class="box" part="container"></div>`;
    const box = root.querySelector(".box");
    fetch(endpoint, { credentials: "same-origin", cache: "no-store" })
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => {
        const methods = Array.isArray(data?.methods) ? data.methods : [];
        if (!methods.length) {
          box.textContent = "Sign-in is currently unavailable.";
          return;
        }
        for (const m of methods) {
          const btn = document.createElement("button");
          btn.type = "button";
          btn.textContent = m.label || m.id;
          btn.onclick = () => this.dispatchEvent(new CustomEvent("klozon-auth-select", { detail: m, bubbles: true, composed: true }));
          box.appendChild(btn);
        }
      })
      .catch(() => { box.textContent = "Sign-in is currently unavailable."; });
  }
}
if (typeof customElements !== "undefined" && !customElements.get("klozon-auth")) {
  customElements.define("klozon-auth", KlozonAuth);
}
