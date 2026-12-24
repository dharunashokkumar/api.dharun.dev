// The demos: each one a few calls to this site's API, drawn in the page.
(function () {
  "use strict";
  var root = document.querySelector("[data-demo]");
  if (!root) return;
  var demo = root.getAttribute("data-demo");
  function $(id) { return document.getElementById(id); }
  async function get(url) { var r = await fetch(url); return r.json(); }
  function ist() { return new Date(Date.now() + 5.5 * 3600000); }

  if (demo === "market-clock") {
    var holiday = null;
    async function tick() {
      try {
        var status = (await get("/v1/market/status")).data, now = ist(), state = $("clock-state");
        state.textContent = status.open ? "NSE is open" : "NSE is closed";
        $("clock").className = "demo-field field-bg " + (status.open ? "f-citron" : "f-ink");
        var hhmm = now.toISOString().slice(11, 16), close = (status.hours && status.hours.normal || "09:15-15:30").split("-");
        var mins = function (t) { return Number(t.slice(0, 2)) * 60 + Number(t.slice(3, 5)); }, at = mins(hhmm);
        var next = status.open ? close[1] : close[0], left = mins(next) - at;
        if (left < 0) left += 24 * 60;
        $("clock-next").textContent = (status.open ? "Closes" : "The next session opens") + " at " + next + " IST" + (status.open || left < 600 ? ", in " + Math.floor(left / 60) + " h " + (left % 60) + " min" : "") + ". Session: " + status.session + ".";
        if (!holiday) {
          var year = now.toISOString().slice(0, 4), list = (await get("/v1/holidays/" + year + "?type=market")).data || [];
          var today = now.toISOString().slice(0, 10);
          holiday = list.filter(function (h) { return h.date >= today; })[0] || null;
        }
        if (holiday) $("clock-holiday").textContent = "Next market holiday: " + holiday.name + ", " + new Date(holiday.date + "T00:00:00Z").toLocaleDateString("en-IN", { weekday: "long", day: "numeric", month: "long", timeZone: "UTC" }) + ".";
      } catch (e) { $("clock-state").textContent = "No answer"; $("clock-next").textContent = "Could not reach the API."; }
    }
    tick();
    setInterval(tick, 30000);
  }

  if (demo === "script-switcher") {
    var scripts = ["devanagari", "bengali", "gurmukhi", "gujarati", "odia", "tamil", "telugu", "kannada", "malayalam", "iso15919"], timer = null;
    // The rows are drawn once and filled in, so nothing moves while the answers arrive.
    var rows = scripts.map(function (name) {
      var box = el("div"), value = el("p");
      box.appendChild(el("small", null, name === "iso15919" ? "Roman, ISO 15919" : name[0].toUpperCase() + name.slice(1)));
      box.appendChild(value);
      $("scripts-out").appendChild(box);
      return value;
    });
    var turn = 0;
    function convert() {
      var text = $("scripts-text").value, mine = ++turn;
      scripts.forEach(async function (name, i) {
        var said = "";
        if (text.trim()) {
          try {
            var answer = await (await fetch("/v1/transliterate?to=" + name, { method: "POST", headers: { "Content-Type": "text/plain; charset=utf-8" }, body: text })).json();
            said = answer.data ? answer.data.text : answer.error.message;
          } catch (e) { said = "Could not reach the API."; }
        }
        if (mine === turn) rows[i].textContent = said;
      });
    }
    $("scripts-text").addEventListener("input", function () { clearTimeout(timer); timer = setTimeout(convert, 400); });
    convert();
  }

  if (demo === "logo-wall") {
    async function draw() {
      var index = $("wall-index").value, wall = $("wall"), all = [], offset = 0;
      wall.textContent = "Asking the API.";
      while (offset < 200) {
        var page = await get("/v1/companies?limit=100&offset=" + offset + "&index=" + encodeURIComponent(index));
        all = all.concat(page.data || []);
        offset += 100;
        if (!page.meta || offset >= page.meta.total) break;
      }
      var sectors = {};
      all.forEach(function (c) { (sectors[c.sector || "Other"] = sectors[c.sector || "Other"] || []).push(c); });
      wall.textContent = "";
      Object.keys(sectors).sort(function (a, b) { return sectors[b].length - sectors[a].length; }).forEach(function (sector) {
        var heading = document.createElement("h3"), grid = document.createElement("div");
        heading.textContent = sector + " (" + sectors[sector].length + ")";
        heading.style.margin = "var(--space-xl) 0 var(--space-md)";
        grid.className = "logo-wall";
        sectors[sector].forEach(function (c) {
          var figure = document.createElement("figure"), link = document.createElement("a"), img = document.createElement("img"), caption = document.createElement("figcaption");
          link.href = "/logos/" + encodeURIComponent(c.ticker); img.src = c.logo.svg; img.alt = c.company; img.width = 80; img.height = 80; img.loading = "lazy";
          caption.textContent = c.ticker;
          link.appendChild(img); figure.appendChild(link); figure.appendChild(caption); grid.appendChild(figure);
        });
        wall.appendChild(heading); wall.appendChild(grid);
      });
      if (!all.length) wall.textContent = "No companies found for that index.";
    }
    $("wall-index").addEventListener("change", draw);
    draw();
  }

  if (demo === "under-the-hood") {
    $("hood").addEventListener("submit", async function (event) {
      event.preventDefault();
      var url = $("hood-url").value, steps = $("hood-steps");
      steps.textContent = "";
      function step(text) { var li = document.createElement("li"); li.appendChild(el("span", null, text)); steps.appendChild(li); }
      var started = performance.now(), response = await fetch(url, { cache: "no-store" }), ms = Math.round(performance.now() - started);
      var h = function (n) { return response.headers.get(n); };
      step("Sent GET " + url + " from your browser. Status " + response.status + " in " + ms + " ms, including the trip.");
      if (h("RateLimit-Limit")) step("Charged against your allowance: " + h("RateLimit-Remaining") + " of " + h("RateLimit-Limit") + " units left this minute, the window resets in " + h("RateLimit-Reset") + " s.");
      step("Cache: " + (h("Cache-Control") || "none") + ". ETag " + (h("ETag") || "none") + ": ask again with If-None-Match and an unchanged answer comes back as 304 with no body.");
      var type = h("Content-Type") || "";
      if (type.indexOf("json") >= 0) {
        var body = await response.json();
        if (body.meta && body.meta.source) step("Answered from " + body.meta.source.name + (body.meta.source.version ? ", version " + body.meta.source.version : "") + ", retrieved " + body.meta.source.retrieved + ". Licence: " + body.meta.source.licence + ".");
        if (body.error) step("Error code " + body.error.code + ": " + body.error.message);
      } else step("The answer is a file: " + type + ".");
      try {
        var health = await (await fetch("/healthz")).json();
        step("This server runs version " + health.version + " and holds " + Object.keys(health.datasets || {}).length + " datasets; each is a read-only SQLite file swapped in without a restart when a newer copy arrives.");
      } catch (e) {}
    });
  }
  function el(tag, attrs, text) { var n = document.createElement(tag); for (var k in attrs || {}) n.setAttribute(k, attrs[k]); if (text !== undefined) n.textContent = text; return n; }
  // table draws rows of values; on a phone each row becomes a block (.stack), unless it is short enough to fit.
  function table(heads, rows, numbers, short) {
    var t = el("table", short ? {} : { class: "stack" }), head = el("tr"), body = el("tbody"), wrap = el("div", { class: "scroll" });
    heads.forEach(function (h, i) { head.appendChild(el("th", { scope: "col", class: (numbers || []).indexOf(i) >= 0 ? "num" : "" }, h)); });
    t.appendChild(el("thead")).appendChild(head);
    rows.forEach(function (row) {
      var tr = el("tr");
      row.forEach(function (v, i) { tr.appendChild(el("td", { "data-th": heads[i], class: (numbers || []).indexOf(i) >= 0 ? "num" : "" }, v)); });
      body.appendChild(tr);
    });
    t.appendChild(body); wrap.appendChild(t);
    return wrap;
  }
  function failed(out, e) { out.textContent = ""; out.appendChild(el("p", { class: "status error" }, e.message || "Could not reach the API.")); }
  function field(name, above, big, below) {
    var box = el("div", { class: "hero field-bg " + name });
    box.appendChild(el("p", null, above)); box.appendChild(el("p", { class: "big" }, big));
    if (below) box.appendChild(el("p", null, below));
    return box;
  }
  function shortDay(iso) { return new Date(iso.slice(0, 10) + "T00:00:00Z").toLocaleDateString("en-IN", { weekday: "short", day: "numeric", month: "short", timeZone: "UTC" }); }
  function time(iso) { return iso ? iso.slice(11, 16) : "none"; }
  function todayISO() { return ist().toISOString().slice(0, 10); }

  if (demo === "satellite-tracker") {
    async function passes() {
      var out = $("sat-out"); out.textContent = ""; out.appendChild(el("p", { class: "status" }, "Working out the passes."));
      try {
        var body = await get("/v1/sat-pass?lat=" + encodeURIComponent($("sat-lat").value) + "&lng=" + encodeURIComponent($("sat-lng").value));
        if (body.error) throw new Error(body.error.message);
        var d = body.data, next = d.passes[0];
        out.textContent = "";
        if (next) out.appendChild(field("f-ink", "The next pass of the " + d.satellite.name, shortDay(next.rise.time) + ", " + time(next.rise.time), "Rises in the " + next.rise.direction + " and climbs to " + Math.round(next.culmination.elevation) + "° in the " + next.culmination.direction + ". " + d.passes.length + " passes in the next three days."));
        else out.appendChild(el("p", { class: "lead" }, "No pass of the " + d.satellite.name + " in the next three days."));
        out.appendChild(table(["Day", "Rises", "Highest", "Sets", "By eye"], d.passes.map(function (p) {
          return [shortDay(p.rise.time), time(p.rise.time) + " " + p.rise.direction, Math.round(p.culmination.elevation) + "° " + p.culmination.direction + " at " + time(p.culmination.time), time(p.set.time) + " " + p.set.direction, p.visible ? "visible" : "no"];
        })));
      } catch (e) { failed(out, e); }
    }
    $("sat").addEventListener("submit", function (event) { event.preventDefault(); passes(); });
    $("sat-here").addEventListener("click", function () {
      if (!navigator.geolocation) return;
      navigator.geolocation.getCurrentPosition(function (pos) { $("sat-lat").value = pos.coords.latitude.toFixed(3); $("sat-lng").value = pos.coords.longitude.toFixed(3); passes(); });
    });
    passes();
  }

  if (demo === "path-from-india") {
    $("path").addEventListener("submit", async function (event) {
      event.preventDefault();
      var out = $("path-out"); out.textContent = ""; out.appendChild(el("p", { class: "status" }, "Tracing. It takes about ten seconds."));
      $("path-go").disabled = true;
      try {
        var body = await get("/v1/mtr/" + encodeURIComponent($("path-host").value.trim()));
        if (body.error) throw new Error(body.error.message);
        out.textContent = "";
        out.appendChild(field(body.data.reached ? "f-citron" : "f-pink", body.data.host + " (" + body.data.address + ")", body.data.reached ? body.data.hops.length + " hops" : "Not reached", body.data.reached ? "" : "The host did not answer the last probes."));
        out.appendChild(table(["Hop", "Who", "Network", "Time"], body.data.hops.map(function (h) {
          return [String(h.hop), h.private ? "Inside the server's own network" : h.address ? h.hostname || h.address : "No answer", (h.network ? h.network.organization : "") + (h.country ? ", " + h.country : ""), h.averageMs !== null ? h.averageMs + " ms" : ""];
        }), [3]));
      } catch (e) { failed(out, e); }
      $("path-go").disabled = false;
    });
  }

  if (demo === "panchang-dial") {
    $("dial-date").value = todayISO();
    async function draw() {
      var out = $("dial-out");
      try {
        var body = await get("/v1/panchang/" + $("dial-date").value + "?pincode=" + encodeURIComponent($("dial-pin").value));
        if (body.error) throw new Error(body.error.message);
        var d = body.data, t = d.tithi[0], n = d.nakshatra[0];
        // A tithi is a thirtieth of the way round: 15 ends at the full moon, 30 at the new one.
        var phase = (t.number - 0.5) / 30, current = t.number % 30;
        var ns = "http://www.w3.org/2000/svg", svg = document.createElementNS(ns, "svg");
        svg.setAttribute("viewBox", "-110 -110 220 220"); svg.setAttribute("role", "img"); svg.setAttribute("aria-label", t.name + ", " + t.paksha + " paksha");
        var ring = document.createElementNS(ns, "circle"); ring.setAttribute("r", "100"); ring.setAttribute("fill", "none"); ring.setAttribute("stroke", "currentColor"); ring.setAttribute("stroke-opacity", "0.25"); svg.appendChild(ring);
        for (var i = 0; i < 30; i++) {
          var a = (i / 30) * 2 * Math.PI - Math.PI / 2, dot = document.createElementNS(ns, "circle");
          dot.setAttribute("cx", (100 * Math.cos(a)).toFixed(1)); dot.setAttribute("cy", (100 * Math.sin(a)).toFixed(1)); dot.setAttribute("r", i === current ? "8" : "2.5");
          dot.setAttribute("fill", i === current ? "var(--color-pink)" : "currentColor"); svg.appendChild(dot);
        }
        var moon = document.createElementNS(ns, "circle"); moon.setAttribute("r", "45"); moon.setAttribute("fill", "currentColor"); svg.appendChild(moon);
        var lit = Math.cos(phase * 2 * Math.PI), shade = document.createElementNS(ns, "path");
        var rx = Math.abs(lit) * 45, waxing = phase < 0.5;
        shade.setAttribute("d", "M0,-45 A45,45 0 0," + (waxing ? 0 : 1) + " 0,45 A" + rx.toFixed(1) + ",45 0 0," + ((lit > 0) === waxing ? 0 : 1) + " 0,-45 Z");
        shade.setAttribute("fill", "var(--color-soft)"); svg.appendChild(shade);
        out.textContent = "";
        var dial = el("div", { class: "dial f-ink field-bg" });
        dial.appendChild(svg);
        out.appendChild(dial);
        out.appendChild(el("h2", null, t.name + " " + t.tamil));
        var dl = el("dl", { class: "pairs" });
        [["Tithi", t.name + ", " + t.paksha + " paksha, until " + time(t.end)], ["Nakshatra", n.name + " (" + n.tamil + "), until " + time(n.end)],
          ["Yoga", d.yoga && d.yoga[0] ? d.yoga[0].name + ", until " + time(d.yoga[0].end) : ""], ["Sunrise and sunset", time(d.sunrise) + " and " + time(d.sunset)], ["Rahu kalam", d.rahuKalam ? time(d.rahuKalam.start) + " to " + time(d.rahuKalam.end) : ""],
          ["Place", d.place.name]].forEach(function (p) { if (!p[1]) return; var line = el("div"); line.appendChild(el("dt", null, p[0])); line.appendChild(el("dd", null, p[1])); dl.appendChild(line); });
        out.appendChild(dl);
      } catch (e) { failed(out, e); }
    }
    $("dial").addEventListener("submit", function (event) { event.preventDefault(); draw(); });
    draw();
  }

  if (demo === "day-length") {
    var cities = [["Kanyakumari", "629702"], ["Chennai", "600001"], ["Mumbai", "400001"], ["Kolkata", "700001"], ["Delhi", "110001"], ["Guwahati", "781001"], ["Leh", "194101"]];
    $("day-date").value = todayISO();
    async function load() {
      var out = $("day-out");
      var rows = await Promise.all(cities.map(async function (c) {
        try { var d = (await get("/v1/sun-moon/" + $("day-date").value + "?pincode=" + c[1])).data; return [c[0], d.sun.sunrise, d.sun.sunset, d.sun.dayLengthMinutes]; } catch (e) { return [c[0], "", "", 0]; }
      }));
      out.textContent = "";
      // Each day is drawn on the same 24 hours, midnight to midnight.
      function share(iso) { return (Number(iso.slice(11, 13)) * 60 + Number(iso.slice(14, 16))) / 14.4; }
      rows.forEach(function (r) {
        var line = el("li"), track = el("div", { class: "track" });
        line.appendChild(el("b", null, r[0]));
        line.appendChild(el("span", null, r[3] ? Math.floor(Math.round(r[3]) / 60) + " h " + Math.round(r[3]) % 60 + " min" : "No answer"));
        if (r[3]) {
          var light = el("span");
          light.style.left = share(r[1]) + "%";
          light.style.width = share(r[2]) - share(r[1]) + "%";
          light.appendChild(el("i", { style: "font-style:normal" }, time(r[1])));
          light.appendChild(el("i", { style: "font-style:normal" }, time(r[2])));
          track.appendChild(light);
        }
        line.appendChild(track);
        out.appendChild(line);
      });
    }
    $("day-date").addEventListener("change", load);
    load();
  }

  if (demo === "radio-weather") {
    (async function () {
      var out = $("radio-out");
      try {
        var d = (await get("/v1/propagation")).data;
        out.textContent = "";
        out.appendChild(field(d.kIndex.value >= 5 ? "f-pink" : "f-citron", "The Earth's magnetic field, K index " + d.kIndex.value, d.kIndex.level[0].toUpperCase() + d.kIndex.level.slice(1)));
        out.appendChild(table(["Band", "By day", "At night"], d.bands.map(function (b) { return [b.band.replace(/(\d+)m-(\d+)m/, "$1 to $2 metres"), b.day, b.night]; }), [], true));
        var facts = el("dl", { class: "pairs" });
        [["Solar flux", d.solarFlux.value], ["Sunspots", d.sunspotNumber.value], ["Solar wind", d.solarWindSpeed.value + " km/s"], ["X-rays", d.xray.class], ["NOAA scales", "Radio blackout " + d.noaaScales.radioBlackout + ", solar radiation " + d.noaaScales.solarRadiation + ", geomagnetic storm " + d.noaaScales.geomagneticStorm]].forEach(function (p) {
          var line = el("div"); line.appendChild(el("dt", null, p[0])); line.appendChild(el("dd", null, String(p[1]))); facts.appendChild(line);
        });
        out.appendChild(facts);
      } catch (e) { failed(out, new Error("Could not reach the API, or it has no space weather data right now.")); }
    })();
  }

  if (demo === "invoice-live") {
    var timer = null, last = null;
    async function render() {
      var invoice = { number: "LIVE-1", date: todayISO(), seller: { name: "Sri Murugan Stores", address: "12 Car Street, Namakkal 637001", gstin: "33AABCS1429B1Z1" },
        buyer: { name: "Kaveri Traders", address: "4 MG Road", gstin: $("inv-buyer").value.trim() || undefined },
        items: [{ description: $("inv-item").value, quantity: Number($("inv-qty").value) || 1, rate: Number($("inv-rate").value) || 0, gst_rate: Number($("inv-gst").value) || 0 }] };
      try {
        var r = await fetch("/v1/invoice?format=png", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(invoice) });
        if (!r.ok) { var e = await r.json(); $("inv-status").textContent = e.error.message; $("inv-status").className = "status error"; return; }
        $("inv-status").textContent = "";
        if (last) URL.revokeObjectURL(last);
        last = URL.createObjectURL(await r.blob());
        $("inv-img").src = last;
        $("inv-img").hidden = false;
      } catch (e) {}
    }
    ["inv-item", "inv-qty", "inv-rate", "inv-gst", "inv-buyer"].forEach(function (id) { $(id).addEventListener("input", function () { clearTimeout(timer); timer = setTimeout(render, 600); }); });
    render();
  }
})();
