// Sending a request from the page: a form that follows an endpoint's catalog entry (its
// spec), filled with the documented example. On an API page the server has drawn the form
// as the table of parameters (site_docs.go); the playground (play.js) has it built here.
// Both share wire() and send() through window.indiaTry.
//
// Private endpoints: nothing typed is stored, and nothing goes into the address bar.
(function () {
  "use strict";
  function el(tag, attrs, text) {
    var node = document.createElement(tag);
    for (var k in attrs || {}) {
      if (k === "class") node.className = attrs[k]; else if (attrs[k] !== null && attrs[k] !== undefined) node.setAttribute(k, attrs[k]);
    }
    if (text !== undefined) node.textContent = text;
    return node;
  }
  function textOf(spec) {
    var p = spec.params.filter(function (x) { return x.name === "text"; })[0];
    return p ? p.value || "" : "";
  }
  // The parameter a POST body can stand for: the text, or the code of a code image.
  function textParam(spec) {
    return ["text", "code"].filter(function (name) { return spec.params.some(function (p) { return p.name === name; }); })[0] || "";
  }
  function isJSON(text) { try { JSON.parse(text); return true; } catch (e) { return false; } }

  // wire turns the fields of a form into requests. parts: usePost (a checkbox), own (the
  // POST body of an endpoint without a text parameter), body (a JSON body), file.
  function wire(box, spec, inputs, parts) {
    var usePost = parts.usePost, own = parts.own, body = parts.body, file = parts.file, text = textParam(spec);
    function posting() { return !!(usePost && usePost.checked); }
    if (own) usePost.addEventListener("change", function () { (own.closest("label") || own).hidden = !usePost.checked; });

    function values() {
      var out = {};
      spec.params.forEach(function (p) { if (inputs[p.name].value !== "") out[p.name] = inputs[p.name].value; });
      return out;
    }
    // inBody is true for a parameter that the POST body already says.
    function inBody(name) {
      if (!posting()) return false;
      if (!own) return name === text;
      var data = null;
      try { data = JSON.parse(own.value); } catch (e) {}
      return !!data && typeof data === "object" && (name in data || name + "s" in data || (name === "values" || name === "names") && "series" in data);
    }
    function address() {
      var v = values(), path = spec.path, query = new URLSearchParams();
      spec.params.forEach(function (p) {
        if (!(p.name in v)) return;
        if (p.in === "path") path = path.replace("{" + p.name + "}", function () { return encodeURIComponent(v[p.name]).replace(/%2C/g, ","); }).replace("{" + p.name + "...}", function () { return v[p.name]; });
        else if (inBody(p.name)) return;
        else if (p.multi) v[p.name].split("\n").forEach(function (line) { if (line.trim()) query.append(p.name, line.trim()); });
        else query.set(p.name, v[p.name]);
      });
      path = path.replace(/\{[^}]+\}/g, "");
      var q = query.toString();
      return path + (q ? "?" + q : "");
    }
    // request builds the request; only forReal fetches the sample file to send.
    async function request(forReal) {
      var init = { method: spec.method, headers: {} };
      if (posting()) {
        init.method = "POST";
        init.body = own ? own.value : inputs[text] ? inputs[text].value : "";
        init.headers["Content-Type"] = own && isJSON(own.value) ? "application/json" : "text/plain; charset=utf-8";
      }
      if (spec.upload) {
        init.method = "POST";
        if (body) {
          init.headers["Content-Type"] = "application/json";
          init.body = body.value;
        } else if (file && file.files.length) {
          if (file.files.length === 1) {
            init.body = file.files[0];
            init.headers["Content-Type"] = file.files[0].type || "application/octet-stream";
          } else {
            var form = new FormData();
            Array.prototype.forEach.call(file.files, function (f, i) { form.append("file" + (i + 1), f); });
            init.body = form;
          }
        } else if (spec.upload.sample && !forReal) {
          init.headers["Content-Type"] = "application/octet-stream";
        } else if (spec.upload.sample) {
          var sample = await fetch("/samples/" + spec.upload.sample);
          init.body = await sample.blob();
          init.headers["Content-Type"] = sample.headers.get("Content-Type") || "application/octet-stream";
        }
      }
      return { url: address(), init: init };
    }
    function fill(v) {
      for (var k in v) {
        if (!inputs[k]) continue;
        inputs[k].value = v[k];
        // A list has no wrong value to pick, so the wrong value joins the list.
        if (inputs[k].tagName === "SELECT" && inputs[k].value !== v[k]) {
          inputs[k].appendChild(el("option", { value: v[k] }, v[k]));
          inputs[k].value = v[k];
        }
      }
    }
    function onChange(fn) { box.addEventListener("input", fn); box.addEventListener("change", fn); }
    return { request: request, address: address, values: values, fill: fill, onChange: onChange, inputs: inputs, usePost: usePost };
  }

  // build draws the form into box and returns {request(), fill(values)}.
  function build(box, spec, options) {
    options = options || {};
    var fields = el("div", { class: "fields" }), inputs = {}, parts = {};
    spec.params.forEach(function (p) {
      var wrap = el("label", { class: "field" }), name = el("span", null, p.name + (p.required ? " *" : "") + " ");
      name.appendChild(el("small", null, p.in));
      wrap.appendChild(name);
      var input;
      if (p.enum && p.enum.length) {
        input = el("select", { name: p.name });
        if (!p.required) input.appendChild(el("option", { value: "" }, "(default)"));
        p.enum.forEach(function (v) { input.appendChild(el("option", { value: v }, v)); });
      } else if (p.name === "text" || p.name === "code" || p.multi) {
        input = el("textarea", { name: p.name, rows: 3 });
      } else {
        // Not type=number: it would keep a wrong value from being sent to see the error.
        input = el("input", { name: p.name, type: "text", inputmode: p.type === "integer" ? "decimal" : null, autocomplete: "off", spellcheck: "false" });
      }
      input.value = p.value || "";
      input.title = p.doc;
      wrap.appendChild(input);
      wrap.appendChild(el("small", null, p.doc + (p.multi ? " Here, one a line." : "")));
      inputs[p.name] = input;
      fields.appendChild(wrap);
    });
    box.appendChild(fields);

    if (spec.post) {
      var ownBody = !textParam(spec), choose = el("label", { class: "toggle" });
      parts.usePost = el("input", { type: "checkbox" });
      choose.appendChild(parts.usePost);
      choose.appendChild(document.createTextNode(ownBody ? " Send a body with POST" : " Send the text as a POST body instead of in the address"));
      box.appendChild(choose);
      if (ownBody) {
        var wrapOwn = el("label", { class: "field", hidden: "" });
        wrapOwn.appendChild(el("span", null, "Body"));
        parts.own = el("textarea", { rows: 4, spellcheck: "false" });
        parts.own.value = spec.exampleBody || "";
        wrapOwn.appendChild(parts.own);
        box.appendChild(wrapOwn);
      }
    }
    if (spec.upload) {
      if (spec.upload.json) {
        var wrapJSON = el("label", { class: "field" });
        wrapJSON.appendChild(el("span", null, "JSON body"));
        parts.body = el("textarea", { rows: 12, spellcheck: "false" });
        parts.body.value = spec.exampleBody || "";
        wrapJSON.appendChild(parts.body);
        box.appendChild(wrapJSON);
      } else {
        var wrapFile = el("label", { class: "field" });
        wrapFile.appendChild(el("span", null, "File " + (spec.upload.files > 1 ? "(one or more)" : "")));
        parts.file = el("input", { type: "file" });
        if (spec.upload.files > 1) parts.file.multiple = true;
        wrapFile.appendChild(parts.file);
        wrapFile.appendChild(el("small", null, spec.upload.accepts + (spec.upload.sample ? " Leave empty to send the sample file " + spec.upload.sample + "." : "")));
        box.appendChild(wrapFile);
      }
    }
    return wire(box, spec, inputs, parts);
  }

  // credentials adds the visitor's key, or a site token on key routes when asked.
  async function credentials(spec, init, options) {
    var key = window.indiaKey ? window.indiaKey() : "";
    if (key && !(options && options.noKey)) init.headers["X-API-Key"] = key;
    else if (spec.key && options && options.siteToken && window.indiaSiteToken) {
      // Without a token the server's own answer says what is missing.
      var token = await window.indiaSiteToken().catch(function () { return ""; });
      if (token) init.headers["X-Site-Token"] = token;
    }
  }

  // paint colours JSON the way the page's own samples are.
  function paint(code, text) {
    var token = /("(?:\\.|[^"\\])*")(\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g, last = 0, match;
    code.textContent = "";
    if (text.length > 200000) { code.textContent = text; return; } // too long to be worth it
    while ((match = token.exec(text))) {
      if (match[2]) continue;
      code.appendChild(document.createTextNode(text.slice(last, match.index)));
      code.appendChild(el("span", { class: match[1] ? "j-s" : "j-n" }, match[0]));
      last = token.lastIndex;
    }
    code.appendChild(document.createTextNode(text.slice(last)));
  }

  // send runs a request and draws the answer into out. With options.status, an element
  // that says how it goes, what out shows stays until there is an answer to replace it.
  async function send(spec, req, out, options) {
    var status = options && options.status;
    if (status) {
      status.className = "send-state";
      status.textContent = "Sending…";
    } else {
      out.textContent = "";
      status = el("p", { class: "status" }, "Sending…");
      out.appendChild(status);
    }
    await credentials(spec, req.init, options);
    var started = performance.now(), response, dropped = false;
    try {
      response = await fetch(req.url, req.init);
      // A key saved in this browser that the server refuses (revoked, rotated, or its
      // account deleted) would break every request on the site: forget it and ask again.
      if (response.status === 401 && req.init.headers["X-API-Key"] && window.indiaKey && req.init.headers["X-API-Key"] === window.indiaKey()) {
        var refused = await response.clone().json().catch(function () { return null; });
        if (refused && refused.error && refused.error.code === "invalid_key") {
          try { localStorage.removeItem("india-api-key"); } catch (e) {}
          delete req.init.headers["X-API-Key"];
          dropped = true;
          await credentials(spec, req.init, options);
          started = performance.now();
          response = await fetch(req.url, req.init);
        }
      }
    } catch (e) {
      status.textContent = "The request did not reach the server: " + e.message + ". Check the connection and send it again.";
      status.classList.add("error");
      return null;
    }
    var ms = Math.round(performance.now() - started);
    out.textContent = "";
    var meta = el("div", { class: "meta" });
    function fact(label, value) { if (!value) return; var s = el("span"); s.appendChild(el("b", null, label + " ")); s.appendChild(document.createTextNode(value)); meta.appendChild(s); }
    fact("status", response.status + " " + response.statusText);
    fact("time", ms + " ms");
    fact("limit", response.headers.get("RateLimit-Limit") && response.headers.get("RateLimit-Remaining") + " of " + response.headers.get("RateLimit-Limit") + " left, resets in " + response.headers.get("RateLimit-Reset") + " s");
    fact("quota", response.headers.get("X-Quota-Remaining") && response.headers.get("X-Quota-Remaining") + " model requests left today");
    fact("retry after", response.headers.get("Retry-After") && response.headers.get("Retry-After") + " s");
    out.appendChild(meta);
    if (options && options.status) {
      status.textContent = "Answered " + response.status + " in " + ms + " ms.";
      status.classList.toggle("error", response.status >= 400);
    }
    if (dropped) out.appendChild(el("p", { class: "note" }, "The API key saved in this browser was refused (revoked, rotated or unknown), so it was forgotten and this request was sent without it. Make a new one at /account."));
    var notice = response.headers.get("X-Key-Notice");
    if (notice) out.appendChild(el("p", { class: "note" }, notice));
    var type = response.headers.get("Content-Type") || "", result = { status: response.status, type: type };
    if (type.indexOf("application/json") === 0) {
      var data = await response.json();
      result.json = data;
      var pre = el("pre", { class: "sample", tabindex: "0" }), code = el("code");
      paint(code, JSON.stringify(data, null, 2));
      pre.appendChild(code);
      out.appendChild(pre);
      if (data && data.error) out.appendChild(el("p", { class: "note" }, explain(response.status, data.error.code)));
    } else {
      var blob = await response.blob(), link = URL.createObjectURL(blob);
      result.blob = blob;
      if (type.indexOf("image/") === 0) out.appendChild(el("img", { src: link, alt: "The answer" }));
      else if (type.indexOf("application/pdf") === 0) out.appendChild(el("iframe", { src: link, title: "The PDF" }));
      else if (type.indexOf("audio/") === 0) { var audio = el("audio", { src: link, controls: "" }); out.appendChild(audio); }
      else if (/^application\/(zip|vnd|octet)/.test(type)) out.appendChild(el("p", { class: "note" }, "A file of " + Math.max(1, Math.round(blob.size / 1024)) + " KB."));
      else out.appendChild(el("pre", null, await blob.text()));
      var save = el("a", { href: link, download: "answer", class: "key key--small" }, "Download");
      out.appendChild(save);
    }
    return result;
  }

  function explain(status, code) {
    var notes = {
      400: "A 400 means a value is missing or in the wrong form; the message says which.",
      401: "A 401 means this endpoint needs a free API key: get one at /signup and send it as X-API-Key.",
      404: "A 404 means the thing looked up does not exist. It is cached for a minute.",
      413: "A 413 means the body or file is larger than this endpoint takes.",
      422: "A 422 means the input was read but cannot be worked on.",
      429: "A 429 means the per-minute allowance is spent; wait the Retry-After seconds. A free key raises it.",
      503: "A 503 means the server is busy or lacks what this needs right now; wait the Retry-After seconds."
    };
    return (notes[status] || "") + (code ? " (code: " + code + ")" : "");
  }

  // samples writes the curl, JavaScript and Python lines for the current request.
  function samples(req, spec) {
    var url = location.origin + req.url, lines = [], method = req.init.method, key = spec.key ? " \\\n  -H 'X-API-Key: YOUR_KEY'" : "";
    if (method === "GET") {
      lines.push(["curl", "curl '" + url + "'" + key]);
      lines.push(["JavaScript", "const response = await fetch(\"" + url + "\"" + (spec.key ? ", { headers: { \"X-API-Key\": KEY } }" : "") + ");\nconst answer = await response.json();"]);
      lines.push(["Python", "import requests\n\nanswer = requests.get(\"" + url + "\"" + (spec.key ? ", headers={\"X-API-Key\": KEY}" : "") + ").json()"]);
    } else {
      var type = req.init.headers["Content-Type"] || "application/octet-stream";
      var data = typeof req.init.body === "string" ? "--data-binary '" + req.init.body.replace(/'/g, "'\\''") + "'" : "--data-binary @your-file";
      lines.push(["curl", "curl -X POST '" + url + "' \\\n  -H 'Content-Type: " + type + "'" + key + " \\\n  " + data + (spec.kind ? " \\\n  -o answer" : "")]);
      lines.push(["JavaScript", "const response = await fetch(\"" + url + "\", {\n  method: \"POST\",\n  headers: { \"Content-Type\": \"" + type + "\"" + (spec.key ? ", \"X-API-Key\": KEY" : "") + " },\n  body: " + (typeof req.init.body === "string" ? JSON.stringify(req.init.body) : "file") + ",\n});"]);
      lines.push(["Python", "import requests\n\nanswer = requests.post(\"" + url + "\", headers={\"Content-Type\": \"" + type + "\"" + (spec.key ? ", \"X-API-Key\": KEY" : "") + "}, data=" + (typeof req.init.body === "string" ? JSON.stringify(req.init.body) : "open(\"your-file\", \"rb\")") + ")"]);
    }
    return lines;
  }

  function drawSamples(box, lines) {
    box.textContent = "";
    lines.forEach(function (pair) {
      var wrap = el("div", { class: "codebox", "data-label": pair[0] }), strip = el("div", { class: "strip" });
      strip.appendChild(el("span", null, pair[0]));
      var copy = el("button", { type: "button", class: "copy" }, "Copy");
      strip.appendChild(copy);
      wrap.appendChild(strip);
      var pre = el("pre"); pre.appendChild(el("code", null, pair[1])); wrap.appendChild(pre);
      box.appendChild(wrap);
    });
  }

  // errorDemos change the form so the request fails on purpose, to show what that looks
  // like. wrongValues in tryit.go draws the buttons of the API pages by the same rules.
  function errorDemos(spec) {
    var demos = [];
    var pathParam = spec.params.filter(function (p) { return p.in === "path"; })[0];
    if (pathParam) demos.push(["Try a wrong " + pathParam.name, function (form) { var v = {}; v[pathParam.name] = "NOT-A-REAL-" + pathParam.name.toUpperCase(); form.fill(v); }]);
    var number = spec.params.filter(function (p) { return p.type === "integer" && p.in === "query"; })[0];
    if (number) demos.push(["Try a wrong " + number.name, function (form) { var v = {}; v[number.name] = "not-a-number"; form.fill(v); }]);
    else { var required = spec.params.filter(function (p) { return p.required && p.in === "query"; })[0]; if (required) demos.push(["Leave out " + required.name, function (form) { var v = {}; v[required.name] = ""; form.fill(v); }]); }
    return demos;
  }

  window.indiaTry = { build: build, send: send, samples: samples, drawSamples: drawSamples, errorDemos: errorDemos, el: el, credentials: credentials, textOf: textOf };

  // The forms on an API page: the server has drawn the fields, the code and a sample
  // answer; here the code follows the values and the answer takes the sample's place.
  document.querySelectorAll("form.send-form").forEach(function (box) {
    var spec = JSON.parse(box.getAttribute("data-spec")), section = box.closest(".endpoint"), inputs = {};
    spec.params.forEach(function (p) { inputs[p.name] = box.querySelector('[name="' + p.name + '"]'); });
    var parts = { usePost: box.querySelector("[data-post]"), own: box.querySelector("[data-own]"), body: box.querySelector("[data-body]"), file: box.querySelector("[data-file]") };
    var form = wire(box, spec, inputs, parts), state = box.querySelector(".send-state"), run = box.querySelector("[type=submit]");
    var out = section.querySelector(".out"), which = section.querySelector("[data-which]"), copyAnswer = section.querySelector('[data-copy="answer"]');
    var example = section.querySelector(".example"), documented = example.getAttribute("data-url"), medium = /[?&]utm_medium=[^&]*/.exec(documented);
    var codes = Array.prototype.map.call(example.querySelectorAll(".panel"), function (panel) {
      var code = panel.querySelector("code");
      return { lang: panel.getAttribute("data-lang"), node: code, text: code.textContent };
    });
    var atStart = form.address(), busy = false;

    if (spec.key && window.indiaKey && window.indiaKey()) section.querySelector("[data-key-note]").textContent = " This page sends the key you saved in this browser.";

    // The documented code is kept as long as only the address or the file's name differs.
    async function follow() {
      var changed = form.address() !== atStart, posting = parts.usePost && parts.usePost.checked;
      var written = null, address = documented;
      if (changed) {
        address = location.origin + form.address();
        if (medium) address += (address.indexOf("?") < 0 ? "?" : "&") + medium[0].slice(1);
      }
      if (posting || parts.body && parts.body.value !== parts.body.defaultValue) {
        written = {};
        samples(await form.request(false), spec).forEach(function (pair) { written[{ JavaScript: "js", Python: "python" }[pair[0]] || pair[0]] = pair[1]; });
      }
      codes.forEach(function (code) {
        var text = written && written[code.lang] || code.text;
        if (!written && changed) text = text.split(documented).join(address).split(documented.replace(/&/g, "&amp;")).join(address.replace(/&/g, "&amp;"));
        if (!written && parts.file && parts.file.files.length === 1 && spec.upload.sample) text = text.replace(/^# a sample to try.*\n/, "").split(spec.upload.sample).join(parts.file.files[0].name);
        if (code.node.textContent !== text) code.node.textContent = text;
      });
    }
    form.onChange(follow);
    follow(); // the browser may have kept typed values

    async function go() {
      if (busy) return;
      busy = true;
      run.setAttribute("aria-disabled", "true");
      try {
        var req;
        try { req = await form.request(true); } catch (e) { state.classList.add("error"); state.textContent = "The sample file did not load: " + e.message + "."; return; }
        var answer = await send(spec, req, out, { status: state, siteToken: true });
        if (!answer) return;
        which.textContent = "live, from the API";
        copyAnswer.hidden = !answer.json;
        state.appendChild(document.createTextNode(" "));
        state.appendChild(el("a", { href: "#" + section.id + "-answer", class: "to-answer" }, "See the answer"));
      } catch (e) {
        state.classList.add("error");
        state.textContent = "The answer could not be shown: " + e.message + ".";
      } finally {
        busy = false;
        run.removeAttribute("aria-disabled");
      }
    }
    box.addEventListener("submit", function (event) {
      event.preventDefault();
      var posting = parts.usePost && parts.usePost.checked;
      var missing = spec.params.filter(function (p) {
        var empty = p.required && !inputs[p.name].value.trim() && !(posting && p.in === "query");
        inputs[p.name].removeAttribute("aria-invalid");
        return empty;
      })[0];
      if (missing) {
        inputs[missing.name].setAttribute("aria-invalid", "true");
        state.className = "send-state error";
        state.textContent = "Fill in " + missing.name + " first.";
        inputs[missing.name].focus();
        return;
      }
      go();
    });
    var demos = errorDemos(spec);
    box.querySelectorAll("[data-demo]").forEach(function (button) {
      button.addEventListener("click", function () { demos[button.getAttribute("data-demo")][1](form); follow(); go(); });
    });
    var reset = box.querySelector("[data-reset]");
    if (reset) reset.addEventListener("click", function () {
      box.reset();
      if (parts.own) parts.own.hidden = true;
      state.textContent = "";
      follow();
    });
  });

  // Copying the code shown, or the answer, on an API page.
  document.addEventListener("click", function (event) {
    var button = event.target.closest("[data-copy]");
    if (!button || !navigator.clipboard) return;
    var pre = button.getAttribute("data-copy") === "code" ? button.closest(".example").querySelector(".panel.on pre") : button.closest(".result").querySelector(".out pre");
    if (pre) navigator.clipboard.writeText(pre.textContent).then(function () {
      button.textContent = "Copied";
      setTimeout(function () { button.textContent = "Copy"; }, 1500);
    });
  });
  // Arrow keys move between the languages, as in any row of tabs.
  document.querySelectorAll(".codebar .tabs").forEach(function (tabs) {
    tabs.addEventListener("keydown", function (event) {
      var step = { ArrowRight: 1, ArrowLeft: -1 }[event.key], all = tabs.querySelectorAll("button"), at = Array.prototype.indexOf.call(all, document.activeElement);
      if (!step || at < 0) return;
      var next = all[(at + step + all.length) % all.length];
      next.focus();
      next.click();
    });
  });
})();
