// 入场过渡动画（原生 IntersectionObserver + Web Animations API，无第三方库）
// 用法：data-reveal 或 data-reveal="延迟秒数" 标记元素；data-stagger 容器内子元素依次入场
// 首次进入：CSS 预隐藏（html.js），进入视口时 淡入 + 上浮，播放一次。
// 站内换页：swup fade-theme 负责整页淡出/淡入；淡入完成后重播「空白一拍 → 淡入 + 上浮」。
(function () {
  "use strict";

  var reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var EASE = "cubic-bezier(0.22, 1, 0.36, 1)";
  var hasIO = "IntersectionObserver" in window;

  function showAll() {
    document.documentElement.classList.remove("js");
  }

  // 首屏：进入视口时播放 淡入 + 上浮（只播放一次）。时长单位：毫秒。
  function observeReveal(el, distance, duration, delay, margin) {
    var io = new IntersectionObserver(
      function (entries, obs) {
        entries.forEach(function (entry) {
          if (!entry.isIntersecting) return;
          obs.unobserve(entry.target);
          var target = entry.target;
          var anim = target.animate(
            [
              { opacity: 0, transform: "translateY(" + distance + "px)" },
              { opacity: 1, transform: "translateY(0)" }
            ],
            { duration: duration, delay: delay, easing: EASE, fill: "both" }
          );
          anim.onfinish = function () {
            target.style.opacity = "1";
            target.style.transform = "translateY(0)";
            target.style.willChange = "auto";
          };
        });
      },
      { rootMargin: "0px 0px " + margin + " 0px", threshold: 0 }
    );
    io.observe(el);
  }

  function initReveal() {
    if (reduce || !hasIO) {
      showAll();
      return;
    }

    document.querySelectorAll("[data-reveal]").forEach(function (el) {
      if (el.dataset.revealReady) return;
      el.dataset.revealReady = "1";
      var delay = parseFloat(el.dataset.reveal) || 0; // 秒
      observeReveal(el, 10, 500, delay * 1000, "-40px");
    });

    document.querySelectorAll("[data-stagger]").forEach(function (box) {
      Array.prototype.forEach.call(box.children, function (child, index) {
        if (child.dataset.revealReady) return;
        child.dataset.revealReady = "1";
        observeReveal(child, 8, 450, index * 50, "-60px");
      });
    });
  }

  // 站内换页：换页过渡完全交给 swup（fade-theme 淡出/淡入容器）。
  // 这里只做一件事：新 DOM 就位后立即使内容可见（覆盖 CSS 预隐藏），
  // 让内容随容器淡入呈现，不再重播任何上浮/二次淡入动画。
  function markNavNodes() {
    document.querySelectorAll("[data-reveal]").forEach(function (el) {
      if (el.dataset.revealReady) return;
      el.dataset.revealReady = "1";
      el.style.opacity = "1";
      el.style.transform = "none";
    });
    document.querySelectorAll("[data-stagger]").forEach(function (box) {
      Array.prototype.forEach.call(box.children, function (child) {
        if (child.dataset.revealReady) return;
        child.dataset.revealReady = "1";
        child.style.opacity = "1";
        child.style.transform = "none";
      });
    });
  }

  function boot() {
    initReveal();
    document.addEventListener("swup:content:replace", function () {
      markNavNodes();
    });
    document.addEventListener("swup:visit:fail", function () {
      markNavNodes();
    });
    // 局部片段交换（如留言板/评论列表）为新节点补入场动画
    document.addEventListener("typun:fragment", function () {
      initReveal();
    });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
