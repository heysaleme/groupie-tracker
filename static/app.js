async function getJSON(url) {
  const res = await fetch(url, { cache: "no-store" });
  if (!res.ok) throw new Error(`HTTP ${res.status} for ${url}`);
  return res.json();
}

function shuffle(arr) {
  const a = arr.slice();
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

function pick(events, n) {
  if (!Array.isArray(events)) return [];
  if (events.length <= n) return events;
  return shuffle(events).slice(0, n);
}

function renderArtists(list) {
  const el = document.getElementById("artists-list");
  el.innerHTML = "";

  list.forEach((a) => {
    const card = document.createElement("div");
    card.className = "card";
    card.innerHTML = `
      <img src="${a.image}" alt="${a.name}">
      <div>
        <a href="/artist/${a.id}">
          <strong>${a.name}</strong>
        </a><br>
        Began: ${a.begin} • First album: ${a.firstAlbum}<br>
        Members: ${a.members.join(", ")}
      </div>
    `;
    el.appendChild(card);
  });
}

function renderEvents(events, label) {
  const el = document.getElementById("events-list");
  el.innerHTML = "";

  const info = document.createElement("div");
  info.style.margin = "8px 0";
  info.textContent = label;
  el.appendChild(info);

  events.forEach((e) => {
    const card = document.createElement("div");
    card.className = "card";
    card.innerHTML = `
      <img src="${e.artist.image}" alt="${e.artist.name}">
      <div>
        <strong>${e.artist.name}</strong><br>
        ${e.date.date} — ${e.location.city}, ${e.location.country}
      </div>
    `;
    el.appendChild(card);
  });
}

async function loadArtists() {
  const artists = await getJSON("/api/artists");
  renderArtists(artists);
}

async function loadEventsAndRender(labelPrefix) {
  const all = await getJSON("/api/events");
  const subset = pick(all, 12);

  const now = new Date();
  const hh = String(now.getHours()).padStart(2, "0");
  const mm = String(now.getMinutes()).padStart(2, "0");
  const ss = String(now.getSeconds()).padStart(2, "0");

  renderEvents(subset, `${labelPrefix}: ${subset.length} (updated ${hh}:${mm}:${ss})`);
}

async function init() {
  try {
    await loadArtists();
    await loadEventsAndRender("Events");
  } catch (e) {
    console.error(e);
    document.getElementById("events-list").textContent = "Failed to load events";
  }
}

document.getElementById("refresh").addEventListener("click", async () => {
  const btn = document.getElementById("refresh");
  btn.disabled = true;
  document.getElementById("events-list").textContent = "Loading...";

  try {
    await loadEventsAndRender("Events");
  } catch (e) {
    console.error(e);
    document.getElementById("events-list").textContent = "Failed to load events";
  } finally {
    btn.disabled = false;
  }
});

init();
