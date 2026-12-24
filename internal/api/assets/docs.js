// The API reference: the filter fields over the two lists of APIs (/docs and the list
// beside every API page), and the list's box, which is open on wide screens only.
(function () {
  "use strict";
  document.querySelectorAll("input[data-filter]").forEach(function (field) {
    var list = document.getElementById(field.getAttribute("data-filter")), none = list.querySelector("[data-none]");
    var items = Array.prototype.map.call(list.querySelectorAll("[data-item]"), function (node) {
      return { node: node, text: (node.getAttribute("data-item") + " " + node.textContent).toLowerCase() };
    });
    var sections = list.querySelectorAll("[data-section]");
    function draw() {
      var words = field.value.toLowerCase().split(/\s+/).filter(Boolean), found = 0;
      items.forEach(function (item) {
        var show = words.every(function (word) { return item.text.indexOf(word) >= 0; });
        item.node.hidden = !show;
        if (show) found++;
      });
      sections.forEach(function (section) {
        var empty = !section.querySelector("[data-item]:not([hidden])");
        section.hidden = empty;
        var link = section.id && document.querySelector('.ref-cats a[href="#' + section.id + '"]');
        if (link) link.parentNode.hidden = empty;
      });
      none.hidden = !words.length;
      none.textContent = found ? found + (found === 1 ? " API matches." : " APIs match.") : "No API matches “" + field.value.trim() + "”.";
    }
    field.addEventListener("input", draw);
    if (field.value) draw(); // the browser may bring a typed value back
  });

  var all = document.getElementById("ref-all");
  if (!all) return;
  var wide = matchMedia("(min-width: 62.51rem)");
  wide.addEventListener("change", function () { all.open = wide.matches; });
  // Bring the current API into view inside the list, without moving the page.
  var here = all.querySelector("[aria-current]"), box = all.querySelector(".ref-scroll");
  if (here && wide.matches) box.scrollTop = here.getBoundingClientRect().top - box.getBoundingClientRect().top - box.clientHeight / 3;
})();
