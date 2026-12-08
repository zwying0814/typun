// 导航圆点 FLIP 动画 + 换页滚动重置（原生 Web Animations API，无第三方库）
(function () {
  "use strict";

  var reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  // 记录旧圆点相对视口的位置（body 替换前调用）
  function snapshotDot() {
    var dot = document.getElementById("nav-dot");
    if (dot) {
      var r = dot.getBoundingClientRect();
      window.__navDotX = r.left + r.width / 2;
    } else {
      window.__navDotX = null;
    }
  }

  // body 替换后：新圆点从旧位置 FLIP 滑到新位置（对应原版 layoutId="nav-dot" 弹簧效果）
  function animateDot() {
    var dot = document.getElementById("nav-dot");
    if (!dot) return;
    var r = dot.getBoundingClientRect();
    var newX = r.left + r.width / 2;
    var oldX = window.__navDotX;
    if (oldX == null || reduce || Math.abs(newX - oldX) < 1) {
      positionDot(dot);
      return;
    }
    var dx = oldX - newX;
    dot.animate(
      [{ transform: "translateX(" + dx + "px)" }, { transform: "translateX(0px)" }],
      // 原版弹簧 stiffness 420 / damping 36 的近似时长与曲线
      { duration: 450, easing: "cubic-bezier(0.22, 1, 0.36, 1)", fill: "both" }
    );
  }

  function positionDot(dot) {
    // 对齐激活项底部（纯展示兜底，正常由 CSS 定位）
    var active = document.querySelector(".nav a.active");
    if (active) {
      var r = active.getBoundingClientRect();
      var nr = dot.parentElement.getBoundingClientRect();
      dot.style.left = r.left - nr.left + r.width / 2 - 2 + "px";
    }
  }

  // 头部被 hx-preserve 保留后，需要根据当前 URL 手动同步导航的高亮项
  function syncActiveNav() {
    var path = window.location.pathname;
    var isArticleArea = path.indexOf("/articles") === 0 || path.indexOf("/category/") === 0 || path.indexOf("/tag/") === 0;
    document.querySelectorAll(".nav a, .mobile-nav a").forEach(function (a) {
      var href = a.getAttribute("href");
      if (!href) return;
      var active;
      if (href === "/") {
        active = path === "/";
      } else if (href === "/articles") {
        active = isArticleArea;
      } else {
        active = path.indexOf(href) === 0;
      }
      a.classList.toggle("active", active);
    });
  }

  // 圆点默认水平居中于激活项
  document.addEventListener("DOMContentLoaded", function () {
    syncActiveNav();
    var dot = document.getElementById("nav-dot");
    if (dot) positionDot(dot);
  });

  // Swup 换页流程中做 FLIP
  document.addEventListener("swup:visit:start", snapshotDot);
  document.addEventListener("swup:page:view", function () {
    syncActiveNav();
    var dot = document.getElementById("nav-dot");
    if (dot) positionDot(dot);
    animateDot();
    // 整页换页后把内容区滚动归零（局部片段交换不归零）
    var scroller = document.getElementById("site-scroll");
    if (scroller && !window.location.hash) scroller.scrollTop = 0;
  });
})();
