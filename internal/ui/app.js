const state = {
  yaw: 34,
  pitch: 6,
  auto: false,
  sequence: 0,
  statsAbort: null,
  timer: null,
  updateTimer: null,
};

const el = {
  yaw: document.getElementById("yaw"),
  pitch: document.getElementById("pitch"),
  yawValue: document.getElementById("yawValue"),
  pitchValue: document.getElementById("pitchValue"),
  near: document.getElementById("nearImage"),
  far: document.getElementById("farImage"),
  diff: document.getElementById("diffImage"),
  psnr: document.getElementById("psnr"),
  mismatch: document.getElementById("mismatch"),
  nearEdges: document.getElementById("nearEdges"),
  farEdges: document.getElementById("farEdges"),
  readout: document.getElementById("viewReadout"),
  orbit: document.getElementById("orbit"),
};

function signed(value, digits = 1) {
  const sign = value > 0 ? "+" : "";
  return `${sign}${value.toFixed(digits)}°`;
}

function query() {
  return new URLSearchParams({
    yaw: state.yaw.toFixed(2),
    pitch: state.pitch.toFixed(2),
    v: String(state.sequence),
  });
}

function updateStats(params) {
  if (state.statsAbort) state.statsAbort.abort();
  state.statsAbort = new AbortController();
  fetch(`/api/stats?${params}`, { signal: state.statsAbort.signal })
    .then((response) => {
      if (!response.ok) throw new Error(`stats ${response.status}`);
      return response.json();
    })
    .then((stats) => {
      el.psnr.textContent = `${stats.psnr.toFixed(2)} dB`;
      el.mismatch.textContent = `${(stats.coverageMismatch * 100).toFixed(2)}%`;
      el.nearEdges.textContent = stats.nearEdges.toLocaleString();
      el.farEdges.textContent = stats.farEdges.toLocaleString();
      el.readout.textContent = `YAW ${stats.yaw.toFixed(1)}° / PITCH ${stats.pitch.toFixed(1)}°`;
    })
    .catch((error) => {
      if (error.name !== "AbortError") {
        el.readout.textContent = "STATS OFFLINE";
      }
    });
}

function update() {
  state.sequence += 1;
  el.yawValue.textContent = signed(state.yaw);
  el.pitchValue.textContent = signed(state.pitch);
  const params = query();
  el.near.src = `/frame/near?${params}`;
  el.far.src = `/frame/far?${params}`;
  el.diff.src = `/frame/diff?${params}`;
  updateStats(params);
}

function readControls() {
  state.yaw = Number.parseFloat(el.yaw.value);
  state.pitch = Number.parseFloat(el.pitch.value);
}

function stopOrbit() {
  state.auto = false;
  el.orbit.setAttribute("aria-pressed", "false");
  if (state.timer) {
    clearInterval(state.timer);
    state.timer = null;
  }
}

function toggleOrbit() {
  if (state.auto) {
    stopOrbit();
    return;
  }
  state.auto = true;
  el.orbit.setAttribute("aria-pressed", "true");
  state.timer = setInterval(() => {
    state.yaw += 0.75;
    if (state.yaw > 180) state.yaw -= 360;
    el.yaw.value = state.yaw.toFixed(2);
    update();
  }, 120);
}

el.yaw.addEventListener("input", () => {
  stopOrbit();
  readControls();
  scheduleUpdate();
});

el.pitch.addEventListener("input", () => {
  stopOrbit();
  readControls();
  scheduleUpdate();
});

function scheduleUpdate() {
  if (state.updateTimer) clearTimeout(state.updateTimer);
  state.updateTimer = setTimeout(() => {
    state.updateTimer = null;
    update();
  }, 55);
}

document.querySelectorAll("[data-yaw]").forEach((button) => {
  button.addEventListener("click", () => {
    stopOrbit();
    state.yaw = Number(button.dataset.yaw);
    state.pitch = Number(button.dataset.pitch);
    el.yaw.value = String(state.yaw);
    el.pitch.value = String(state.pitch);
    update();
  });
});

el.orbit.addEventListener("click", toggleOrbit);

document.addEventListener("visibilitychange", () => {
  if (document.hidden && state.auto) stopOrbit();
});

readControls();
update();
