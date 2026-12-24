// The home page: the poster that sets an amount in words to fill its field, the digits
// below it and the list of APIs. The page arrives complete, with real answers for its
// first amount; this script asks for other amounts and arranges what is there.
(function () {
  "use strict";
  var $ = function (selector, root) { return (root || document).querySelector(selector); };
  var all = function (selector, root) { return [].slice.call((root || document).querySelectorAll(selector)); };
  function el(tag, attrs) {
    var node = document.createElement(tag);
    for (var name in attrs) if (attrs[name] != null) node.setAttribute(name, attrs[name]);
    for (var i = 2; i < arguments.length; i++) node.append(arguments[i]);
    return node;
  }
  var show = $("#show"), poster = $("#poster"), words = $("#words"), stripes = $("#stripes"), input = $("#n");
  var say = $("#say"), heard = $("#heard"), json = $("#json"), digits = $("#digits");
  if (!poster || !document.fonts || !window.AbortController) { if (show) show.classList.remove("wait"); return; }

  // Not innerWidth: a phone reports that wider while something overflows.
  function pageWidth() { return document.documentElement.clientWidth; }
  var still = matchMedia("(prefers-reduced-motion: reduce)");

  document.addEventListener("click", function (event) {
    var button = event.target.closest("[data-copy]");
    if (!button) return;
    var from = $(button.dataset.copy);
    function said(text) { button.textContent = text; setTimeout(function () { button.textContent = "Copy"; }, 1600); }
    function select() { getSelection().selectAllChildren(from); said("Selected"); }
    if (!navigator.clipboard) return select();
    navigator.clipboard.writeText(from.textContent).then(function () { said("Copied"); }, select);
  });

  // ---- setting words to fill a rectangle ----
  // Anek has a width axis (75 to 125). Every line is made exactly as wide as the field,
  // and one width for all lines is chosen so that the lines also fill its height.
  var FACE = { en: "Anek Latin", hi: "Poster Deva", ta: "Poster Taml" };
  var STOPS = ["condensed", "semi-condensed", "normal", "semi-expanded", "expanded"]; // 75 to 125
  var pen = document.createElement("canvas").getContext("2d");
  var ruler = el("div", { "aria-hidden": "true", style: "position:absolute;left:-9999px;top:0;visibility:hidden;white-space:pre;font-size:100px;font-weight:800;line-height:1" });

  // widths gives each text's width per pixel of font size, at 75%, 100% and 125%.
  function widths(texts, face) {
    ruler.style.fontFamily = '"' + face + '","Anek Latin"';
    ruler.replaceChildren.apply(ruler, [75, 100, 125].flatMap(function (stretch) {
      return texts.map(function (text) { return el("span", { style: "display:inline-block;font-stretch:" + stretch + "%" }, text); });
    }));
    document.body.append(ruler);
    var n = texts.length, found = all("span", ruler).map(function (span) { return span.getBoundingClientRect().width / 100; });
    ruler.remove();
    return texts.map(function (_, i) { return [found[i], found[n + i], found[2 * n + i]]; });
  }
  function widthAt(w, t) { return t < 0.5 ? w[0] + (w[1] - w[0]) * t * 2 : w[1] + (w[2] - w[1]) * (t - 0.5) * 2; }

  // breaks cuts the words into k lines, as even as they can be.
  function breaks(w, k) {
    var n = w.length, best = [];
    function sum(i, j) { return w.slice(i, j).reduce(function (a, b) { return a + b; }, 0) + (j - i - 1) * 0.22; }
    for (var l = 0; l <= k; l++) best.push(Array(n + 1).fill([Infinity, []]));
    best[0][0] = [0, []];
    for (l = 1; l <= k; l++) for (var j = l; j <= n; j++) for (var i = l - 1; i < j; i++) {
      var cost = best[l - 1][i][0] + Math.pow(sum(i, j), -2);
      if (cost < best[l][j][0]) best[l][j] = [cost, best[l - 1][i][1].concat([[i, j]])];
    }
    return best[k][n][1];
  }

  function setWords(box, text, lang) {
    var W = box.clientWidth, H = box.clientHeight, GAP = 0.07;
    if (!W || !H) return;
    var face = FACE[lang], parts = text.split(" ").flatMap(function (word) { return lang === "en" && word.includes("-") ? word.split(/(?<=-)/) : [word]; });
    var each = widths(parts, face).map(function (w) { return w[1]; });
    pen.font = '800 100px "' + face + '","Anek Latin"';
    pen.fontStretch = "normal";
    var metrics = pen.measureText("x"), lift = (metrics.fontBoundingBoxAscent - metrics.fontBoundingBoxDescent) / 200;
    var pick = null;
    for (var k = 1; k <= Math.min(parts.length, 9); k++) {
      var lines = breaks(each, k).map(function (cut) { return parts.slice(cut[0], cut[1]).join(" ").replace(/- /g, "-"); });
      var measured = widths(lines, face);
      // Letters change form with the width (Tamil து loses its loop when narrow), so ink
      // is measured at each width.
      var inks = STOPS.map(function (stop) {
        pen.fontStretch = stop;
        return lines.map(function (line) { var b = pen.measureText(line); return [b.actualBoundingBoxAscent / 100, b.actualBoundingBoxDescent / 100]; });
      });
      var inkAt = function (t) {
        var low = inks[Math.floor(t * 4)], high = inks[Math.ceil(t * 4)];
        return low.map(function (ink, i) { return [Math.max(ink[0], high[i][0]), Math.max(ink[1], high[i][1])]; });
      };
      var plan = function (t) {
        var ink = inkAt(t), size = measured.map(function (w) { return W / widthAt(w, t); });
        return [size, size.reduce(function (sum, s, i) { return sum + s * (ink[i][0] + ink[i][1] + GAP); }, 0) - size[size.length - 1] * GAP];
      };
      var low = 0, high = 1;
      if (plan(1)[1] > H) low = 1; else if (plan(0)[1] < H) high = 0;
      else for (var i = 0; i < 24; i++) { var middle = (low + high) / 2; if (plan(middle)[1] > H) low = middle; else high = middle; }
      var result = plan(high), shrink = Math.min(1, H / result[1]);
      var sizes = result[0].map(function (s) { return s * shrink; }), height = result[1] * shrink;
      // Prefer a full field, then lines close to each other in size.
      var score = (height / H) * Math.pow(shrink, 2.2) * Math.pow(Math.min.apply(0, sizes) / Math.max.apply(0, sizes), 0.35);
      if (!pick || score > pick.score) pick = { score: score, lines: lines, sizes: sizes, ink: inkAt(high), t: high, height: height };
    }
    var y = Math.max(0, (H - pick.height) / 2);
    box.replaceChildren.apply(box, pick.lines.flatMap(function (line, i) {
      var s = pick.sizes[i], base = y + pick.ink[i][0] * s;
      y = base + (pick.ink[i][1] + GAP) * s;
      return [el("span", { class: "ln", style: "font-size:" + s.toFixed(2) + "px;font-stretch:" + (75 + 50 * pick.t).toFixed(1) + "%;top:" + (base - lift * s).toFixed(1) + "px" }, line), " "];
    }));
  }

  // setLine fits one line into a stripe; words too long for a readable size wrap instead.
  function setLine(box, max, min) {
    var w = widths([box.textContent], FACE[box.lang])[0], W = box.clientWidth, s = Math.min(max, W / w[0]);
    box.classList.toggle("wrap", s < min);
    if (s < min) return;
    var room = W / s, t = room >= w[2] ? 1 : room >= w[1] ? 0.5 + 0.5 * (room - w[1]) / (w[2] - w[1]) : 0.5 * (room - w[0]) / (w[1] - w[0]);
    box.style.fontSize = s + "px";
    box.style.fontStretch = Math.max(75, Math.min(112, 75 + 50 * Math.max(0, t) - 0.4)) + "%";
  }

  // ---- the poster ----
  var FIELD = { ta: "f-pink", hi: "f-citron", en: "f-ink" }, NAME = { en: "English", hi: "Hindi", ta: "Tamil" }, ORDER = ["ta", "en", "hi"];
  var header = $("body > header"), theme = $('meta[name="theme-color"]');
  var COLOUR = { ta: "#ff8aba", hi: "#e9e42b", en: "#05302f" };
  var lang = "ta", amount = input.defaultValue.replace(/,/g, ""), problem = "", spoken = {}, answers = JSON.parse($("#answers").textContent), cache = {};
  spoken[words.lang] = words.textContent;
  all(".t", stripes).forEach(function (t) { spoken[t.lang] = t.textContent; });

  function wordsPath(number, l) { return "/v1/words/" + encodeURIComponent(number) + "?style=currency&lang=" + l; }
  function digitsPath(number) { return "/v1/format/number/" + encodeURIComponent(number); }

  // get answers with the parsed body; an error carries a sentence a person can read.
  async function get(path, signal) {
    if (cache[path]) return cache[path];
    var response, body = null;
    try { response = await fetch(path, { signal: signal }); } catch (error) {
      if (error.name === "AbortError") throw error;
      throw new Error("No answer from the API. Check your connection and try again.");
    }
    try { body = await response.json(); } catch (error) { if (error.name === "AbortError") throw error; }
    if (!response.ok || !body) {
      var failed = new Error(body && body.error && body.error.message || "The API answered with status " + response.status + ".");
      failed.status = response.status;
      failed.body = body;
      throw failed;
    }
    return (cache[path] = body);
  }

  function showJSON(text, mark) {
    var quoted = mark && JSON.stringify(mark), at = quoted ? text.indexOf(quoted) : -1;
    if (at < 0) json.textContent = text;
    else json.replaceChildren(text.slice(0, at), el("b", {}, quoted), text.slice(at + quoted.length));
  }

  function fitStripes() {
    var phone = pageWidth() < 700;
    all(".t", stripes).forEach(function (t) { if (t.textContent) setLine(t, phone ? 30 : 54, phone ? 18 : 24); });
  }

  function draw() {
    poster.className = "h-poster field-bg " + FIELD[lang];
    header.className = "field-bg " + FIELD[lang];
    document.body.className = "l-" + lang;
    if (theme) theme.content = COLOUR[lang];
    words.lang = problem ? "en" : lang;
    setWords(words, problem || spoken[lang], words.lang);
    stripes.replaceChildren.apply(stripes, ORDER.filter(function (l) { return l !== lang; }).map(function (l) {
      var button = el("button", { type: "button", class: "h-stripe field-bg " + FIELD[l], "data-l": l },
        el("span", { class: "t", lang: l }, problem ? "" : spoken[l]), el("span", { class: "n" }, problem ? "" : "Show " + NAME[l]));
      button.disabled = !!problem;
      return button;
    }));
    fitStripes();
    $("#req").textContent = 'curl "' + location.origin + "/v1/words/" + (amount ? encodeURIComponent(amount) : "{number}") + "?style=currency&lang=" + lang + '&utm_medium=home"';
    if (!problem) showJSON(answers[lang], spoken[lang]);
    show.classList.remove("wait");
  }

  // The size is the style sheet's; it needs the width of the longest of the nine.
  function fitDigits() {
    var phone = pageWidth() <= 700, range = document.createRange(), most = 0;
    digits.classList.remove("long");
    all(".num", digits).forEach(function (n) {
      range.selectNodeContents(n);
      most = Math.max(most, range.getBoundingClientRect().width / parseFloat(getComputedStyle(n).fontSize));
    });
    if (!most) return;
    digits.style.setProperty("--fit", (0.99 / most).toFixed(4));
    digits.classList.toggle("long", phone && (digits.clientWidth - 104) / most < 22);
  }
  function drawDigits(scripts) {
    var path = amount ? digitsPath(amount) : "/v1/format/number/{number}", link = $("#dreq");
    $("code", link).textContent = "GET " + path;
    if (amount) link.href = path + "?utm_medium=home"; else link.removeAttribute("href");
    all(".num", digits).forEach(function (n) { n.textContent = "₹" + (scripts ? scripts[n.dataset.s] : ""); });
    if (scripts) fitDigits();
  }

  var running = null, timer = 0;
  async function ask() {
    if (running) running.abort();
    var control = running = new AbortController(), number = input.value.trim().replace(/[₹,\s_]/g, "");
    heard.textContent = "";
    if (/^\.*$/.test(number)) {
      amount = ""; problem = "type an amount"; say.textContent = "For example 1,25,000.50"; json.textContent = "No amount yet.";
      draw(); drawDigits(null);
      return;
    }
    amount = number;
    say.textContent = "Asking the API";
    try {
      // The words first: they refuse what is not an amount, which saves the other calls.
      var first = await get(wordsPath(number, lang), control.signal), got = {};
      var rest = ORDER.filter(function (l) { return l !== lang; });
      var others = await Promise.all(rest.map(function (l) { return get(wordsPath(number, l), control.signal); }).concat(get(digitsPath(number), control.signal)));
      got[lang] = first; rest.forEach(function (l, i) { got[l] = others[i]; });
      ORDER.forEach(function (l) { spoken[l] = got[l].data.words; answers[l] = JSON.stringify(got[l], null, 2); });
      problem = ""; say.textContent = ""; heard.textContent = spoken[lang];
      draw(); drawDigits(others[2].data.scripts);
    } catch (error) {
      if (control.signal.aborted) return;
      control.abort();
      problem = error.status === 429 ? "too many requests" : error.status === 400 || error.status === 404 ? "not an amount" : "no answer";
      say.textContent = error.message;
      json.textContent = error.body ? JSON.stringify(error.body, null, 2) : error.message;
      draw(); drawDigits(null);
    }
  }
  function later(wait) { clearTimeout(timer); timer = setTimeout(ask, wait); }

  // A long amount gets smaller figures, so that all of it can be read.
  function sizeInput() {
    var full = parseFloat(getComputedStyle(input.parentElement).fontSize);
    input.style.fontSize = Math.max(16 / full, Math.min(1, input.clientWidth / full / (input.value.length * 0.5))) + "em";
  }
  // Indian grouping while typing, without moving the caret.
  function group(text) {
    if (!/^[\d,]*\.?\d*$/.test(text)) return text;
    var cut = text.replace(/,/g, "").split(".");
    return cut[0].replace(/(\d)(?=(\d\d)+\d$)/g, "$1,") + (cut[1] === undefined ? "" : "." + cut[1]);
  }
  input.addEventListener("input", function () {
    var behind = input.value.slice(input.selectionEnd).replace(/,/g, "").length, grouped = group(input.value);
    if (grouped !== input.value) {
      input.value = grouped;
      var at = grouped.length;
      while (behind > 0 && at > 0) { at--; if (grouped[at] !== ",") behind--; }
      input.setSelectionRange(at, at);
    }
    sizeInput();
    later(350);
  });
  // The whole line is the field, also where small figures leave room around the input.
  input.parentElement.addEventListener("click", function () { input.focus(); });
  $("#amount").addEventListener("submit", function (event) { event.preventDefault(); later(0); });
  $("#amount").addEventListener("click", function (event) {
    var link = event.target.closest("[data-n]");
    if (!link || event.ctrlKey || event.metaKey || event.shiftKey) return;
    event.preventDefault();
    input.value = link.dataset.n;
    sizeInput();
    later(0);
  });

  stripes.addEventListener("click", function (event) {
    var button = event.target.closest("[data-l]");
    if (!button) return;
    var was = lang;
    function swap() {
      lang = button.dataset.l;
      heard.textContent = spoken[lang];
      draw();
      $('[data-l="' + was + '"]', stripes).focus({ preventScroll: true });
    }
    if (!document.startViewTransition || still.matches) return swap();
    button.style.viewTransitionName = "field";
    var move = document.startViewTransition(function () { button.style.viewTransitionName = ""; swap(); words.style.viewTransitionName = "field"; });
    move.ready.catch(function () {}); // a hidden tab skips the animation, the swap still happens
    move.finished.catch(function () {}).then(function () { words.style.viewTransitionName = ""; });
  });

  // ---- the list ----
  var list = $("#list"), find = $("#q"), cap = $("#cap"), none = $("#none"), idle = cap.textContent, details = false, samples = null;
  var cats = all(".h-cat", list).map(function (box) {
    var title = $("h3", box).firstChild.textContent;
    return { box: box, list: $("ul", box), count: $("h3 span", box), apis: all("li", box).map(function (li) {
      var name = $(".name", li).textContent;
      return { li: li, name: name.toLowerCase(), text: [name, $(".tagline", li).textContent, $(".name", li).pathname.split("/").pop(), title, $(".path", li).textContent].join(" ").toLowerCase() };
    }) };
  });
  var total = cats.reduce(function (sum, cat) { return sum + cat.apis.length; }, 0);

  function drawList() {
    var terms = find.value.toLowerCase().split(/\s+/).filter(Boolean), hits = 0, rows = details || terms.length > 0;
    cats.forEach(function (cat) {
      var mine = cat.apis.filter(function (api) { return terms.every(function (term) { return api.text.includes(term); }); });
      // The APIs with the word in their name come first.
      if (terms.length) mine.sort(function (a, b) { return b.name.includes(terms[0]) - a.name.includes(terms[0]); });
      cat.list.replaceChildren.apply(cat.list, mine.map(function (api) { return api.li; }));
      cat.box.hidden = !mine.length;
      cat.count.textContent = mine.length;
      hits += mine.length;
    });
    list.classList.toggle("rows", rows);
    all(".h-view button").forEach(function (button) { button.setAttribute("aria-pressed", String((button.dataset.v === "rows") === rows)); });
    none.hidden = hits > 0;
    $("span", none).textContent = find.value.trim();
    $("#found").textContent = terms.length ? hits + " of " + total + " APIs match" : "";
    if (terms.length) cap.replaceChildren(el("b", {}, hits + " of " + total + " match")); else cap.textContent = idle;
  }
  function peek(event) {
    var name = event.target.closest && event.target.closest(".name");
    if (!name || list.classList.contains("rows")) return;
    var li = name.parentElement;
    cap.replaceChildren(el("span", {}, el("b", {}, name.textContent), $(".tagline", li).textContent), el("code", {}, $(".path", li).textContent));
  }
  list.addEventListener("pointerover", peek);
  list.addEventListener("focusin", peek);
  find.addEventListener("input", function () { if (!find.value) details = false; drawList(); });
  $(".h-view").addEventListener("click", function (event) {
    var button = event.target.closest("[data-v]");
    if (!button) return;
    details = button.dataset.v === "rows";
    if (!details) find.value = "";
    drawList();
  });
  // Sample answers are the documented ones, fetched once when the first is opened.
  // "toggle" does not bubble, so it is caught on the way down.
  list.addEventListener("toggle", function (event) {
    var box = event.target, pre = $("pre", box);
    if (!box.open || !box.dataset.sample || pre.textContent) return;
    pre.textContent = "Loading";
    samples = samples || fetch("/play/samples.json").then(function (response) { if (!response.ok) throw new Error(); return response.json(); });
    samples.then(function (known) { pre.textContent = known[box.dataset.sample] || "There is no sample answer for this one. Its reference page describes the fields."; }, function () {
      samples = null;
      pre.textContent = "";
      box.open = false;
    });
  }, true);
  if (find.value) drawList();

  // ---- start and resize ----
  function start() {
    draw();
    fitDigits();
    // A browser that comes back to the page may have kept what was typed.
    if (input.value !== input.defaultValue) { sizeInput(); later(0); }
  }
  var needed = ['800 20px "Anek Latin"'].map(function (font) { return document.fonts.load(font); });
  needed.push(document.fonts.load('800 20px "Poster Taml"', "அ"), document.fonts.load('800 20px "Poster Deva"', "क"));
  Promise.all(needed).then(start, start);
  Promise.all(all(".num", digits).map(function (n) { return document.fonts.load("700 20px Digits", n.textContent); })).then(fitDigits, fitDigits);
  var wide = pageWidth(), tall = 0, settle = 0;
  addEventListener("resize", function () {
    clearTimeout(settle);
    settle = setTimeout(function () {
      // The address bar of a phone changes the height while scrolling; the poster keeps its place then.
      if (pageWidth() === wide && (pageWidth() < 700 || words.clientHeight === tall)) return;
      wide = pageWidth(); tall = words.clientHeight;
      draw(); fitDigits();
    }, 120);
  });
})();
