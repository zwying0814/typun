// 文章分类切换（对齐 ajuan 的 tabs + 过滤动画，原生实现）
(function () {
  "use strict";

  var EASE_FLIP = "cubic-bezier(0.65, 0, 0.35, 1)";
  var EASE_FADE = "cubic-bezier(0.22, 1, 0.36, 1)";

  function reduce2() {
    return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  }

  function visibleCount(list) {
    return Array.prototype.filter.call(list.querySelectorAll(".post-row"), function (r) {
      return r.style.display !== "none" && r.style.position !== "absolute";
    }).length;
  }

  function setActive(tabs, cat) {
    Array.prototype.forEach.call(tabs, function (b) {
      b.classList.toggle("active", (b.dataset.category || "") === cat);
    });
  }

  function applyFilter(list, tabs, cat, animate) {
    var rows = Array.prototype.slice.call(list.querySelectorAll(".post-row"));
    var first = new Map();
    if (animate) {
      rows.forEach(function (r) {
        if (r.style.display !== "none") first.set(r, r.getBoundingClientRect().top);
      });
    }

    rows.forEach(function (r) {
      var cats = (r.dataset.categories || "").trim().split(/\s+/);
      var show = !cat || cats.indexOf(cat) >= 0;
      if (show) {
        r.style.display = "";
        r.style.opacity = "1";
        r.style.transform = "none";
      } else {
        r.style.display = "none";
      }
    });

    setActive(tabs, cat);

    if (animate) {
      rows.forEach(function (r) {
        if (r.style.display === "none") return;
        // 只保留 FLIP 位移（原有卡片平移归位），新出现的卡片直接显示，不做上浮淡入
        var prev = first.get(r);
        if (prev === undefined) return;
        var last = r.getBoundingClientRect().top;
        var dy = prev - last;
        if (Math.abs(dy) > 1) {
          r.animate(
            [{ transform: "translateY(" + dy + "px)" }, { transform: "translateY(0)" }],
            { duration: 320, easing: EASE_FLIP }
          );
        }
      });
    }

    var countEl = document.getElementById("article-count");
    if (countEl) countEl.textContent = "共 " + visibleCount(list) + " 篇";
  }

  function init() {
    var root = document.getElementById("article-filter");
    if (!root) return;
    var list = root.querySelector("#article-list");
    var tabs = root.querySelectorAll(".cat-tab");
    var search = root.querySelector("#article-search");
    var clearBtn = root.querySelector("#article-search-clear");
    if (!list || root.dataset.bound === "1") return;
    root.dataset.bound = "1";

    var hasTabs = tabs.length > 0;

    function currentCategory() {
      var active = root.querySelector(".cat-tab.active");
      return active ? (active.dataset.category || "") : (root.dataset.activeCategory || "");
    }

    function apply(cat, q, animate) {
      var query = (q || "").trim().toLowerCase();
      var rows = Array.prototype.slice.call(list.querySelectorAll(".post-row"));
      var first = new Map();
      if (animate) {
        rows.forEach(function (r) {
          if (r.style.display !== "none" && r.style.position !== "absolute") {
            first.set(r, r.getBoundingClientRect().top);
          }
        });
      }

      rows.forEach(function (r) {
        var cats = (r.dataset.categories || "").trim().split(/\s+/);
        var haystack = (r.dataset.search || "").toLowerCase();
        var show = (!cat || cats.indexOf(cat) >= 0) && (!query || haystack.indexOf(query) >= 0);
        if (show) {
          // 若该行正在淡出，取消淡出并恢复
          if (r.__hideTimer) {
            clearTimeout(r.__hideTimer);
            r.__hideTimer = 0;
          }
          var wasHidden = r.style.display === "none";
          r.style.display = "";
          r.style.position = "";
          r.style.top = "";
          r.style.left = "";
          r.style.right = "";
          r.style.transition = "";
          r.style.opacity = "";
          r.style.transform = "none";
          if (wasHidden) {
            r.__entered = true;
          }
        } else if (r.style.display !== "none" && r.style.position !== "absolute") {
          // 淡出：脱离文档流固定在原位，透明度渐隐，避免剩余行位置突变
          r.style.top = r.offsetTop + "px";
          r.style.left = "0";
          r.style.right = "0";
          r.style.position = "absolute";
          if (animate && !reduce2()) {
            r.style.transition = "opacity .18s " + EASE_FADE;
            r.style.opacity = "0";
            r.__hideTimer = setTimeout(function () {
              r.__hideTimer = 0;
              r.style.display = "none";
              r.style.position = "";
              r.style.top = "";
              r.style.left = "";
              r.style.right = "";
              r.style.transition = "";
              r.style.opacity = "";
            }, 200);
          } else {
            r.style.display = "none";
          }
        }
      });

      if (hasTabs) setActive(tabs, cat);

      if (animate) {
        rows.forEach(function (r) {
          if (r.style.display === "none" || r.style.position === "absolute") return;
          if (r.__entered) {
            // 新出现的行：纯淡入（对齐 ajuan 的 opacity 0.18s，无位移）
            r.__entered = false;
            r.animate(
              [{ opacity: 0 }, { opacity: 1 }],
              { duration: 180, easing: EASE_FADE }
            );
            return;
          }
          // 保留的行：FLIP 平移归位
          var prev = first.get(r);
          if (prev === undefined) return;
          var last = r.getBoundingClientRect().top;
          var dy = prev - last;
          if (Math.abs(dy) > 1) {
            r.animate(
              [{ transform: "translateY(" + dy + "px)" }, { transform: "translateY(0)" }],
              { duration: 320, easing: EASE_FLIP }
            );
          }
        });
      }

      var countEl = document.getElementById("article-count");
      if (countEl) countEl.textContent = "共 " + visibleCount(list) + " 篇";
    }

    if (hasTabs) {
      Array.prototype.forEach.call(tabs, function (btn) {
        btn.addEventListener("click", function () {
          var cat = btn.dataset.category || "";
          apply(cat, search ? search.value : "", true);
          try {
            var url = cat ? "/category/" + cat : "/articles";
            var q = (search && search.value || "").trim();
            if (q) url += "?q=" + encodeURIComponent(q);
            history.replaceState(null, "", url);
          } catch (e) {}
        });
      });
    }

    if (search) {
      var debounceTimer = 0;
      search.addEventListener("input", function () {
        if (clearBtn) clearBtn.classList.toggle("visible", search.value.length > 0);
        clearTimeout(debounceTimer);
        debounceTimer = setTimeout(function () {
          apply(currentCategory(), search.value, true);
          try {
            var q = search.value.trim();
            var base = hasTabs && currentCategory() ? "/category/" + currentCategory() : "/articles";
            var url = base + (q ? "?q=" + encodeURIComponent(q) : "");
            history.replaceState(null, "", url);
          } catch (e) {}
        }, 180);
      });
      search.addEventListener("keydown", function (e) {
        if (e.key === "Escape") {
          search.value = "";
          if (clearBtn) clearBtn.classList.remove("visible");
          apply(currentCategory(), "", true);
        }
      });
    }

    if (clearBtn) {
      clearBtn.addEventListener("click", function () {
        search.value = "";
        clearBtn.classList.remove("visible");
        apply(currentCategory(), "", true);
        search.focus();
      });
      clearBtn.classList.toggle("visible", search.value.length > 0);
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
  document.addEventListener("swup:content:replace", init);
})();
