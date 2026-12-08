// 浮动静止滚动条（原生实现，对齐 ajuan 的 FloatingScrollbar）
(function () {
  "use strict";

  var MIN_THUMB_HEIGHT = 36;

  var scroller = null;
  var track = null;
  var thumb = null;
  var ro = null;
  var frame = 0;
  var hideTimer = null;
  var drag = null;

  function update() {
    cancelAnimationFrame(frame);
    frame = requestAnimationFrame(function () {
      if (!scroller || !track || !thumb) return;
      var scrollHeight = scroller.scrollHeight;
      var clientHeight = scroller.clientHeight;
      var scrollTop = scroller.scrollTop;
      var scrollRange = scrollHeight - clientHeight;
      var trackHeight = track.clientHeight;

      if (scrollRange <= 0 || trackHeight <= 0) {
        track.classList.remove("is-visible");
        thumb.classList.remove("is-active");
        return;
      }

      var height = Math.max(MIN_THUMB_HEIGHT, (clientHeight / scrollHeight) * trackHeight);
      var travel = Math.max(0, trackHeight - height);
      var progress = Math.min(1, Math.max(0, scrollTop / scrollRange));

      thumb.style.height = height + "px";
      thumb.style.top = progress * travel + "px";
      track.classList.add("is-visible");
    });
  }

  function revealActive() {
    if (!thumb) return;
    thumb.classList.add("is-active");
    if (hideTimer) clearTimeout(hideTimer);
    hideTimer = setTimeout(function () {
      if (!drag) thumb.classList.remove("is-active");
    }, 900);
  }

  function onScroll() {
    update();
    revealActive();
  }

  function beginDrag(startY) {
    if (!scroller || !track || !thumb) return;
    scroller.style.scrollBehavior = "auto";
    var height = Math.max(
      MIN_THUMB_HEIGHT,
      (scroller.clientHeight / scroller.scrollHeight) * track.clientHeight
    );
    drag = {
      startY: startY,
      startScrollTop: scroller.scrollTop,
      travel: Math.max(0, track.clientHeight - height),
      scrollRange: Math.max(0, scroller.scrollHeight - scroller.clientHeight)
    };
  }

  function onTrackPointerDown(event) {
    if (!scroller || !track || !thumb) return;
    if (event.target !== track) return;

    var rect = track.getBoundingClientRect();
    var thumbHeight = Math.max(
      MIN_THUMB_HEIGHT,
      (scroller.clientHeight / scroller.scrollHeight) * track.clientHeight
    );
    var travel = Math.max(0, track.clientHeight - thumbHeight);
    var scrollRange = scroller.scrollHeight - scroller.clientHeight;
    if (travel <= 0 || scrollRange <= 0) return;

    var top = Math.min(travel, Math.max(0, event.clientY - rect.top - thumbHeight / 2));
    scroller.scrollTop = (top / travel) * scrollRange;
    beginDrag(event.clientY);
    thumb.classList.add("is-active");
    event.preventDefault();
  }

  function onThumbPointerDown(event) {
    beginDrag(event.clientY);
    thumb.classList.add("is-active");
    event.stopPropagation();
    event.preventDefault();
  }

  // 全局拖拽（只绑定一次）
  window.addEventListener("pointermove", function (event) {
    if (!drag || !scroller) return;
    var delta = event.clientY - drag.startY;
    if (drag.travel <= 0 || drag.scrollRange <= 0) return;
    scroller.scrollTop = drag.startScrollTop + (delta / drag.travel) * drag.scrollRange;
  });

  window.addEventListener("pointerup", function () {
    if (!drag) return;
    drag = null;
    if (scroller) scroller.style.scrollBehavior = "";
    if (thumb) thumb.classList.remove("is-active");
  });

  window.addEventListener("resize", update);

  function init() {
    scroller = document.getElementById("site-scroll");
    track = document.getElementById("floating-scrollbar");
    thumb = document.getElementById("floating-scrollbar-thumb");
    if (!scroller || !track || !thumb) return;

    if (ro) ro.disconnect();
    ro = new ResizeObserver(update);
    ro.observe(scroller);
    ro.observe(track);

    scroller.onscroll = onScroll;
    track.onpointerdown = onTrackPointerDown;
    thumb.onpointerdown = onThumbPointerDown;

    drag = null;
    update();
  }

  function boot() {
    init();
    document.addEventListener("swup:content:replace", init);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
