// Embeddable, dependency-free support client. All site data comes from attributes and the configured endpoint.
const style = `
:host{--blue:var(--chat-accent,#1548be);--ink:#202124;--muted:#646970;--line:#e4e5e8;--paper:#fff;--tint:#f6f6f7;--bubble:#f0f0f1;--link:var(--blue);color-scheme:light;position:fixed;right:22px;bottom:max(20px,env(safe-area-inset-bottom));z-index:1000;font:14px/1.6 system-ui,sans-serif;color:var(--ink);text-align:left;letter-spacing:normal}
*{box-sizing:border-box} [hidden]{display:none!important}
button,input,textarea,select{font:inherit;color:inherit}button{background:none;border:0;cursor:pointer;padding:0}button:disabled{cursor:default;opacity:.45}
button:hover:not(:disabled),a:hover{filter:brightness(.9)}button:focus-visible,a:focus-visible{outline:2px solid var(--link);outline-offset:2px}
.launch{float:right;display:flex;align-items:center;justify-content:center;gap:9px;color:white;background:var(--blue);box-shadow:0 5px 20px #08235830;border-radius:28px;height:52px;min-width:52px;padding:0 18px;font-weight:600}
.launch[aria-expanded=true]{padding:0}
svg{height:20px;width:20px;display:block;flex:none}
section{position:absolute;bottom:66px;right:0;display:flex;flex-direction:column;width:min(402px,calc(100vw - 32px));height:min(674px,calc(100dvh - 110px));background:var(--paper);border-radius:20px;box-shadow:0 12px 48px #0000001f,0 2px 8px #0000000a;overflow:hidden;border:1px solid var(--line)}
header{display:flex;align-items:center;gap:6px;padding:13px 14px 13px 18px;background:var(--chat-header-bg,var(--paper));color:var(--chat-header-color,var(--ink));border-bottom:1px solid var(--line)}
header strong{font-size:16px;font-weight:600;flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
header button{padding:8px;border-radius:10px;opacity:.75}header button:hover{background:var(--tint);opacity:1}
.mark{display:grid;place-items:center;width:30px;height:30px;margin-right:3px;background:#fff;color:var(--blue);border-radius:9px}.mark img{width:25px;height:25px;object-fit:contain}
main{overflow:auto;overscroll-behavior:contain;flex:1;scrollbar-width:thin;padding:20px;overflow-wrap:anywhere}
.intro{padding:10px 0 26px}
h2{font-size:23px;line-height:1.4;letter-spacing:-.6px;margin:0 0 9px}
p{margin:0} .intro p,small,.hint{color:var(--muted)}small{font-size:12px}
.suggest{display:flex;width:100%;align-items:center;text-align:left;gap:10px;justify-content:space-between;padding:11px 14px;margin-top:9px;border:1px solid var(--line);border-radius:12px}
.suggest:hover,.tools button:hover{background:var(--tint)}.suggest svg{color:var(--muted);width:16px}
nav,.tools,.links{display:flex;gap:8px;flex-wrap:wrap}
nav{padding:10px 16px}nav button{padding:5px 12px;background:var(--paper);border:1px solid var(--line);border-radius:18px;color:var(--ink);font-size:13px}
nav button:hover{background:var(--tint)}
nav button[aria-pressed=true]{background:var(--tint);border-color:var(--link);color:var(--link)}
.user{margin:0 0 22px auto;background:var(--chat-user-bg,var(--bubble));color:var(--chat-user-color,var(--ink));border-radius:18px 18px 6px 18px;width:fit-content;max-width:86%;padding:10px 15px;font-size:15px;white-space:pre-wrap}
article{margin-bottom:24px}article strong{display:block;font-size:13px;font-weight:600;color:var(--muted);margin-bottom:5px}
article p{white-space:pre-wrap;line-height:1.8;font-size:15px}
article code{padding:2px 4px;background:var(--tint);border-radius:4px;font:13px/1.7 ui-monospace,monospace}summary{cursor:pointer;list-style:none;display:flex;align-items:center;gap:6px;padding:3px 0}summary::-webkit-details-marker{display:none}
summary:after{content:"";width:5px;height:5px;border:solid currentColor;border-width:0 1px 1px 0;transform:translateY(-1px) rotate(45deg)}
details[open] summary:after{transform:translateY(1px) rotate(225deg)}
.mode-note{padding:12px 0;line-height:1.75;color:var(--muted)}
.busy:after{content:"";display:inline-block;width:7px;height:15px;margin-left:4px;vertical-align:middle;background:var(--blue);animation:blink 1s infinite alternate}
@keyframes blink{to{opacity:.2}}@media(prefers-reduced-motion:reduce){.busy:after{animation:none}}
.links{gap:6px;margin-top:13px}.links:empty,.tools:empty{display:none}
.links a{max-width:100%;font-size:12px;color:var(--muted);text-decoration:none;padding:3px 9px;border-radius:7px;background:var(--tint)}
.links a:hover,.tools button:hover,summary:hover{color:var(--link)}
.tools{align-items:baseline;gap:14px;margin-top:10px;font-size:12px;color:var(--muted)}
.tools button{padding:3px 0;display:inline-flex;align-items:center;gap:5px}.tools svg{width:14px;height:14px}
form{margin:1px 15px 0;border:1px solid var(--line);border-radius:15px;padding:10px 11px;background:var(--paper)}
form:focus-within{border-color:var(--muted);box-shadow:0 1px 5px #0000000a}
.entry{display:flex;align-items:flex-end;gap:6px}
textarea{flex:1;min-width:0;resize:none;outline:0;background:none;line-height:22px;padding:6px 2px;border:none;max-height:106px}
.send{display:grid;place-items:center;background:var(--blue);color:white;min-width:34px;height:34px;border-radius:11px}
.send:disabled{background:var(--muted);opacity:.4}
.contact{display:grid;gap:9px;margin-bottom:12px;font-size:13px;max-height:35dvh;overflow:auto}
select,input[type=email]{width:100%;padding:6px;background:var(--paper);border:1px solid var(--line);border-radius:7px}
footer{padding:7px 10px 11px;font-size:11px;text-align:center;color:var(--muted)}
@media(max-width:520px){:host{right:12px;bottom:max(12px,env(safe-area-inset-bottom))}section{position:fixed;inset:0;width:100vw;height:100dvh;border-radius:0;border:none;padding-bottom:env(safe-area-inset-bottom)}header{padding-top:max(14px,env(safe-area-inset-top))}textarea,input[type=email],select{font-size:16px}.launch[aria-expanded=true]{display:none}}
:host([theme=dark]),:host-context([data-theme=dark]){color-scheme:dark;--paper:#1c1d20;--ink:#f1f1f2;--muted:#b3b5ba;--tint:#292a2e;--line:#3c3d42;--bubble:#35363a;--link:var(--chat-accent-dark,#a9c7ff)}
`;
const svg=path=>'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="'+path+'"/></svg>';
const close=svg("M6 6l12 12M18 6 6 18");
const chat=svg("M4 4h16v13H9l-5 4zM8 9h8m-8 4h5");
const arrow=svg("M5 12h14m-6-6 6 6-6 6");
const send=svg("M12 20V4m-7 7 7-7 7 7");
const stop=svg("M6 6h12v12H6z");

async function readStream(response,onEvent){
  if(!response.ok || !response.headers.get("content-type")?.includes("text/event-stream"))throw Error(String(response.status));
  const reader=response.body.pipeThrough(new TextDecoderStream()).getReader();
  let buffer="";
  try{
    while(true){
      const {value,done}=await reader.read();
      if(done)throw Error("Interrupted");
      buffer=(buffer+value).replaceAll("\r\n","\n");
      let end;
      while((end=buffer.indexOf("\n\n"))>=0){
        const lines=buffer.slice(0,end).split("\n");
        buffer=buffer.slice(end+2);
        const event=lines.find(line=>line.startsWith("event:"))?.slice(6).trim();
        if(!event)continue;
        if(event==="error")throw Error("Unavailable");
        const data=JSON.parse(lines.filter(l=>l.startsWith("data:")).map(l=>l.slice(5)).join("\n"));
        onEvent(event,data);
        if(event==="done")return;
      }
    }
  }finally{reader.releaseLock()}
}

class KlozonChat extends HTMLElement {
  connectedCallback(){
    if(this.shadowRoot)return;
    const root=this.attachShadow({mode:"open"});
    const $=s=>root.querySelector(s);
    const t=(cn,en)=>this.lang.startsWith("zh")?cn:en;
    const brand=this.getAttribute("brand")||"Klozon";
    const endpoint=this.getAttribute("endpoint")||"/api/v1/support/chat";
    const label=t("问 ","Ask ")+brand;
    root.innerHTML='<style>'+style+'</style>'+ `
      <button class="launch" aria-expanded="false" aria-controls="panel"></button>
      <section role="dialog" id="panel" hidden aria-labelledby="title">
        <header><div class="mark"></div><strong id="title"></strong>
          <button class="reset">${svg("M12 5v14M5 12h14")}</button>
          <button class="close">${close}</button>
        </header>
        <main>
          <div class="welcome">
            <div class="intro"><h2></h2><p></p></div>
            <small>${t("试着问我","Try asking")}</small>
          </div>
          <div class="mode-note" hidden></div>
          <div class="thread" role="log" aria-live="polite"></div>
        </main>
        <nav><button type="button" data-mode="plan">${t("生成建站方案","Plan a site")}</button>
          <button type="button" data-mode="lead">${t("人工咨询","Contact the team")}</button></nav>
        <form>
          <div class="contact" hidden>
            <select aria-label="${t("咨询类型","Request type")}">
              <option value="support">${t("技术支持","Technical support")}</option>
              <option value="demo">${t("预约演示","Request a demo")}</option>
              <option value="quote">${t("项目报价","Project quote")}</option>
            </select>
            <input type="email" required autocomplete="email" maxlength="254" placeholder="${t("联系邮箱","Email address")}">
            <label><input type="checkbox" required> ${t("同意保存邮箱和需求，仅用于处理和回复本次咨询。","I agree to storage of my email and request for this inquiry only.")}</label>
          </div>
          <div class="entry"><textarea rows="1" required maxlength="1200"></textarea><button class="send" type="submit"></button></div>
        </form>
        <footer>${t("AI 回答仅供参考，请勿输入敏感信息","Check AI answers. Avoid sharing private information.")}</footer>
      </section>`;
    const panel=$("section"),main=$("main"),thread=$(".thread"),welcome=$(".welcome");
    const form=$("form"),input=$("textarea"),button=$(".send"),launcher=$(".launch");
    const title=(el,text)=>{el.title=text;el.setAttribute("aria-label",text)};
    title($(".close"),t("收起","Minimize"));
    title($(".reset"),t("新对话","New conversation"));
    $(".mark").innerHTML=chat;
    if(this.hasAttribute("logo")){
      const logo=new Image();
      logo.alt="";
      logo.src=this.getAttribute("logo");
      $(".mark").replaceChildren(logo);
    }
    $("#title").textContent=brand+" "+t("助手","Assistant");
    $("h2").textContent=this.getAttribute("greeting")||t("你好，有什么可以帮你？","Hi, how can I help?");
    $(".intro p").textContent=this.getAttribute("description")||t("我可以帮你查找站内资料，解答使用问题，并附上相关出处。","I can search this site, answer questions and link to the sources.");
    const tabs=[...root.querySelectorAll("[data-mode]")];
    tabs[0].hidden=!this.hasAttribute("plans");
    tabs[1].hidden=!this.hasAttribute("contact");
    $("nav").hidden=tabs.every(tab=>tab.hidden);
    const drafts={answer:"",plan:"",lead:""};
    let mode="answer",pending=null,history=[],focusBefore;
    function resize(){
      input.style.height="auto";
      input.style.height=Math.min(106,input.scrollHeight)+"px";
      button.disabled=pending?mode==="lead":!input.value.trim();
    }
    function refresh(){
      button.innerHTML=pending?stop:send;
      title(button,pending?t("停止生成","Stop generating"):t("发送","Send"));
      button.type=pending?"button":"submit";
      input.readOnly=Boolean(pending);
      $(".reset").disabled=Boolean(pending);
      for(const tab of tabs){
        tab.disabled=Boolean(pending);
        tab.setAttribute("aria-pressed",String(tab.dataset.mode===mode));
      }
      $(".contact").hidden=mode!=="lead";
      $(".mode-note").hidden=mode==="answer" || Boolean(thread.children.length);
      $(".mode-note").textContent=mode==="lead"?t("留下需求和邮箱，团队可以通过邮件回复你。","Leave a request and email so the team can follow up."):t("你想为谁建站？介绍一下产品和目标，我会推荐模板并规划栏目和获客流程。","Tell me about your audience and goals for a tailored site plan.");
      for(const field of root.querySelectorAll("select,input"))field.disabled=mode!=="lead" || Boolean(pending);
      input.placeholder=mode==="lead"?t("描述你的需求…","Describe your request…"):mode==="plan"?t("介绍业务和建站目标…","Describe your business and goals…"):t("输入消息…","Type a message…");
      input.setAttribute("aria-label",input.placeholder);
      resize();
    }
    function select(next){
      if(pending)return;
      drafts[mode]=input.value;
      mode=next;
      input.value=drafts[mode];
      welcome.hidden=mode!=="answer" || Boolean(thread.children.length);
      refresh();
    }
    function toggle(open){
      if(open && panel.hidden)focusBefore=document.activeElement;
      panel.hidden=!open;
      launcher.setAttribute("aria-expanded",String(open));
      launcher.innerHTML=open?svg("M6 9l6 6 6-6"):chat;
      if(!open)launcher.append(label);
      title(launcher,open?t("收起","Minimize"):label);
      if(open){input.focus({preventScroll:true});resize();main.scrollTop=main.scrollHeight}
      else focusBefore?.focus({preventScroll:true});
    }
    this.open=(next="answer",brief)=>{
      if(!pending && (next==="answer"||tabs.some(tab=>!tab.hidden && tab.dataset.mode===next)))select(next);
      toggle(true);
      if(brief && !pending){input.value=brief;resize();form.requestSubmit()}
    };
    launcher.onclick=()=>toggle(panel.hidden);
    $(".close").onclick=()=>toggle(false);
    root.addEventListener("keydown",e=>{if(e.key==="Escape"&&!panel.hidden)toggle(false)});
    $(".reset").onclick=()=>{
      thread.replaceChildren();history=[];form.reset();
      for(const key of Object.keys(drafts))drafts[key]="";
      select("answer");input.focus();
    };
    for(const tab of tabs)tab.onclick=()=>{
      select(mode===tab.dataset.mode?"answer":tab.dataset.mode);
      input.focus();
    };
    let prompts=[];
    try{prompts=JSON.parse(this.getAttribute("questions")||"[]")}catch{}
    if(!Array.isArray(prompts)||!prompts.length)welcome.querySelector("small").hidden=true;
    else for(const prompt of prompts){
      const chip=document.createElement("button");
      chip.className="suggest";chip.textContent=prompt;chip.insertAdjacentHTML("beforeend",arrow);
      chip.onclick=()=>this.open("answer",prompt);
      welcome.append(chip);
    }
    input.oninput=resize;
    input.onkeydown=e=>{
      if(e.key==="Enter"&&!e.shiftKey&&!e.isComposing){
        e.preventDefault();
        if(!pending)form.requestSubmit();
      }
    };
    button.onclick=e=>{
      if(pending){e.preventDefault();pending.abort()}
    };
    function add(parent,tag,text="",cls=""){
      const el=document.createElement(tag);
      el.className=cls;el.textContent=text;parent.append(el);
      return el;
    }
    form.onsubmit=async e=>{
      e.preventDefault();
      const message=input.value.trim();
      if(pending||!message)return;
      const action=mode,lead=action==="lead";
      const fields=lead?{topic:$("select").value,email:$("input[type=email]").value,consent:$("input[type=checkbox]").checked}:
        {previous:action==="answer"?history.join("\n").slice(-2000):""};
      const controller=pending=new AbortController();
      welcome.hidden=true;$(".mode-note").hidden=true;
      input.value="";refresh();
      add(thread,"div",message,"user");
      const article=add(thread,"article");
      add(article,"strong",lead?t("人工咨询","Contact team"):brand);
      const answer=add(article,"p",lead?t("正在提交…","Submitting…"):t("正在搜索站内资料…","Searching this site…"),"busy");
      const links=add(article,"div","","links"),tools=add(article,"div","","tools");
      main.scrollTop=main.scrollHeight;
      let text="",sources=[],id,workflow=lead;
      try{
        const response=await fetch(endpoint,{method:"POST",credentials:"omit",signal:controller.signal,
          headers:{"Content-Type":"application/json",Accept:lead?"application/json":"text/event-stream"},
          body:JSON.stringify({action,lang:this.lang.startsWith("zh")?"zh":"en",channel:this.getAttribute("channel")||"direct",
            measure:navigator.doNotTrack!=="1",message,...fields})});
        if(lead){
          if(!response.ok)throw Error(String(response.status));
          const receipt=await response.json();
          id=receipt.ok===true?receipt.data?.id:receipt.id;
          if(!id)throw Error("No receipt");
          answer.textContent=t("咨询已收到，等待团队处理。","Your inquiry is pending review.");
          form.reset();
        }else{
          await readStream(response,(event,data)=>{
            const follow=main.scrollHeight-main.scrollTop-main.clientHeight<60;
            if(event==="sources"){
              answer.textContent=t("正在整理回答…","Preparing an answer…");
              sources=data.sources;
              workflow=data.workflow!==false;
              for(const source of sources){
                if(!/^\/(?![\/\\])/.test(source.href))continue;
                const link=add(links,"a",source.name);
                link.href=source.href;link.target="_blank";link.rel="noopener";
              }
            }
            if(event==="delta"){text+=data;answer.textContent=text}
            if(event==="done")id=data.id;
            if(follow)main.scrollTop=main.scrollHeight;
          });
          if(!id || !text)throw Error("Incomplete");
          answer.replaceChildren();
          for(const part of text.split(/(`[^`\n]+`|\*\*[^*\n]+\*\*)/g)){
            if(part.startsWith("`") && part.endsWith("`") && part.length>2)add(answer,"code",part.slice(1,-1));
            else if(part.startsWith("**") && part.endsWith("**"))add(answer,"b",part.slice(2,-2));
            else answer.append(part);
          }
          if(action==="answer")history=[...history,"Q: "+message+"\nA: "+text].slice(-4);
          const output=text+"\n"+sources.map(s=>s.name+" "+new URL(s.href,location.href)).join("\n");
          const copy=add(tools,"button",t("复制","Copy"));
          copy.insertAdjacentHTML("afterbegin",svg("M9 9h11v11H9zM5 15H4V4h11v1"));
          copy.onclick=async()=>{
            try{await navigator.clipboard.writeText(output);copy.textContent=t("已复制","Copied")}
            catch{copy.textContent=t("请手动复制","Select text to copy")}
          };
          if(action==="plan")add(tools,"button",t("下载方案","Download plan")).onclick=()=>{
            const a=document.createElement("a");
            a.href=URL.createObjectURL(new Blob([output],{type:"text/plain;charset=utf-8"}));
            a.download="klozon-plan.txt";a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000);
          };
        }
        const detail=add(tools,"details");
        add(detail,"summary",workflow?t("工作流编号","Workflow ID"):t("请求编号","Request ID"));
        add(detail,"small",id);
        drafts[mode]="";mode="answer";input.value=drafts.answer;
      }catch(error){
        const note=controller.signal.aborted?t("已停止生成","Generation stopped"):error.message==="429"?t("请求过多，请稍后再试。","Busy, try again later."):
          lead?t("未能确认提交结果，请勿重复提交。","Receipt unknown. Avoid duplicate submissions."):t("回复中断，请重试。","Reply interrupted. Please retry.");
        answer.textContent=text?text+"\n"+note:note;
        input.value=message;
      }finally{
        answer.classList.remove("busy");
        pending=null;refresh();
        if(main.scrollHeight-main.scrollTop-main.clientHeight<125)main.scrollTop=main.scrollHeight;
      }
    };
    toggle(false);refresh();
  }
}
if(!customElements.get("klozon-chat"))customElements.define("klozon-chat",KlozonChat);
