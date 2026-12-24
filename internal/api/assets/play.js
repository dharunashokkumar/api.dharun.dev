// The playground: find an endpoint, build and send a request, share it through the part
// of the address after #, keep a history in this browser, run ready-made chains, or
// simulate answers and the rate limit without calling the server.
(function () {
  "use strict";
  var T = window.indiaTry, el = T.el;
  var page = JSON.parse(document.getElementById("page-data").textContent);
  var specs = page.specs, byID = {}, byPath = {};
  specs.forEach(function (s) { byID[s.id] = s; byPath[s.path] = byPath[s.path] || s; });
  var list = document.getElementById("play-list"), find = document.getElementById("play-find"), bench = document.getElementById("play-bench");
  var simulate = document.getElementById("play-simulate"), allowanceBox = document.getElementById("play-allowance");
  var historyKey = "india-play-history", samples = null, spent = 0, windowStart = Date.now();

  var keyNote = document.getElementById("play-key");
  if (window.indiaKey()) keyNote.textContent = "Requests use the API key you made on this browser (" + page.keyLimit + " units a minute).";
  else {
    keyNote.appendChild(document.createTextNode("No key on this browser: requests count against your address (" + page.limit + " units a minute). "));
    keyNote.appendChild(el("a", { href: "/account" }, "Make a free key"));
    keyNote.appendChild(document.createTextNode(" to raise it."));
  }

  var root = document.getElementById("play"), reply = document.getElementById("play-out"), count = document.getElementById("play-count");
  function narrow() { return window.matchMedia("(max-width: 53.75rem)").matches; }
  root.querySelectorAll(".switch button").forEach(function (b) {
    b.addEventListener("click", function () {
      root.querySelectorAll(".switch button").forEach(function (other) {
        other.setAttribute("aria-pressed", String(other === b));
        document.getElementById(other.getAttribute("data-part")).hidden = other !== b;
      });
      root.classList.remove("picked");
    });
  });

  function draw(filter) {
    list.textContent = "";
    var words = (filter || "").toLowerCase().split(/\s+/).filter(Boolean);
    var shown = 0, group = "";
    specs.forEach(function (s) {
      var hay = (s.summary + " " + s.path + " " + s.groupTitle + " " + s.group + " " + (s.kind || "")).toLowerCase();
      if (words.some(function (w) { return hay.indexOf(w) < 0; })) return;
      shown++;
      if (s.group !== group) { group = s.group; list.appendChild(el("li", { class: "of" }, s.groupTitle)); }
      var item = el("li"), button = el("button", { type: "button", "data-id": s.id });
      if (current && current.id === s.id) button.setAttribute("aria-current", "true");
      button.appendChild(document.createTextNode(s.summary + " "));
      button.appendChild(el("code", null, s.method + " " + s.path));
      button.addEventListener("click", function () { open(s, null, true); });
      item.appendChild(button);
      list.appendChild(item);
    });
    count.textContent = words.length ? shown + " of " + specs.length + " endpoints" : specs.length + " endpoints";
  }
  var current = null; // the open endpoint's spec
  find.addEventListener("input", function () { root.classList.remove("picked"); draw(find.value); });
  find.addEventListener("focus", function () { root.classList.remove("picked"); });
  draw("");

  function extraHeaders() {
    var out = {};
    document.getElementById("play-headers").value.split("\n").forEach(function (line) {
      var i = line.indexOf(":");
      if (i > 0) out[line.slice(0, i).trim()] = line.slice(i + 1).trim();
    });
    return out;
  }

  function meterSimulated(spec) {
    if (Date.now() - windowStart > 60000) { spent = 0; windowStart = Date.now(); }
    spent += spec.cost || 0;
    var limit = window.indiaKey() ? page.keyLimit : page.limit;
    allowanceBox.textContent = "Simulated allowance: " + Math.max(limit - spent, 0) + " of " + limit + " units left this minute (this endpoint costs " + (spec.cost || 0) + ").";
    return spent > limit;
  }

  async function simulated(spec, out) {
    if (!samples) samples = await (await fetch("/play/samples.json")).json();
    out.textContent = "";
    if (meterSimulated(spec)) {
      out.appendChild(el("p", { class: "status error" }, "Simulated 429: the allowance is spent. A real answer would carry Retry-After: " + Math.ceil((60000 - (Date.now() - windowStart)) / 1000) + "."));
      return;
    }
    var body = samples[spec.id];
    if (!body) { out.appendChild(el("p", { class: "note" }, "No documented sample for this endpoint (it returns a file, or its answer depends on the network)." )); return; }
    out.appendChild(el("p", { class: "note" }, "Simulated: the documented sample answer, not a call to the server."));
    var pre = el("pre", { class: "sample" }); pre.appendChild(el("code", null, body)); out.appendChild(pre);
  }

  function remember(spec, form) {
    if (spec.private) return;
    var items = [];
    try { items = JSON.parse(localStorage.getItem(historyKey) || "[]"); } catch (e) {}
    items.unshift({ id: spec.id, values: form.values(), at: new Date().toISOString() });
    items = items.slice(0, 20);
    try { localStorage.setItem(historyKey, JSON.stringify(items)); } catch (e) {}
    drawHistory();
  }
  function drawHistory() {
    var box = document.getElementById("play-history"), items = [];
    try { items = JSON.parse(localStorage.getItem(historyKey) || "[]"); } catch (e) {}
    box.textContent = "";
    items.forEach(function (item) {
      var spec = byID[item.id];
      if (!spec) return;
      var li = el("li"), b = el("button", { type: "button" }, spec.summary);
      var values = Object.keys(item.values || {}).map(function (k) { return k + "=" + item.values[k]; }).join("  ").slice(0, 90);
      b.appendChild(el("code", null, new Date(item.at).toLocaleString("en-IN", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit", hour12: false }) + (values ? "  " + values : "")));
      b.addEventListener("click", function () { open(spec, item.values, true); });
      li.appendChild(b);
      box.appendChild(li);
    });
    if (!items.length) box.appendChild(el("li", { class: "of" }, "Nothing yet."));
    document.getElementById("play-forget").hidden = !items.length;
  }
  document.getElementById("play-forget").addEventListener("click", function () { try { localStorage.removeItem(historyKey); } catch (e) {} drawHistory(); });
  drawHistory();

  function share(spec, form) {
    if (spec.private) { history.replaceState(null, "", "#" + spec.id); return; }
    var hash = new URLSearchParams(form.values());
    hash.set("_", spec.id);
    history.replaceState(null, "", "#" + hash.toString());
  }

  function agentLine(spec, form) {
    var v = form.values(), parts = Object.keys(v).map(function (k) { return k + " " + v[k]; });
    return "Ask your assistant (with the India API MCP server connected): “Use the India API endpoint ‘" + spec.summary + "’" + (parts.length ? " with " + parts.join(", ") : "") + ".”";
  }

  // codeBox shows the request as curl, JavaScript or Python, one at a time.
  var chosen = "curl";
  try { chosen = localStorage.getItem("india-play-lang") || chosen; } catch (e) {}
  function codeBox() {
    var box = el("div", { class: "codebox code" }), strip = el("div", { class: "strip" }), langs = el("div", { class: "langs" });
    var pre = el("pre"), code = el("code"), lines = [];
    strip.appendChild(langs);
    strip.appendChild(el("button", { type: "button", class: "copy" }, "Copy"));
    pre.appendChild(code); box.appendChild(strip); box.appendChild(pre);
    function draw(next) {
      lines = next || lines;
      if (!lines.length) return;
      var use = lines.filter(function (l) { return l[0] === chosen; })[0] || lines[0];
      code.textContent = use[1];
      langs.textContent = "";
      lines.forEach(function (l) {
        var b = el("button", { type: "button", "aria-pressed": String(l === use) }, l[0]);
        b.addEventListener("click", function () {
          chosen = l[0];
          try { localStorage.setItem("india-play-lang", chosen); } catch (e) {}
          draw();
          langs.querySelector('[aria-pressed="true"]').focus();
        });
        langs.appendChild(b);
      });
    }
    return { box: box, draw: draw };
  }

  // open puts an endpoint on the bench. picked is true when the visitor chose it: only
  // then does the address bar change, and on a phone the list folds away.
  function open(spec, values, picked) {
    current = spec;
    list.querySelectorAll("button").forEach(function (b) {
      if (b.getAttribute("data-id") === spec.id) b.setAttribute("aria-current", "true"); else b.removeAttribute("aria-current");
    });
    bench.textContent = "";
    bench.appendChild(el("h2", null, spec.summary));
    var route = el("p", { class: "route" });
    route.appendChild(el("b", null, spec.method));
    route.appendChild(el("code", null, spec.path));
    bench.appendChild(route);
    bench.appendChild(el("p", { class: "note" }, "Costs " + spec.cost + (spec.cost === 1 ? " unit" : " units") + " of the allowance." + (spec.key ? " A model endpoint: it needs a free key." : "") + (spec.private ? " What you send is never written to the log." : "")));
    var form = T.build(bench, spec);
    if (values) form.fill(values);
    var actions = el("div", { class: "row" }), run = el("button", { type: "button", class: "key key--primary" }, "Send");
    actions.appendChild(run);
    T.errorDemos(spec).forEach(function (demo) {
      var b = el("button", { type: "button", class: "key key--small" }, demo[0]);
      b.addEventListener("click", function () { demo[1](form); update(); run.click(); });
      actions.appendChild(b);
    });
    actions.appendChild(el("a", { href: "/docs/" + spec.group + "#" + spec.id.slice(spec.group.length + 1), class: "key key--small" }, "Documentation"));
    bench.appendChild(actions);
    var codes = codeBox(), agent = el("p", { class: "note" });
    bench.appendChild(codes.box);
    var link = el("button", { type: "button", class: "key key--small", style: "justify-self:start" }, "Copy a link to this request");
    link.addEventListener("click", function () {
      share(spec, form);
      if (navigator.clipboard) navigator.clipboard.writeText(location.href);
      link.textContent = "Copied";
      setTimeout(function () { link.textContent = "Copy a link to this request"; }, 1500);
    });
    bench.appendChild(link);
    bench.appendChild(agent);
    reply.textContent = "";
    reply.appendChild(el("p", { class: "note" }, "Send the request to see the answer here."));
    var touched = !!picked;
    async function update() {
      codes.draw(T.samples(await form.request(false), spec));
      agent.textContent = agentLine(spec, form);
      if (touched) share(spec, form);
    }
    form.onChange(function () { touched = true; update(); });
    update();
    run.addEventListener("click", async function () {
      run.disabled = true;
      // A request still running when another endpoint is opened answers into its own box.
      var out = el("div", { class: "answer" });
      reply.textContent = "";
      reply.appendChild(out);
      try {
        if (simulate.checked) { await simulated(spec, out); return; }
        var req = await form.request(true), extra = extraHeaders();
        for (var k in extra) req.init.headers[k] = extra[k];
        await T.send(spec, req, out, { siteToken: true });
        remember(spec, form);
      } finally {
        run.disabled = false;
        if (reply.getBoundingClientRect().top > window.innerHeight - 160) reply.parentNode.scrollIntoView({ block: "start" });
      }
    });
    if (picked && narrow()) {
      root.classList.add("picked");
      bench.scrollIntoView({ block: "start" });
    }
  }

  // Chains: "from" functions turn the answers so far into the next step's values.
  function today() { return new Date(Date.now() + 5.5 * 3600000).toISOString().slice(0, 10); }
  var transforms = {
    pincodeToSky: function (answers) { return { date: today(), pincode: answers[0].json.data.pincode }; },
    skyToCard: function (answers) {
      var place = answers[0].json.data, sun = answers[1].json.data.sun;
      return { title: "Sunrise in " + place.district + ": " + sun.sunrise.slice(11, 16), subtitle: "Sunset " + sun.sunset.slice(11, 16) + ", from the India API", site: location.host };
    },
    gstinToState: function (answers) { return { code: answers[0].json.data.parts.state }; },
    stateToHolidays: function (answers) { return { year: today().slice(0, 4), state: answers[1].json.data.code }; },
    domainOn: function (answers) { return { host: answers[0].json.data.name, query: answers[0].json.data.name }; },
    ocrToTranslate: function (answers) { return { text: (answers[0].json.data.text || "").slice(0, 2000), from: "ta", to: "en" }; },
    translateToSpeech: function (answers) { return { text: answers[1].json.data.translation || answers[1].json.data.text || "" }; },
    blobToNext: function () { return { page: "1", width: "600" }; }
  };
  page.chains.forEach(function (chain) {
    var row = document.querySelector('[data-chain="' + chain.id + '"]'), go = el("button", { type: "button", class: "key" }, "Run this chain"), out = el("div", { class: "answer", "aria-live": "polite" });
    row.firstElementChild.appendChild(go);
    row.appendChild(out);
    go.addEventListener("click", async function () {
      go.disabled = true;
      var answers = [], previousBlob = null;
      out.textContent = "";
      try {
        for (var i = 0; i < chain.steps.length; i++) {
          var step = chain.steps[i], spec = byPath[step.path];
          if (!spec) throw new Error("No endpoint " + step.path);
          var box = el("div", { class: "step" }), holder = el("div");
          box.appendChild(el("h3", null, (i + 1) + ". " + spec.summary));
          box.appendChild(holder);
          out.appendChild(box);
          var form = T.build(holder, spec);
          holder.hidden = true;
          if (step.set) form.fill(Object.fromEntries(new URLSearchParams(step.set)));
          if (step.from) form.fill(transforms[step.from](answers));
          var req = await form.request(true);
          if (step.from === "blobToNext" && previousBlob) { req.init.body = previousBlob; req.init.headers["Content-Type"] = previousBlob.type; }
          var answerBox = el("div", { class: "answer" });
          box.appendChild(answerBox);
          var answer = await T.send(spec, req, answerBox, { siteToken: true });
          if (!answer || answer.status >= 400) throw new Error("Step " + (i + 1) + " failed; the chain stops here.");
          answers.push(answer);
          previousBlob = answer.blob || null;
        }
      } catch (e) {
        out.appendChild(el("p", { class: "status error" }, e.message));
      } finally { go.disabled = false; }
    });
  });

  // A shared link: #_=<endpoint id>&name=value...
  if (location.hash.length > 1) {
    var shared = new URLSearchParams(location.hash.slice(1)), id = shared.get("_") || location.hash.slice(1);
    if (byID[id]) {
      shared.delete("_");
      open(byID[id], Object.fromEntries(shared), true);
    }
  }
  if (!current) open(byPath["/v1/pincode/{pincode}"] || specs[0], null, false);
})();
