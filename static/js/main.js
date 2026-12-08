// 交互增强 + Swup 启动（换页引擎：容器替换 + 自带 fade 主题 + 悬停预加载）
(function () {
  "use strict";

  // 判断 a 的 href 是否就是当前页面（忽略 hash）
  function isSamePage(href) {
    if (!href || href.charAt(0) === "#") return false;
    var url;
    try {
      url = new URL(href, window.location.href);
    } catch (e) {
      return false;
    }
    if (url.origin !== window.location.origin) return false;
    return url.pathname === window.location.pathname && url.search === window.location.search;
  }

  // 点击「当前页」的链接时不再发起请求 / 重新加载
  document.addEventListener(
    "click",
    function (event) {
      var a = event.target.closest ? event.target.closest("a[href]") : null;
      if (!a) return;
      if (a.target && a.target !== "_self") return;
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      if (isSamePage(a.getAttribute("href"))) {
        event.preventDefault();
        event.stopPropagation();
        // 移动端：点在当前页链接时顺手收起菜单
        var nav = document.getElementById("mobile-nav");
        if (nav && nav.classList.contains("open")) {
          nav.classList.remove("open");
          var btn = document.getElementById("menu-btn");
          if (btn) btn.setAttribute("aria-expanded", "false");
        }
      }
    },
    true
  );

  // 移动端菜单
  document.addEventListener("click", function (event) {
    var btn = event.target.closest ? event.target.closest("#menu-btn") : null;
    if (!btn) return;

    var nav = document.getElementById("mobile-nav");
    if (!nav) return;

    var open = nav.classList.toggle("open");
    btn.setAttribute("aria-expanded", String(open));
  });

  // Pjax 换页时自动收起移动菜单 → swup
  document.addEventListener("swup:visit:start", function () {
    var nav = document.getElementById("mobile-nav");
    if (nav && nav.classList.contains("open")) {
      nav.classList.remove("open");
      var btn = document.getElementById("menu-btn");
      if (btn) btn.setAttribute("aria-expanded", "false");
    }
  });

  // 表单局部提交（替代 htmx hx-post）：提交后用响应中的片段替换目标元素
  document.addEventListener("submit", function (event) {
    var form = event.target.closest ? event.target.closest("form[data-fragment-form]") : null;
    if (!form) return;
    event.preventDefault();

    var targetSel = form.dataset.fragmentTarget;
    var submitBtn = form.querySelector("button[type=submit]");
    if (submitBtn) submitBtn.disabled = true;

    fetch(form.action, { method: "POST", body: new FormData(form) })
      .then(function (res) {
        if (!res.ok) throw new Error("HTTP " + res.status);
        return res.text();
      })
      .then(function (html) {
        var doc = new DOMParser().parseFromString(html, "text/html");
        var fresh = targetSel ? doc.querySelector(targetSel) : null;
        var target = targetSel ? document.querySelector(targetSel) : null;
        if (fresh && target) {
          target.replaceWith(fresh);
          document.dispatchEvent(new CustomEvent("typun:fragment", { detail: { target: fresh } }));
        }
      })
      .catch(function () {})
      .then(function () {
        if (submitBtn) submitBtn.disabled = false;
      });
  });

  // Swup 启动：只替换内容区（头部/页脚持久，指针不闪变）；
  // 自带效果：fade-theme（out/in 交叉淡化）+ preload（悬停预加载）。
  function start() {
    if (typeof Swup !== "function") return;
    window.swup = new Swup({
      containers: ["#site-scroll"],
      animateHistoryBrowsing: false,
      plugins: [
        new SwupFadeTheme({ mainElement: "#site-scroll" }),
        new SwupPreloadPlugin(),
      ],
    });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
})();
