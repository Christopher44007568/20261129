(() => {
  "use strict";

  const $ = (id) => document.getElementById(id);
  const clamp = (v, lo, hi) => Math.max(lo, Math.min(hi, v));
  const vecSub = (a, b) => [a[0] - b[0], a[1] - b[1], a[2] - b[2]];
  const cross = (a, b) => [
    a[1] * b[2] - a[2] * b[1],
    a[2] * b[0] - a[0] * b[2],
    a[0] * b[1] - a[1] * b[0],
  ];
  const normalize = (v) => {
    const len = Math.hypot(v[0], v[1], v[2]) || 1;
    return [v[0] / len, v[1] / len, v[2] / len];
  };

  const state = {
    data: null,
    sourceText: "",
    fileName: "demo-torus.obj",
    yaw: -0.52,
    pitch: 0.33,
    zoom: 1,
    cull: true,
    wire: true,
    loading: false,
  };

  const cameraDefaults = { yaw: -0.52, pitch: 0.33, zoom: 1 };
  const issueColors = {
    winding: [255, 112, 81],
    normal: [196, 147, 255],
    uv: [69, 216, 255],
    degenerate: [244, 243, 217],
  };
  const scenes = [
    { key: "original", canvas: $("canvasOriginal"), mode: "original" },
    { key: "corrected", canvas: $("canvasCorrected"), mode: "corrected" },
    { key: "fault", canvas: $("canvasFault"), mode: "fault" },
  ].map((scene) => {
    scene.wrap = scene.canvas.parentElement;
    scene.ctx = scene.canvas.getContext("2d");
    scene.width = 1;
    scene.height = 1;
    scene.dpr = 1;
    return scene;
  });

  function resizeScene(scene) {
    const rect = scene.wrap.getBoundingClientRect();
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const width = Math.max(1, Math.round(rect.width));
    const height = Math.max(1, Math.round(rect.height));
    if (scene.width === width && scene.height === height && scene.dpr === dpr) return;
    scene.width = width;
    scene.height = height;
    scene.dpr = dpr;
    scene.canvas.width = Math.round(width * dpr);
    scene.canvas.height = Math.round(height * dpr);
  }

  function rotatePoint(p, bounds) {
    const x = p[0] - bounds.center[0];
    const y = p[1] - bounds.center[1];
    const z = p[2] - bounds.center[2];
    const cy = Math.cos(state.yaw);
    const sy = Math.sin(state.yaw);
    const cx = Math.cos(state.pitch);
    const sx = Math.sin(state.pitch);
    const x1 = x * cy + z * sy;
    const z1 = -x * sy + z * cy;
    const y1 = y * cx - z1 * sx;
    const z2 = y * sx + z1 * cx;
    return [x1, y1, z2];
  }

  function rotateDirection(v) {
    const cy = Math.cos(state.yaw);
    const sy = Math.sin(state.yaw);
    const cx = Math.cos(state.pitch);
    const sx = Math.sin(state.pitch);
    const x1 = v[0] * cy + v[2] * sy;
    const z1 = -v[0] * sy + v[2] * cy;
    const y1 = v[1] * cx - z1 * sx;
    const z2 = v[1] * sx + z1 * cx;
    return [x1, y1, z2];
  }

  function project(p, scene, bounds, scale) {
    const distance = bounds.radius * 5.2;
    const perspective = distance / Math.max(distance * 0.35, distance - p[2]);
    return [
      scene.width * 0.5 + p[0] * scale * perspective,
      scene.height * 0.51 - p[1] * scale * perspective,
      p[2],
    ];
  }

  function colorFor(mask, mode, shade) {
    let base;
    if (mode === "fault" && mask) {
      if (mask & 1) base = issueColors.degenerate;
      else if (mask & 2) base = issueColors.winding;
      else if (mask & 4) base = issueColors.normal;
      else base = issueColors.uv;
      const lift = 0.72 + shade * 0.28;
      return `rgb(${Math.round(base[0] * lift)},${Math.round(base[1] * lift)},${Math.round(base[2] * lift)})`;
    }
    if (mode === "fault") {
      return `rgba(47,57,56,${0.36 + shade * 0.18})`;
    }
    base = mode === "corrected" ? [184, 228, 195] : [211, 207, 184];
    const light = mode === "corrected" ? 0.3 + shade * 0.7 : 0.25 + shade * 0.72;
    return `rgb(${Math.round(base[0] * light)},${Math.round(base[1] * light)},${Math.round(base[2] * light)})`;
  }

  function renderScene(scene) {
    resizeScene(scene);
    const ctx = scene.ctx;
    const data = state.data;
    ctx.setTransform(scene.dpr, 0, 0, scene.dpr, 0, 0);
    ctx.clearRect(0, 0, scene.width, scene.height);
    if (!data) return;

    const view = data.view;
    const bounds = view.bounds;
    const scale = Math.min(scene.width, scene.height) * 0.67 / (bounds.radius * 2) * state.zoom;
    const triangles = scene.mode === "original" ? view.originalTriangles : view.correctedTriangles;
    const rotated = view.positions.map((p) => rotatePoint(p, bounds));
    const projected = rotated.map((p) => project(p, scene, bounds, scale));
    const light = normalize([-0.46, 0.65, 0.82]);
    const drawList = [];

    for (let i = 0; i < triangles.length; i++) {
      const tri = triangles[i];
      const a = rotated[tri[0]];
      const b = rotated[tri[1]];
      const c = rotated[tri[2]];
      const normal = normalize(cross(vecSub(b, a), vecSub(c, a)));
      const mask = view.issueMask[i] || 0;
      if (scene.mode !== "fault" && state.cull && normal[2] <= 0) continue;
      const shade = scene.mode === "fault" || !state.cull
        ? Math.abs(normal[0] * light[0] + normal[1] * light[1] + normal[2] * light[2])
        : Math.max(0, normal[0] * light[0] + normal[1] * light[1] + normal[2] * light[2]);
      drawList.push({
        i,
        p0: projected[tri[0]],
        p1: projected[tri[1]],
        p2: projected[tri[2]],
        depth: (a[2] + b[2] + c[2]) / 3,
        fill: colorFor(mask, scene.mode, shade),
        mask,
      });
    }
    drawList.sort((a, b) => a.depth - b.depth);

    for (const face of drawList) {
      ctx.beginPath();
      ctx.moveTo(face.p0[0], face.p0[1]);
      ctx.lineTo(face.p1[0], face.p1[1]);
      ctx.lineTo(face.p2[0], face.p2[1]);
      ctx.closePath();
      ctx.fillStyle = face.fill;
      ctx.fill();
      if (state.wire) {
        if (scene.mode === "fault" && face.mask) {
          ctx.strokeStyle = "rgba(10,12,12,.52)";
          ctx.lineWidth = 0.75;
        } else {
          ctx.strokeStyle = scene.mode === "fault" ? "rgba(120,137,132,.13)" : "rgba(8,11,11,.24)";
          ctx.lineWidth = 0.55;
        }
        ctx.stroke();
      }
    }
    drawAxis(ctx, scene.width, scene.height);
  }

  function drawAxis(ctx, width, height) {
    const origin = [width - 38, height - 33];
    const axes = [
      { v: [1, 0, 0], label: "X" },
      { v: [0, 1, 0], label: "Y" },
      { v: [0, 0, 1], label: "Z" },
    ];
    ctx.save();
    ctx.font = "7px ui-monospace, monospace";
    ctx.textAlign = "center";
    ctx.textBaseline = "middle";
    for (const axis of axes) {
      const p = rotateDirection(axis.v);
      const x = origin[0] + p[0] * 21;
      const y = origin[1] - p[1] * 21;
      ctx.beginPath();
      ctx.moveTo(origin[0], origin[1]);
      ctx.lineTo(x, y);
      ctx.strokeStyle = p[2] < -0.2 ? "rgba(130,145,139,.2)" : "rgba(170,187,178,.48)";
      ctx.lineWidth = 0.8;
      ctx.stroke();
      ctx.fillStyle = p[2] < -0.2 ? "rgba(130,145,139,.28)" : "rgba(190,204,196,.66)";
      ctx.fillText(axis.label, origin[0] + p[0] * 29, origin[1] - p[1] * 29);
    }
    ctx.restore();
  }

  function renderAll() {
    for (const scene of scenes) renderScene(scene);
  }

  function renderReport() {
    const data = state.data;
    if (!data) return;
    const s = data.stats;
    const totalIssues = s.windingIssues + s.normalIssues + s.uvIssues + s.degenerate;
    const faultFaces = (data.triangles || []).filter((tri) => tri.issues && tri.issues.length).length;
    $("modelName").textContent = data.name || state.fileName;
    $("modelMeta").textContent = `${s.vertices.toLocaleString()} vertices · ${s.faces.toLocaleString()} faces`;
    $("statusChip").textContent = s.fixed ? "repaired" : (totalIssues ? "checked" : "clean");
    $("statusChip").classList.toggle("error", totalIssues > 0 && s.fixed === 0);
    $("statTriangles").textContent = s.triangles.toLocaleString();
    $("statFaces").textContent = `${s.faces.toLocaleString()} faces`;
    $("statWinding").textContent = s.windingIssues.toLocaleString();
    $("statNormals").textContent = s.normalIssues.toLocaleString();
    $("statUV").textContent = s.uvIssues.toLocaleString();
    $("statIslands").textContent = `${s.uvIslands.toLocaleString()} islands`;
    $("reportDegenerate").textContent = s.degenerate.toLocaleString();
    $("reportWinding").textContent = s.windingIssues.toLocaleString();
    $("reportNormal").textContent = s.normalIssues.toLocaleString();
    $("reportUV").textContent = s.uvIssues.toLocaleString();
    $("fixedCount").textContent = `${s.fixed.toLocaleString()} repaired`;
    $("badgeOriginal").textContent = faultFaces ? `${faultFaces} fault faces` : "clean";
    $("badgeCorrected").textContent = s.degenerate ? `${s.degenerate} left` : "verified";
    $("badgeFault").textContent = faultFaces ? `${faultFaces} faces` : "clean";
    $("badgeFault").classList.toggle("danger", totalIssues > 0);
    $("islandSummary").textContent = `${s.uvIslands} charts · ${s.mirroredUvIslands} mirrored`;

    const warningList = $("warningList");
    warningList.replaceChildren();
    warningList.hidden = !(data.warnings && data.warnings.length);
    for (const warning of data.warnings || []) {
      const p = document.createElement("p");
      p.textContent = warning;
      warningList.appendChild(p);
    }

    const islandList = $("islandList");
    islandList.replaceChildren();
    if (!data.uvIslands || !data.uvIslands.length) {
      const empty = document.createElement("div");
      empty.className = "empty-state";
      empty.textContent = "No complete UV triangles in this OBJ. Winding and normals are still audited.";
      islandList.appendChild(empty);
    } else {
      for (const island of data.uvIslands) {
        const row = document.createElement("div");
        row.className = "island";
        const id = document.createElement("span");
        id.className = "island-id";
        id.textContent = String(island.index + 1).padStart(2, "0");
        const copy = document.createElement("div");
        const title = document.createElement("strong");
        title.textContent = island.mirrored ? "Mirrored UV chart" : "UV chart";
        const detail = document.createElement("small");
        detail.textContent = `${island.triangles} tris · area ${island.signedArea >= 0 ? "+" : ""}${island.signedArea.toFixed(4)}`;
        copy.append(title, detail);
        const chirality = document.createElement("span");
        chirality.className = "chirality";
        if (island.mixed) {
          chirality.classList.add("mixed");
          chirality.textContent = island.fixed ? `fixed ${island.fixed}` : "mixed";
        } else if (island.mirrored) {
          chirality.classList.add("mirror");
          chirality.textContent = "mirror · legal";
        } else {
          chirality.textContent = "valid CCW";
        }
        row.append(id, copy, chirality);
        islandList.appendChild(row);
      }
    }
    drawUV();
  }

  function drawUV() {
    const canvas = $("canvasUV");
    const data = state.data;
    const rect = canvas.getBoundingClientRect();
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const width = Math.max(1, Math.round(rect.width));
    const height = Math.max(1, Math.round(rect.height));
    if (canvas.width !== Math.round(width * dpr) || canvas.height !== Math.round(height * dpr)) {
      canvas.width = Math.round(width * dpr);
      canvas.height = Math.round(height * dpr);
    }
    const ctx = canvas.getContext("2d");
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, width, height);
    if (!data || !data.view.uvs || !data.view.uvs.length) {
      drawUVDegenerate(ctx, width, height, "NO UV DATA");
      return;
    }

    const uvs = data.view.uvs;
    let minU = 0, maxU = 1, minV = 0, maxV = 1;
    for (const uv of uvs) {
      minU = Math.min(minU, uv[0]);
      maxU = Math.max(maxU, uv[0]);
      minV = Math.min(minV, uv[1]);
      maxV = Math.max(maxV, uv[1]);
    }
    const span = Math.max(maxU - minU, maxV - minV, 1e-6);
    const pad = 13;
    const side = Math.min(width - pad * 2, height - pad * 2);
    const ox = (width - side) * 0.5;
    const oy = (height - side) * 0.5;
    const map = (uv) => [
      ox + ((uv[0] - minU) / span) * side,
      oy + side - ((uv[1] - minV) / span) * side,
    ];

    ctx.strokeStyle = "rgba(116,135,128,.16)";
    ctx.lineWidth = 1;
    for (let i = 0; i <= 4; i++) {
      const t = ox + (side * i) / 4;
      const u = oy + (side * i) / 4;
      ctx.beginPath();
      ctx.moveTo(t, oy);
      ctx.lineTo(t, oy + side);
      ctx.moveTo(ox, u);
      ctx.lineTo(ox + side, u);
      ctx.stroke();
    }
    ctx.strokeStyle = "rgba(167,188,179,.38)";
    ctx.strokeRect(ox + 0.5, oy + 0.5, side - 1, side - 1);

    const triangles = data.view.correctedUV || [];
    const mask = data.view.issueMask || [];
    for (let i = 0; i < triangles.length; i++) {
      const tri = triangles[i];
      if (tri[0] < 0 || tri[1] < 0 || tri[2] < 0) continue;
      const a = uvs[tri[0]], b = uvs[tri[1]], c = uvs[tri[2]];
      if (!a || !b || !c) continue;
      const sign = (b[0] - a[0]) * (c[1] - a[1]) - (b[1] - a[1]) * (c[0] - a[0]);
      const pa = map(a), pb = map(b), pc = map(c);
      ctx.beginPath();
      ctx.moveTo(pa[0], pa[1]);
      ctx.lineTo(pb[0], pb[1]);
      ctx.lineTo(pc[0], pc[1]);
      ctx.closePath();
      if (mask[i] & 8) {
        ctx.fillStyle = "rgba(255,112,81,.34)";
      } else {
        ctx.fillStyle = sign < 0 ? "rgba(196,147,255,.18)" : "rgba(69,216,255,.12)";
      }
      ctx.fill();
      ctx.strokeStyle = sign < 0 ? "rgba(196,147,255,.58)" : "rgba(69,216,255,.4)";
      ctx.lineWidth = 0.55;
      ctx.stroke();
    }
    ctx.fillStyle = "rgba(205,220,212,.72)";
    ctx.font = "8px ui-monospace, monospace";
    ctx.fillText("V", 5, 11);
    ctx.fillText("U", width - 10, height - 5);
    ctx.fillStyle = "rgba(196,147,255,.8)";
    ctx.fillText("CW", ox + 3, oy + side - 5);
  }

  function drawUVDegenerate(ctx, width, height, label) {
    ctx.fillStyle = "rgba(125,142,135,.55)";
    ctx.font = "8px ui-monospace, monospace";
    ctx.textAlign = "center";
    ctx.fillText(label, width / 2, height / 2);
    ctx.textAlign = "start";
  }

  let toastTimer = 0;
  function toast(message, isError = false) {
    const el = $("toast");
    el.textContent = message;
    el.classList.toggle("error", isError);
    el.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove("show"), 4200);
  }

  function setBusy(busy, label) {
    state.loading = busy;
    $("statusChip").textContent = busy ? label : ($("statusChip").textContent || "ready");
    $("uploadButton").disabled = busy;
    $("demoButton").disabled = busy;
    if (busy) $("downloadButton").disabled = true;
  }

  async function analyzeText(text, name) {
    if (!text.trim()) {
      toast("The OBJ file is empty.", true);
      return;
    }
    setBusy(true, "analyzing");
    try {
      const response = await fetch("/api/analyze", {
        method: "POST",
        headers: {
          "Content-Type": "application/octet-stream",
          "X-Obj-Name": encodeURIComponent(name || "model.obj"),
        },
        body: text,
      });
      const payload = await response.json().catch(() => null);
      if (!response.ok) {
        throw new Error(payload && payload.error ? payload.error : `Analysis failed (${response.status})`);
      }
      state.data = payload;
      state.sourceText = text;
      state.fileName = name || "model.obj";
      $("downloadButton").disabled = false;
      renderReport();
      renderAll();
      const fixes = payload.stats.fixed;
      toast(fixes ? `${fixes} triangle${fixes === 1 ? "" : "s"} repaired.` : "Geometry is already consistent.");
    } catch (error) {
      toast(error.message || "Could not analyze this OBJ.", true);
      $("statusChip").textContent = "error";
      $("statusChip").classList.add("error");
    } finally {
      setBusy(false);
    }
  }

  async function loadDemo() {
    setBusy(true, "loading");
    try {
      const response = await fetch("/api/demo", { cache: "no-store" });
      if (!response.ok) throw new Error(`Demo request failed (${response.status})`);
      const text = await response.text();
      const encoded = response.headers.get("X-Obj-Name") || "demo-torus.obj";
      let name = "demo-torus.obj";
      try { name = decodeURIComponent(encoded); } catch (_) { name = encoded; }
      setBusy(false);
      await analyzeText(text, name);
    } catch (error) {
      setBusy(false);
      $("statusChip").textContent = "error";
      $("statusChip").classList.add("error");
      toast(error.message || "Demo could not be loaded.", true);
    }
  }

  function readFile(file) {
    if (!file) return;
    if (!/\.obj$/i.test(file.name) && file.type !== "text/plain") {
      toast("Choose a Wavefront .obj file.", true);
      return;
    }
    const reader = new FileReader();
    reader.onload = () => analyzeText(String(reader.result || ""), file.name);
    reader.onerror = () => toast("Could not read that file.", true);
    reader.readAsText(file);
  }

  function downloadCorrected() {
    if (!state.data || !state.data.correctedObj) return;
    const base = (state.data.name || state.fileName || "model.obj").replace(/\.obj$/i, "");
    const blob = new Blob([state.data.correctedObj], { type: "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${base}-fixed.obj`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  function resetCamera() {
    state.yaw = cameraDefaults.yaw;
    state.pitch = cameraDefaults.pitch;
    state.zoom = cameraDefaults.zoom;
    renderAll();
  }

  let renderQueued = false;
  function scheduleRender() {
    if (renderQueued) return;
    renderQueued = true;
    requestAnimationFrame(() => {
      renderQueued = false;
      renderAll();
      drawUV();
    });
  }

  function bindInteractions() {
    $("uploadButton").addEventListener("click", () => $("fileInput").click());
    $("fileInput").addEventListener("change", (event) => {
      readFile(event.target.files && event.target.files[0]);
      event.target.value = "";
    });
    $("demoButton").addEventListener("click", loadDemo);
    $("downloadButton").addEventListener("click", downloadCorrected);
    $("resetView").addEventListener("click", resetCamera);
    $("cullToggle").addEventListener("change", (event) => {
      state.cull = event.target.checked;
      renderAll();
    });
    $("wireToggle").addEventListener("change", (event) => {
      state.wire = event.target.checked;
      renderAll();
    });

    for (const scene of scenes) {
      let drag = null;
      scene.wrap.addEventListener("pointerdown", (event) => {
        if (event.button !== 0) return;
        drag = { id: event.pointerId, x: event.clientX, y: event.clientY };
        scene.wrap.setPointerCapture(event.pointerId);
        event.preventDefault();
      });
      scene.wrap.addEventListener("pointermove", (event) => {
        if (!drag || drag.id !== event.pointerId) return;
        state.yaw += (event.clientX - drag.x) * 0.008;
        state.pitch = clamp(state.pitch + (event.clientY - drag.y) * 0.008, -1.35, 1.35);
        drag.x = event.clientX;
        drag.y = event.clientY;
        scheduleRender();
      });
      const endDrag = (event) => {
        if (!drag || drag.id !== event.pointerId) return;
        drag = null;
        if (scene.wrap.hasPointerCapture(event.pointerId)) scene.wrap.releasePointerCapture(event.pointerId);
      };
      scene.wrap.addEventListener("pointerup", endDrag);
      scene.wrap.addEventListener("pointercancel", endDrag);
      scene.wrap.addEventListener("dblclick", resetCamera);
      scene.wrap.addEventListener("wheel", (event) => {
        event.preventDefault();
        state.zoom = clamp(state.zoom * Math.exp(-event.deltaY * 0.0011), 0.48, 3.2);
        scheduleRender();
      }, { passive: false });
    }

    const overlay = $("dropOverlay");
    let dragDepth = 0;
    window.addEventListener("dragenter", (event) => {
      if (!Array.from(event.dataTransfer?.types || []).includes("Files")) return;
      event.preventDefault();
      dragDepth++;
      overlay.hidden = false;
    });
    window.addEventListener("dragover", (event) => {
      if (overlay.hidden) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = "copy";
    });
    window.addEventListener("dragleave", (event) => {
      event.preventDefault();
      dragDepth = Math.max(0, dragDepth - 1);
      if (dragDepth === 0) overlay.hidden = true;
    });
    window.addEventListener("drop", (event) => {
      event.preventDefault();
      dragDepth = 0;
      overlay.hidden = true;
      readFile(event.dataTransfer?.files?.[0]);
    });

    const observer = new ResizeObserver(scheduleRender);
    for (const scene of scenes) observer.observe(scene.wrap);
    observer.observe($("canvasUV"));
  }

  bindInteractions();
  loadDemo();
})();
