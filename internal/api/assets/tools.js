// The tool pages: one small form each, calling this site's API from the browser.
// Model tools send a site token (pow.js) so they keep working once keys are required.
(function () {
  "use strict";
  // The list at /tools: hide the tools, and then the groups, that do not match.
  var find = document.getElementById("tool-find");
  if (find) find.addEventListener("input", function () {
    var words = find.value.toLowerCase().split(/\s+/).filter(Boolean), any = false;
    document.querySelectorAll(".toolgroup").forEach(function (group) {
      var title = group.querySelector("h2").textContent.toLowerCase(), shown = 0;
      group.querySelectorAll("li").forEach(function (item) {
        var hay = title + " " + item.textContent.toLowerCase();
        item.hidden = !words.every(function (w) { return hay.indexOf(w) >= 0; });
        if (!item.hidden) shown++;
      });
      group.hidden = !shown;
      any = any || shown > 0;
    });
    document.getElementById("tool-none").hidden = any;
  });

  var form = document.querySelector("form[data-tool]");
  if (!form) return;
  var tool = form.getAttribute("data-tool"), out = document.getElementById("tool-answer");
  function el(tag, attrs, text) {
    var node = document.createElement(tag);
    for (var k in attrs || {}) node.setAttribute(k, attrs[k]);
    if (text !== undefined) node.textContent = text;
    return node;
  }
  function value(name) { var f = form.elements[name]; return f ? f.value.trim() : ""; }
  function today() { return new Date(Date.now() + 5.5 * 3600000).toISOString().slice(0, 10); }
  function show() {
    var wait = document.getElementById("tool-wait");
    if (wait) wait.hidden = true;
    out.hidden = false;
    out.textContent = "";
    return out;
  }
  function rupees(n) { return "₹" + Number(n).toLocaleString("en-IN", { maximumFractionDigits: 2 }); }
  function day(iso, short) { return new Date(iso + "T00:00:00Z").toLocaleDateString("en-IN", short ? { weekday: "short", day: "numeric", month: "short", timeZone: "UTC" } : { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }); }

  // hero is the answer itself, large, on a colour field: a line above it, the answer, a
  // line below it.
  function hero(above, answer, below, field, lang) {
    var box = el("div", { class: "hero " + (field || "f-citron") + " field-bg" });
    if (above) box.appendChild(el("p", null, above));
    var big = el("p", { class: "big" }, answer);
    if (lang) big.setAttribute("lang", lang);
    box.appendChild(big);
    if (below) box.appendChild(el("p", null, below));
    return box;
  }
  // fit makes the large answer smaller until its longest word fits the page.
  function fit() {
    out.querySelectorAll(".hero .big").forEach(function (big) {
      big.style.fontSize = "";
      var size = parseFloat(getComputedStyle(big).fontSize);
      while (big.scrollWidth > big.clientWidth + 1 && size > 22) big.style.fontSize = (size -= 2) + "px";
    });
  }
  window.addEventListener("resize", fit);
  if (document.fonts && document.fonts.addEventListener) document.fonts.addEventListener("loadingdone", fit);
  fit();
  function copyButton(text, name) {
    var b = el("button", { type: "button", class: "key" }, name || "Copy");
    b.addEventListener("click", function () { navigator.clipboard.writeText(text()); b.textContent = "Copied"; setTimeout(function () { b.textContent = name || "Copy"; }, 1500); });
    return b;
  }
  function pairs(rows) {
    var dl = el("dl", { class: "pairs" });
    rows.forEach(function (row) {
      if (row[1] === undefined || row[1] === null || row[1] === "") return;
      var line = el("div");
      line.appendChild(el("dt", null, row[0]));
      line.appendChild(el("dd", null, String(row[1])));
      dl.appendChild(line);
    });
    return dl;
  }
  function error(message) { show().appendChild(el("p", { class: "status error" }, message)); }
  async function headers(model) {
    var h = {}, key = window.indiaKey ? window.indiaKey() : "";
    if (key) h["X-API-Key"] = key;
    else if (model && window.indiaSiteToken) { try { var t = await window.indiaSiteToken(); if (t) h["X-Site-Token"] = t; } catch (e) {} }
    return h;
  }
  async function getJSON(url, model) {
    var response = await fetch(url, { headers: await headers(model) });
    var data = await response.json();
    if (!response.ok) throw new Error(data.error ? data.error.message : "Something went wrong.");
    return data;
  }
  function fileAnswer(blob, name) {
    var box = show(), link = URL.createObjectURL(blob), qr = /qr/.test(name);
    if (blob.type.indexOf("image/") === 0) box.appendChild(el("img", { src: link, alt: "The result", class: qr ? "qr" : "" }));
    if (blob.type === "application/pdf") box.appendChild(el("iframe", { src: link + "#navpanes=0&view=FitH", title: "The PDF" }));
    box.appendChild(el("a", { href: link, download: name, class: "key key--primary" }, "Download " + name));
    return box;
  }
  // table draws rows under the columns [name, value function, "num" for a figure]. On a
  // phone each row becomes a block (.stack), with the column's name before each value;
  // short is for a table that fits a phone as it is.
  function table(rows, columns, short) {
    var t = el("table", columns.length > 2 && !short ? { class: "stack" } : {}), head = el("tr");
    columns.forEach(function (c) { head.appendChild(el("th", { scope: "col", class: c[2] || "" }, c[0])); });
    t.appendChild(el("thead")).appendChild(head);
    var body = el("tbody");
    rows.forEach(function (row) {
      var tr = el("tr");
      columns.forEach(function (c) { var v = c[1](row); tr.appendChild(el("td", { class: c[2] || "", "data-th": c[0] }, v === undefined || v === null ? "" : String(v))); });
      body.appendChild(tr);
    });
    t.appendChild(body);
    var wrap = el("div", { class: "scroll" }); wrap.appendChild(t); return wrap;
  }
  function key(name) { return function (r) { return r[name]; }; }

  var handlers = {
    "gst-invoice": async function () {
      var items = [];
      document.querySelectorAll("#invoice-items .item").forEach(function (row) {
        var get = function (n) { return row.querySelector("[name=" + n + "]").value.trim(); };
        if (get("description")) items.push({ description: get("description"), hsn: get("hsn"), quantity: Number(get("quantity")) || 1, rate: Number(get("rate")) || 0, gst_rate: Number(get("gst_rate")) || 0 });
      });
      var invoice = { number: value("number"), date: value("date") || today(), items: items, upi: value("upi") || undefined,
        seller: { name: value("seller.name"), gstin: value("seller.gstin"), address: value("seller.address") },
        buyer: { name: value("buyer.name"), gstin: value("buyer.gstin") || undefined, address: value("buyer.address") } };
      var response = await fetch("/v1/invoice", { method: "POST", headers: Object.assign({ "Content-Type": "application/json" }, await headers(false)), body: JSON.stringify(invoice) });
      if (!response.ok) { var e = await response.json(); throw new Error(e.error.message); }
      fileAnswer(await response.blob(), invoice.number + ".pdf");
    },
    "upi-qr": async function () {
      var q = new URLSearchParams({ pa: value("pa"), pn: value("pn"), format: "png", size: "512" });
      if (value("am")) q.set("am", value("am"));
      if (value("tn")) q.set("tn", value("tn"));
      var response = await fetch("/v1/upi-qr?" + q);
      if (!response.ok) { var e = await response.json(); throw new Error(e.error.message); }
      var box = fileAnswer(await response.blob(), "upi-qr.png");
      box.insertBefore(pairs([["Pays", value("pn")], ["UPI ID", value("pa")], ["Amount", value("am") ? rupees(value("am")) : "The payer types it"], ["Note", value("tn")]]), box.lastChild);
    },
    "ifsc": async function () {
      if (value("code")) {
        var one = (await getJSON("/v1/ifsc/" + encodeURIComponent(value("code").toUpperCase()))).data;
        var card = show();
        card.appendChild(hero(one.bank.name, one.ifsc, one.branch + (one.city ? ", " + one.city : "")));
        card.appendChild(pairs([["Address", one.address], ["District", one.district], ["State", one.state], ["MICR", one.micr], ["SWIFT", one.swift], ["Phone", one.contact], ["Takes", ["neft", "rtgs", "imps", "upi"].filter(function (k) { return one[k]; }).join(", ").toUpperCase()]]));
        card.appendChild(copyButton(function () { return one.ifsc; }, "Copy the code"));
        return;
      }
      var bank = value("bank");
      if (bank && !/^[A-Z]{4}$/.test(bank)) {
        var banks = (await getJSON("/v1/banks?limit=1&q=" + encodeURIComponent(bank))).data;
        if (!banks.length) throw new Error("No bank by that name.");
        bank = banks[0].code;
      }
      var q = new URLSearchParams({ limit: "50" });
      if (bank) q.set("bank", bank);
      if (value("state")) q.set("state", value("state"));
      if (value("q")) q.set("q", value("q"));
      var found = await getJSON("/v1/ifsc?" + q), box = show();
      box.appendChild(el("p", { class: "note" }, found.meta.total.toLocaleString("en-IN") + (found.meta.total === 1 ? " branch" : " branches") + (found.meta.total > 50 ? ", the first 50 shown" : "") + "."));
      box.appendChild(table(found.data, [["IFSC", function (r) { return r.ifsc; }], ["Bank", function (r) { return r.bank.name; }], ["Branch", function (r) { return r.branch; }], ["City", function (r) { return r.city; }], ["State", function (r) { return r.state; }]]));
    },
    "pincode": async function () {
      var q = value("q"), box, columns = [["Post office", key("name")], ["Type", key("type")], ["District", key("district")], ["State", key("state")]];
      if (/^\d{6}$/.test(q)) {
        var one = (await getJSON("/v1/pincode/" + q)).data;
        box = show();
        box.appendChild(hero("Pincode " + one.pincode, one.district, one.state));
        box.appendChild(table(one.offices, [columns[0], columns[1], ["Delivers", function (r) { return r.delivery ? "yes" : "no"; }], ["Division", key("division")]]));
        return;
      }
      var found = await getJSON("/v1/pincode?limit=50&q=" + encodeURIComponent(q));
      box = show();
      if (!found.data.length) { box.appendChild(el("p", { class: "status" }, "No post office starts with that name.")); return; }
      box.appendChild(el("p", { class: "note" }, found.meta.total.toLocaleString("en-IN") + (found.meta.total === 1 ? " post office" : " post offices") + (found.meta.total > 50 ? ", the first 50 shown" : "") + "."));
      box.appendChild(table(found.data, [["Pincode", key("pincode")]].concat(columns)));
    },
    "amount-in-words": async function () {
      var number = value("number").replace(/[,\s₹]/g, ""), lang = value("lang");
      var data = (await getJSON("/v1/words/" + encodeURIComponent(number) + "?style=currency&lang=" + lang)).data, box = show();
      box.appendChild(hero(/^\d+(\.\d+)?$/.test(number) ? "₹" + Number(number.split(".")[0]).toLocaleString("en-IN") + (number.indexOf(".") > 0 ? number.slice(number.indexOf(".")) : "") : number, data.words, "", { en: "f-ink", hi: "f-citron", ta: "f-pink" }[lang], lang));
      box.appendChild(copyButton(function () { return data.words; }, "Copy the words"));
      fit();
    },
    "bank-holidays": async function () {
      var year = value("year") || today().slice(0, 4), type = value("type"), q = new URLSearchParams({ type: type });
      if (type === "bank") q.set("state", value("state"));
      var data = (await getJSON("/v1/holidays/" + year + "?" + q)).data, box = show();
      var where = type === "bank" ? form.elements.state.selectedOptions[0].textContent : "NSE", next = data.filter(function (h) { return h.date >= today(); })[0];
      if (next) box.appendChild(hero("The next one, " + where, next.name.split("/")[0], next.weekday + ", " + day(next.date)));
      box.appendChild(el("p", { class: "note" }, data.length + " holidays in " + year + ", " + where + "."));
      box.appendChild(table(data, [["Date", function (r) { return day(r.date, true); }], ["Holiday", function (r) { return r.name.replace(/\//g, " / "); }]]));
      var feed = location.origin + "/v1/holidays/" + year + ".ics?" + q;
      var p = el("p", { class: "aside" });
      p.appendChild(document.createTextNode("Calendar to subscribe to: "));
      p.appendChild(el("code", null, feed));
      p.appendChild(document.createTextNode(" "));
      p.appendChild(el("a", { href: feed.replace(/^https?:/, "webcal:") }, "Open in your calendar app"));
      box.appendChild(p);
    },
    "panchang": async function () {
      var d = (await getJSON("/v1/panchang/" + (value("date") || today()) + "?pincode=" + encodeURIComponent(value("pincode")))).data, box = show();
      function at(iso) { return !iso ? "" : (iso.slice(0, 10) === d.date ? "" : day(iso.slice(0, 10)).replace(/ \d{4}$/, "") + ", ") + iso.slice(11, 16); }
      function span(p) { return p ? p.start.slice(11, 16) + " to " + p.end.slice(11, 16) : ""; }
      var tithi = d.tithi[0], rows = [];
      box.appendChild(hero(day(d.date) + ", " + (d.place.name || "pincode " + d.place.pincode), tithi.name, (tithi.tamil ? tithi.tamil + ", " : "") + "until " + at(tithi.end) + ", " + (tithi.paksha === "shukla" ? "waxing moon" : "waning moon") + " (" + tithi.paksha + " paksha)"));
      box.appendChild(pairs([["Weekday", d.weekday.name + ", " + d.weekday.tamil], ["Sunrise", at(d.sunrise)], ["Sunset", at(d.sunset)], ["Moonrise", at(d.moonrise)], ["Rahu kalam", span(d.rahuKalam)], ["Yamagandam", span(d.yamagandam)], ["Gulika kalam", span(d.gulikaKalam)]]));
      [["Tithi", d.tithi], ["Nakshatra", d.nakshatra], ["Yoga", d.yoga], ["Karana", d.karana]].forEach(function (part) { (part[1] || []).forEach(function (p) { rows.push([part[0], p.name + (p.tamil ? " (" + p.tamil + ")" : ""), at(p.end)]); }); });
      box.appendChild(table(rows, [["Part of the day", key(0)], ["Name", key(1)], ["Until", key(2)]], true));
    },
    "image-to-text": async function () {
      var file = form.elements.file.files[0];
      if (!file) throw new Error("Choose a file first.");
      show().appendChild(el("p", { class: "status" }, "Reading…"));
      var response = await fetch("/v1/ocr?lang=" + value("lang"), { method: "POST", headers: Object.assign({ "Content-Type": file.type || "application/octet-stream" }, await headers(true)), body: file });
      var data = await response.json();
      if (!response.ok) throw new Error(data.error.message);
      var box = show(), area = el("textarea", { rows: "14", "aria-label": "The text" });
      area.value = data.data.text;
      box.appendChild(area);
      box.appendChild(copyButton(function () { return area.value; }, "Copy the text"));
    },
    "indian-language-typing": async function () {
      var data = (await getJSON("/v1/transliterate/suggest?lang=" + value("lang") + "&text=" + encodeURIComponent(value("text")), true)).data, box = show();
      var line = el("p", { class: "big big--text", lang: value("lang") + "-x-text" }), words = data.words.map(function (w) { return w.suggestions[0] ? w.suggestions[0].text : w.input; });
      function redraw() { line.textContent = words.join(" "); }
      redraw();
      var top = el("div", { class: "hero f-pink field-bg" });
      top.appendChild(line);
      box.appendChild(top);
      data.words.forEach(function (w, i) {
        if (w.suggestions.length < 2) return;
        var row = el("div", { class: "row" });
        row.appendChild(el("span", { class: "note" }, w.input + ":"));
        w.suggestions.slice(0, 5).forEach(function (s) {
          var b = el("button", { type: "button", class: "key key--small" }, s.text);
          b.addEventListener("click", function () { words[i] = s.text; redraw(); });
          row.appendChild(b);
        });
        box.appendChild(row);
      });
      box.appendChild(copyButton(function () { return line.textContent; }, "Copy the text"));
    },
    "pdf": async function () {
      var files = form.elements.file.files, action = value("action");
      if (!files.length) throw new Error("Choose a PDF first.");
      var url = "/v1/pdf/" + action, init = { method: "POST", headers: await headers(false) };
      if (action === "pages" || action === "rotate") url += "?" + new URLSearchParams(action === "rotate" ? { pages: value("pages") || "1-", angle: value("angle") } : { pages: value("pages") || "1" });
      if (action === "merge") {
        if (files.length < 2) throw new Error("Choose two or more PDFs to merge.");
        var data = new FormData();
        Array.prototype.forEach.call(files, function (f, i) { data.append("file" + (i + 1), f); });
        init.body = data;
      } else { init.body = files[0]; init.headers["Content-Type"] = "application/pdf"; }
      var response = await fetch(url, init);
      if (!response.ok) { var e = await response.json(); throw new Error(e.error.message); }
      if (action === "text") {
        var text = await response.json(), area = el("textarea", { rows: "14", "aria-label": "The text" });
        area.value = text.data.text || (text.data.pages || []).map(function (p) { return p.text; }).join("\n\n");
        show().appendChild(area);
      } else fileAnswer(await response.blob(), action + ".pdf");
    }
  };

  if (tool === "gst-invoice") {
    var items = document.getElementById("invoice-items");
    var addItem = function (d) {
      var row = el("div", { class: "item" });
      [["description", "Item", d[0]], ["hsn", "HSN", d[1]], ["quantity", "Quantity", d[2]], ["rate", "Rate (₹)", d[3]], ["gst_rate", "GST %", d[4]]].forEach(function (f) {
        var label = el("label", { class: "field" }); label.appendChild(el("span", null, f[1]));
        var input = el("input", { name: f[0] }); input.value = f[2] === undefined ? "" : f[2];
        label.appendChild(input); row.appendChild(label);
      });
      items.appendChild(row);
    };
    addItem(["Basmati rice, 25 kg bag", "1006", 4, 2150, 5]);
    addItem(["Steel tiffin box", "7323", 10, 349.5, 18]);
    document.getElementById("add-item").addEventListener("click", function () { addItem(["", "", 1, "", 18]); });
    form.elements.date.value = today();
  }
  if (tool === "bank-holidays") form.elements.year.value = today().slice(0, 4);
  if (tool === "panchang") form.elements.date.value = today();

  // A generic tool: data-get is the address, with {name} filled from the field of that
  // name; every other filled-in field goes in the query. JSON answers are shown as a
  // table (a list) or as label and value (one thing); anything else is a download.
  function label(key) { return key.replace(/_/g, " ").replace(/([a-z])([A-Z])/g, function (_, a, b) { return a + " " + b.toLowerCase(); }).replace(/^./, function (c) { return c.toUpperCase(); }); }
  function scalar(v) {
    if (v === null || v === undefined) return "";
    if (typeof v === "boolean") return v ? "yes" : "no";
    if (typeof v === "number") return v.toLocaleString("en-IN");
    if (Array.isArray(v)) return v.every(function (x) { return typeof x !== "object"; }) ? v.join(", ") : v.length + " items";
    if (typeof v === "object") return Object.keys(v).map(function (k) { return label(k) + ": " + scalar(v[k]); }).join("; ");
    return String(v);
  }
  function showData(data, meta) {
    var box = show(), view = views[form.getAttribute("data-get")];
    if (view && data && (!Array.isArray(data) || data.length)) view(box, data);
    else if (Array.isArray(data)) {
      if (!data.length) { box.appendChild(el("p", { class: "status" }, "Nothing found.")); }
      else {
        var keys = Object.keys(data[0]).filter(function (k) { var v = data[0][k]; return v === null || typeof v !== "object" || Array.isArray(v); }).slice(0, 8);
        box.appendChild(table(data, keys.map(function (k) { return [label(k), function (r) { return scalar(r[k]); }]; })));
      }
    } else if (data && typeof data === "object") {
      box.appendChild(pairs(Object.keys(data).map(function (k) { return [label(k), scalar(data[k])]; })));
    } else {
      box.appendChild(el("p", null, scalar(data)));
    }
    if (data && data.rule) box.appendChild(el("p", { class: "note" }, data.rule));
    if (Array.isArray(data) && meta && meta.total > data.length) box.appendChild(el("p", { class: "note" }, "The first " + data.length + " of " + meta.total.toLocaleString("en-IN") + "."));
    if (meta && meta.note && !(view && view.said)) box.appendChild(el("p", { class: "aside" }, meta.note));
    fit();
  }

  // views draw the answers of the generic tools, by address: the figure people came for
  // on a field, the rest as pairs or a table. An address without one gets every value.
  function validity(box, d) {
    var p = d.parts || {};
    box.appendChild(hero(d.normalized, d.valid ? "Well formed" : "Not valid", d.reason, d.valid ? "f-citron" : "f-pink"));
    if (d.valid) box.appendChild(pairs(Object.keys(p).map(function (k) { return [k === "pan" ? "PAN inside it" : label(k), p[k]]; })));
  }
  var views = {
    "/v1/calc/gst": function (box, d) {
      var inclusive = form.elements.inclusive.checked;
      box.appendChild(hero(inclusive ? "Price without GST" : "Price with GST", rupees(inclusive ? d.taxable : d.total), "GST at " + d.rate + "%: " + rupees(d.tax)));
      box.appendChild(pairs([["Before tax", rupees(d.taxable)]].concat(d.interstate ? [["IGST", rupees(d.igst !== undefined ? d.igst : d.tax)]] : [["CGST", rupees(d.cgst)], ["SGST", rupees(d.sgst)]], [["Total", rupees(d.total)]])));
    },
    "/v1/calc/emi": function (box, d) {
      box.appendChild(hero("Each month", rupees(d.emi)));
      box.appendChild(pairs([["Total interest", rupees(d.totalInterest)], ["Total you repay", rupees(d.totalPaid)]]));
    },
    "/v1/calc/sip": function (box, d) {
      box.appendChild(hero("It could grow to", rupees(d.value)));
      box.appendChild(pairs([["You put in", rupees(d.invested)], ["Growth", rupees(d.gain)]]));
      box.appendChild(table(d.years, [["Year", key("year")], ["A month", function (r) { return rupees(r.monthly); }, "num"], ["Put in", function (r) { return rupees(r.invested); }, "num"], ["Worth", function (r) { return rupees(r.value); }, "num"]], true));
    },
    "/v1/calc/income-tax": function (box, d) {
      var best = d.better === "old" ? d.old : d.new;
      box.appendChild(hero("Tax for " + d.year + " under the " + best.regime + " regime", rupees(best.total), d.saves ? rupees(d.saves) + " less than under the " + (best.regime === "new" ? "old" : "new") + " one." : "The same under both regimes."));
      var rows = [["Taxable income", "taxableIncome"], ["Standard deduction", "standardDeduction"], ["Other deductions", "deductions"], ["Tax on it", "taxOnIncome"], ["Rebate under 87A", "rebate87A"], ["Surcharge", "surcharge"], ["Cess", "cess"], ["Tax to pay", "total"], ["A month", "perMonth"]];
      box.appendChild(table(rows, [["", key(0)], ["New regime", function (r) { return rupees(d.new[r[1]]); }, "num"], ["Old regime", function (r) { return rupees(d.old[r[1]]); }, "num"]], true));
    },
    "/v1/calc/hra": function (box, d) {
      box.appendChild(hero("Free of tax each month", rupees(d.exempt)));
      box.appendChild(pairs([["Taxed each month", rupees(d.taxable)], ["HRA received", rupees(d.limits[0])], ["Rent less 10% of basic", rupees(d.limits[1])], ["Share of basic", rupees(d.limits[2])]]));
    },
    "/v1/calc/gratuity": function (box, d) {
      box.appendChild(hero("Gratuity", rupees(d.amount), d.eligible ? "" : "Not due yet: five years of service are needed, except on death or disability."));
      box.appendChild(pairs([["Years counted", d.yearsCounted], ["Free of tax", rupees(d.taxFree)], ["Taxed", rupees(d.taxable)]]));
    },
    "/v1/calc/ppf": function (box, d) {
      box.appendChild(hero("At the end", rupees(d.maturity)));
      box.appendChild(pairs([["You put in", rupees(d.deposited)], ["Interest", rupees(d.interest)]]));
      box.appendChild(table(d.years, [["Year", key("year")], ["Interest", function (r) { return rupees(r.interest); }, "num"], ["Balance", function (r) { return rupees(r.balance); }, "num"]], true));
    },
    "/v1/validate/{kind}/{value}": validity,
    "/v1/hsn": function (box, d) { box.appendChild(table(d, [["Code", key("code")], ["Kind", function (r) { return r.kind.toUpperCase(); }], ["Description", key("description")]], true)); },
    "/v1/rto/{code}": function (box, d) {
      box.appendChild(hero(d.code, d.office, d.state));
      box.appendChild(pairs([["Covers", d.jurisdiction], ["Notes", d.notes]]));
    },
    "/v1/mutual-funds": function (box, d) { box.appendChild(table(d, [["Scheme", key("name")], ["Plan", function (r) { return label(r.plan || ""); }], ["Option", function (r) { return r.option === "idcw" ? "IDCW" : label(r.option || ""); }], ["NAV", function (r) { return r.nav === null ? "" : "₹" + r.nav.toLocaleString("en-IN", { maximumFractionDigits: 4 }); }, "num"], ["Date", key("navDate"), "num"]])); },
    "/v1/bullion": function (box, d) {
      var gold = d.rates.filter(function (r) { return r.karat === "24K"; })[0];
      if (gold) box.appendChild(hero("Gold, 24K, " + gold.unit, rupees(gold.rupees), day(d.date)));
      box.appendChild(table(d.rates, [["Metal", function (r) { return label(r.metal) + (r.karat ? ", " + r.karat : ""); }], ["Purity", key("purity")], ["Rate", function (r) { return rupees(r.rupees) + " for " + r.unit; }, "num"], ["A gram", function (r) { return rupees(r.perGram); }, "num"], ["Change", function (r) { return r.change === undefined || r.change === null ? "" : (r.change > 0 ? "+" : "") + r.change.toLocaleString("en-IN"); }, "num"]]));
    },
    "/v1/law/{law}/{section}": function (box, d) {
      var from = form.elements.law.value;
      function other(r) { return r.old_law === from ? r.reference : r.old_reference; }
      if (d.length === 1) box.appendChild(hero(from === d[0].old_law ? d[0].old_reference + " is now" : d[0].reference + " was", other(d[0]) || "New provision", d[0].title));
      else box.appendChild(table(d, [["Section", other], ["Title", key("title")]]));
    },
    "/v1/mandi": function (box, d) {
      var money = function (name) { return function (r) { return r[name] === null || r[name] === undefined ? "" : rupees(r[name]); }; };
      box.appendChild(table(d, [["Market", key("market")], ["District", key("district")], ["Variety", key("variety")], ["Lowest", money("min_price"), "num"], ["Highest", money("max_price"), "num"], ["Most trades", money("modal_price"), "num"]]));
    },
    "/v1/air-quality": function (box, d) {
      var worst = d.filter(function (r) { return r.aqi !== null; }).sort(function (a, b) { return b.aqi - a.aqi; })[0];
      if (worst) box.appendChild(hero("Highest now, " + worst.station, worst.aqi + " " + worst.category, "Updated " + worst.updated));
      box.appendChild(table(d, [["Station", key("station")], ["AQI", key("aqi")], ["Category", key("category")], ["Main pollutant", key("main_pollutant")]]));
    },
    "/v1/festivals/{year}": function (box, d) { box.appendChild(table(d, [["Date", function (r) { return day(r.date, true); }], ["Festival", function (r) { return r.name + (r.tamil ? " (" + r.tamil + ")" : ""); }], ["Kind", function (r) { return label(r.kind) + (r.expected ? ", expected" : ""); }]], true)); },
    "/v1/thirukkural/{number}": function (box, d) {
      var kural = hero("Kural " + d.number, "", d.chapter.name + ", " + d.chapter.translation, "f-pink"), big = kural.querySelector(".big");
      big.className = "big big--text";
      d.lines.forEach(function (line, i) { if (i) big.appendChild(el("br")); big.appendChild(document.createTextNode(line)); });
      box.appendChild(kural);
      box.appendChild(pairs([["In Roman letters", d.transliteration.join(" ")], ["G. U. Pope", d.translations.pope], ["Drew and Lazarus", d.translations.drewLazarus], ["Book", d.paal.name + ", " + d.paal.translation]]));
    },
    "/v1/lgd/villages": function (box, d) { box.appendChild(table(d, [["Village", key("name")], ["Local name", key("name_local")], ["Taluk", key("subdistrict")], ["District", key("district")], ["LGD code", key("code"), "num"]])); },
    "/v1/hospitals": function (box, d) { box.appendChild(table(d, [["Hospital", key("name")], ["Address", key("address")], ["District", key("district")], ["Phone", function (r) { return [r.telephone, r.emergency ? "emergency " + r.emergency : ""].filter(Boolean).join(", "); }], ["Specialties", key("specialties")]])); }
  };

  views["/v1/thirukkural/{number}"].said = true; // its note only names the translators, as the pairs do
  handlers.generic = async function () {
    var path = form.getAttribute("data-get"), used = {}, q = new URLSearchParams();
    path = path.replace(/\{(\w+)\}/g, function (_, name) { used[name] = true; return encodeURIComponent(value(name)); });
    Array.prototype.forEach.call(form.elements, function (f) {
      if (!f.name || used[f.name]) return;
      if (f.type === "checkbox") { if (f.checked) q.set(f.name, "true"); return; }
      if (f.value.trim()) q.set(f.name, f.value.trim());
    });
    var url = path + (q.toString() ? (path.indexOf("?") < 0 ? "?" : "&") + q : "");
    var response = await fetch(url, { headers: await headers(form.hasAttribute("data-model")) });
    var type = response.headers.get("Content-Type") || "";
    if (type.indexOf("application/json") === 0) {
      var body = await response.json();
      if (!response.ok) throw new Error(body.error ? body.error.message : "Something went wrong.");
      showData(body.data, body.meta);
      return;
    }
    if (!response.ok) throw new Error("Something went wrong.");
    fileAnswer(await response.blob(), form.getAttribute("data-file") || "download");
  };

  form.addEventListener("submit", async function (event) {
    event.preventDefault();
    var button = form.querySelector("button[type=submit]");
    button.disabled = true;
    try { await handlers[tool](); } catch (e) { error(e.message); } finally { button.disabled = false; }
    // Under the form on a phone: bring the result into view.
    if (out.getBoundingClientRect().top > window.innerHeight - 160) out.scrollIntoView({ block: "start" });
  });
})();
