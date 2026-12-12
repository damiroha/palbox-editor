"use strict";

const byId = (id) => document.getElementById(id);
const drafts = new Map();
const ivInputs = ["iv-hp", "iv-shot", "iv-defense", "iv-melee"].map(byId);
const locations = { box: "팰박스", party: "파티", base: "거점", unknown: "위치 미확인" };
const worldChoices = byId("world-choices");
const palForm = byId("pal-form");
const exportButton = byId("export");
const passivePicker = byId("passive-picker");
const passivePickerButton = byId("open-passive-picker");
const passiveSearch = byId("passive-search");
const maxPassives = 4;
let world;
let selected;
let passives = [];
let passiveNames = new Map();
let busy = false;
let savedChanges = "";
let nativeDirty = false;
let discoveringWorlds = false;
let bulkMode = false;
const bulkSelected = new Set();

const desktop = () => window.go?.main?.Desktop;

function exportChanges() {
  return { changes: Object.fromEntries(drafts), actions: Array.from(actions.values(), (action) => action.payload) };
}

function hasUnsavedChanges() {
  return (drafts.size > 0 || actions.size > 0) && JSON.stringify(exportChanges()) !== savedChanges;
}

function node(tag, content, className) {
  const element = document.createElement(tag);
  if (content) element.textContent = content;
  if (className) element.className = className;
  return element;
}

function portrait(icon, name, large = false) {
  const avatar = node("span", "", large ? "pal-portrait large" : "pal-portrait");
  avatar.setAttribute("aria-hidden", "true");
  const fallback = node("span", Array.from(name.trim()).slice(0, 2).join("") || "?", "portrait-fallback");
  avatar.append(fallback);
  if (icon) {
    const image = node("img");
    image.alt = "";
    image.decoding = "async";
    image.loading = large ? "eager" : "lazy";
    image.addEventListener("load", () => { fallback.hidden = true; }, { once: true });
    image.addEventListener("error", () => image.remove(), { once: true });
    image.src = icon;
    avatar.append(image);
  }
  return avatar;
}

function status(message, error = false, success = false) {
  byId("status").textContent = message;
  byId("status").dataset.state = error ? "error" : success ? "success" : "info";
}

async function request(path, body) {
  const response = await fetch(path, body === undefined ? {} : {
    method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body),
  });
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    throw new Error(error.error || `요청 실패 (${response.status})`);
  }
  return response;
}

function updateActions() {
  const count = drafts.size + actions.size;
  const dirty = hasUnsavedChanges();
  exportButton.hidden = !world;
  exportButton.disabled = busy || count === 0;
  const badge = byId("draft-count");
  badge.hidden = !count;
  badge.dataset.dirty = String(dirty);
  badge.textContent = count ? `${dirty ? "미저장 변경" : "저장한 변경"} ${count}건` : "";
  if (desktop() && nativeDirty !== dirty) {
    nativeDirty = dirty;
    desktop().SetDirty(dirty).catch((error) => status(String(error), true));
  }
  for (const button of worldChoices.querySelectorAll("button")) {
    button.disabled = busy || discoveringWorlds;
    if (world?.path.toLowerCase() === button.dataset.path.toLowerCase()) button.setAttribute("aria-current", "true");
    else button.removeAttribute("aria-current");
  }
  for (const tab of document.querySelectorAll("[data-panel]")) tab.disabled = busy || (!world && tab.dataset.panel !== "breeding");
  byId("refresh").disabled = busy || discoveringWorlds;
  byId("manage-backups").hidden = !world || !desktop();
  byId("manage-backups").disabled = busy;
  byId("reset").hidden = !selected || !drafts.has(selected.id);
  byId("reset").disabled = busy;
  byId("delete-pal").hidden = !selected || isDeleting(selected.id);
  byId("delete-pal").disabled = busy;
  byId("inspect-pal").hidden = byId("delete-pal").hidden;
  byId("inspect-pal").disabled = busy;
}

async function loadWorldChoices() {
  discoveringWorlds = true;
  updateActions();
  try {
    const choices = await (await request("/api/worlds")).json();
    worldChoices.replaceChildren();
    if (choices.length === 0) {
      worldChoices.append(node("p", "Steam 월드를 찾지 못했습니다.", "sidebar-hint"));
    }
    for (const choice of choices) {
      const time = new Date(choice.modified).toLocaleString("ko-KR", { dateStyle: "medium", timeStyle: "short" });
      const button = node("button", "", "world-row");
      const labels = node("span", "", "world-labels");
      labels.append(node("strong", choice.name), node("small", time));
      button.type = "button";
      button.title = choice.name;
      button.dataset.path = choice.path;
      button.setAttribute("aria-label", `${choice.name} 월드 열기`);
      const icon = node("span", "", "world-icon");
      icon.setAttribute("aria-hidden", "true");
      button.append(icon, labels);
      button.addEventListener("click", () => openWorld(choice.path));
      worldChoices.append(button);
    }
    status(choices.length ? `월드 ${choices.length}개를 찾았습니다. 편집할 월드를 열어 주세요.` : "월드의 Level.sav 전체 경로를 직접 입력해 주세요.");
  } catch (error) {
    status(error.message, true);
  } finally {
    discoveringWorlds = false;
    updateActions();
  }
}

async function openWorld(path) {
  if (!path || busy) return;
  if (hasUnsavedChanges() && !window.confirm("현재 편집 중인 변경 사항을 버리고 월드를 열까요?")) return;
  busy = true;
  byId("workspace").inert = true;
  updateActions();
  status("월드를 읽고 있습니다…");
  try {
    displayWorld(await (await request("/api/open", { path })).json());
    status(`팰 ${world.pals.length}마리를 불러왔습니다.`);
  } catch (error) {
    status(error.message, true);
  } finally {
    busy = false;
    byId("workspace").inert = false;
    updateActions();
  }
}

function displayWorld(data, preserveView = false) {
  const previousPal = selected?.id;
  world = data;
  drafts.clear();
  actions.clear();
  savedChanges = "";
  selected = preserveView ? world.pals.find((pal) => pal.id === previousPal) : undefined;
  palForm.hidden = !selected;
  byId("deleted-note").hidden = true;
  if (selected) {
    renderSelected();
  } else {
    byId("pal-title").textContent = "팰 선택";
    byId("pal-profile").hidden = true;
    byId("pal-description").textContent = "목록에서 편집할 팰을 골라 주세요.";
  }
  byId("workspace").hidden = false;
  byId("empty-world").hidden = true;
  const owner = byId("owner");
  const previousOwner = owner.value;
  if (!preserveView) {
    byId("search").value = "";
    byId("location").value = "";
  }
  const owners = Array.from(new Set(world.pals.map((pal) => pal.owner).filter(Boolean))).sort();
  owner.replaceChildren(new Option("모든 소유자", ""), ...owners.map((name) => new Option(name, name)));
  if (preserveView && owners.includes(previousOwner)) owner.value = previousOwner;
  byId("active-name").textContent = world.name;
  byId("active-path").textContent = `${world.format} · ${world.path}`;
  byId("active-world").hidden = false;
  resetPanels(preserveView);
  renderList();
}

function palData(pal) {
  return { ...pal, ...drafts.get(pal.id) };
}

function locationLabel(pal) {
  return pal.base ? `${locations[pal.location]} · ${pal.base}` : locations[pal.location];
}

function renderList(restoreFocus) {
  if (!world) return;
  const query = byId("search").value.trim().toLowerCase();
  const location = byId("location").value;
  const owner = byId("owner").value;
  const workID = byId("pal-work-filter").value;
  const passiveID = byId("pal-passive-filter").value;
  const alpha = byId("pal-alpha").value;
  const rank = (pal) => (pal.baseWork?.[workID] || 0) + (palData(pal).work?.[workID] || 0);
  const matching = world.pals.filter((pal) =>
    (!location || location === pal.location) && (!owner || owner === pal.owner) &&
    (!workID || rank(pal) > 0) && (!passiveID || palData(pal).passives.includes(passiveID) === (byId("pal-passive-mode").value === "has")) &&
    (!byId("pal-level-min").value || palData(pal).level >= Number(byId("pal-level-min").value)) &&
    (!byId("pal-level-max").value || palData(pal).level <= Number(byId("pal-level-max").value)) &&
    (!alpha || Boolean(palData(pal).alpha) === (alpha === "yes")) &&
    `${pal.name} ${pal.nickname} ${pal.species}`.toLowerCase().includes(query));
  const sort = byId("pal-sort").value;
  matching.sort((a, b) => (sort === "level-desc" ? palData(b).level - palData(a).level : sort === "level-asc" ? palData(a).level - palData(b).level : sort === "work" && workID ? rank(b) - rank(a) : 0) || a.name.localeCompare(b.name, "ko"));
  window.visiblePalIDs = matching.map((pal) => pal.id);
  byId("bulk-edit").disabled = bulkSelected.size === 0;
  byId("bulk-delete").disabled = bulkSelected.size === 0;
  byId("bulk-edit").textContent = `일괄 편집 (${bulkSelected.size})`;
  const filterIDs = ["location", "owner", "pal-alpha", "pal-level-min", "pal-level-max", "pal-passive-filter", "pal-work-filter"];
  const filterCount = filterIDs.filter((id) => byId(id).value).length + (byId("pal-sort").value !== "name" ? 1 : 0);
  byId("filter-count").textContent = filterCount ? `· ${filterCount}개 적용 중` : "";
  byId("pal-count").textContent = `${matching.length} / ${world.pals.length}마리`;
  const list = document.createDocumentFragment();
  let focusRow;
  for (const pal of matching) {
    const row = node("button", "", "pal-row");
    row.type = "button";
    row.setAttribute("aria-pressed", String(bulkMode ? bulkSelected.has(pal.id) : selected?.id === pal.id));
    if (restoreFocus === pal.id) focusRow = row;
    const info = node("span", "", "roster-profile");
    if (bulkMode) {
      const mark = node("span", bulkSelected.has(pal.id) ? "☑" : "☐", "bulk-check");
      info.append(mark);
    }
    const labels = node("span", "", "roster-labels");
    labels.append(node("strong", pal.nickname || pal.name), node("small", [pal.nickname ? pal.name : "", locationLabel(pal), pal.owner].filter(Boolean).join(" · ")));
    info.append(portrait(pal.icon, pal.name), labels);
    const badge = node("span", isDeleting(pal.id) ? "삭제 예약" : `Lv. ${palData(pal).level}${drafts.has(pal.id) ? " · 수정" : ""}`);
    row.append(info, badge);
    row.addEventListener("click", () => {
      if (busy || (!palForm.hidden && !palForm.reportValidity())) return;
      if (bulkMode) {
        if (bulkSelected.has(pal.id)) bulkSelected.delete(pal.id);
        else bulkSelected.add(pal.id);
        renderList(pal.id);
        return;
      }
      selected = pal;
      renderSelected();
      renderList(pal.id);
      updateActions();
    });
    list.append(row);
  }
  if (!matching.length) list.append(node("p", "조건에 맞는 팰이 없습니다.", "empty"));
  const roster = byId("pal-list");
  const scrollTop = roster.scrollTop;
  roster.replaceChildren(list);
  roster.scrollTop = scrollTop;
  focusRow?.focus({ preventScroll: true });
}

function renderSelected() {
  const edited = palData(selected);
  palForm.hidden = isDeleting(selected.id);
  byId("deleted-note").hidden = !palForm.hidden;
  byId("pal-title").textContent = selected.nickname || selected.name;
  const avatar = byId("pal-profile");
  avatar.replaceChildren(portrait(selected.icon, selected.name, true));
  avatar.hidden = false;
  byId("pal-description").textContent = [selected.nickname ? selected.name : "", selected.species, locationLabel(selected)].filter(Boolean).join(" · ");
  byId("level").value = edited.level;
  byId("stars").value = edited.stars;
  ivInputs.forEach((input, index) => { input.value = edited.ivs[index]; });
  renderPassives();
  renderAdvanced(edited);
}

function stage(field, value) {
  if (!selected || busy || isDeleting(selected.id)) return;
  const change = { ...drafts.get(selected.id) };
  if (JSON.stringify(value) === JSON.stringify(selected[field])) delete change[field];
  else change[field] = value;
  if (Object.keys(change).length) drafts.set(selected.id, change);
  else drafts.delete(selected.id);
  updateActions();
  renderList();
}

function renderPassives() {
  const chosen = palData(selected).passives;
  const count = `${chosen.length} / ${maxPassives}`;
  byId("passive-count").textContent = count;
  byId("passive-picker-count").textContent = count;
  passivePickerButton.disabled = !passives.length || chosen.length >= maxPassives || isDeleting(selected.id);
  passivePickerButton.title = chosen.length >= maxPassives ? "추가하려면 장착한 패시브를 먼저 제거하세요" : "";
  const chips = byId("selected-passives");
  chips.replaceChildren();
  for (const passive of chosen) {
    const name = passiveNames.get(passive) || passive;
    const chip = node("button", `${name} ×`, "chip");
    chip.type = "button";
    chip.setAttribute("aria-label", `${name} 제거`);
    chip.addEventListener("click", () => {
      stage("passives", chosen.filter((id) => id !== passive));
      renderPassives();
      passivePickerButton.focus();
    });
    chips.append(chip);
  }
  if (!chosen.length) chips.append(node("span", "선택한 패시브 없음", "muted"));
  if (passivePicker.open) renderPassivePicker();
}

function renderPassivePicker() {
  const chosen = palData(selected).passives;
  const options = byId("passive-options");
  const matching = filteredCatalog(passives, passiveSearch.value).filter((item) => !chosen.includes(item.id));
  const rows = document.createDocumentFragment();
  for (const item of matching) {
    const option = node("button", item.name || item.english || item.id, "passive-option");
    option.type = "button";
    if (item.description) option.append(node("small", item.description));
    option.addEventListener("click", () => {
      const current = palData(selected).passives;
      if (current.length >= maxPassives || current.includes(item.id)) return;
      stage("passives", [...current, item.id]);
      if (current.length + 1 === maxPassives) passivePicker.close();
      renderPassives();
      if (passivePicker.open) passiveSearch.focus();
    });
    rows.append(option);
  }
  if (!matching.length) rows.append(node("p", "일치하는 패시브가 없습니다.", "empty"));
  options.replaceChildren(rows);
}

async function saveChanges(apply = false) {
  if (busy || (!drafts.size && !actions.size)) return;
  busy = true;
  updateActions();
  byId("workspace").inert = true;
  byId("review-list").inert = true;
  byId("review-download").disabled = true;
  byId("review-apply").disabled = true;
  status("원본과 편집본의 저장 형식을 검증하고 있습니다…");
  try {
    const changes = exportChanges();
    const payload = { path: world.path, digest: world.digest, ...changes };
    if (apply) {
      const result = await desktop().ApplyWorld(payload);
      byId("open-backup").hidden = false;
      drafts.clear();
      actions.clear();
      savedChanges = "";
      try {
        displayWorld(await (await request("/api/open", { path: payload.path })).json(), true);
        status(`${world.name} 적용 완료 · ${result.files}개 파일 백업 완료. 백업 위치 · ${result.backupPath}`, false, true);
      } catch (error) {
        world = undefined;
        selected = undefined;
        byId("workspace").hidden = true;
        byId("empty-world").hidden = false;
        byId("active-world").hidden = true;
        byId("view-title").textContent = "월드 열기";
        status(`적용은 완료됐습니다. 월드를 다시 열어 주세요. 백업 위치 · ${result.backupPath}. ${error.message || error}`, true);
      }
      return;
    }
    if (desktop()) {
      const destination = await desktop().SaveEdited(payload);
      if (!destination) {
        status("수정본 저장을 취소했습니다.");
        return;
      }
      savedChanges = JSON.stringify(changes);
      status(`수정본 저장 완료 · ${destination}`, false, true);
      return;
    }
    const response = await request("/api/export", payload);
    const url = URL.createObjectURL(await response.blob());
    const link = node("a");
    link.href = url;
    link.download = response.headers.get("Content-Type") === "application/zip" ? "Palbox-edited.zip" : "Level.sav";
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 60_000);
    savedChanges = JSON.stringify(changes);
    status("검증을 통과한 수정본을 내려받았습니다. 기존 월드 세이브는 그대로입니다.");
  } catch (error) {
    status(error.message || String(error), true);
  } finally {
    busy = false;
    byId("workspace").inert = false;
    byId("review-list").inert = false;
    byId("review-dialog").close();
    updateActions();
  }
}

byId("refresh").addEventListener("click", loadWorldChoices);
byId("manual").addEventListener("submit", (event) => {
  event.preventDefault();
  openWorld(byId("world-path").value);
});
byId("browse-world").addEventListener("click", async () => {
  try {
    const path = await desktop().PickWorld();
    if (path) {
      byId("world-path").value = path;
      await openWorld(path);
    }
  } catch (error) {
    status(error.message || String(error), true);
  }
});
for (const id of ["search", "location", "owner", "pal-sort", "pal-alpha", "pal-level-min", "pal-level-max", "pal-passive-filter", "pal-passive-mode", "pal-work-filter"]) byId(id).addEventListener("input", () => renderList());
for (const id of ["level", "stars"]) {
  const input = byId(id);
  input.addEventListener("input", () => {
    if (input.validity.valid) stage(id, input.valueAsNumber);
  });
}
for (const input of ivInputs) {
  input.addEventListener("input", () => {
    if (ivInputs.every((field) => field.validity.valid)) stage("ivs", ivInputs.map((field) => field.valueAsNumber));
  });
}
palForm.addEventListener("submit", (event) => event.preventDefault());
passivePickerButton.addEventListener("click", () => {
  if (busy || !selected || passivePicker.open) return;
  passiveSearch.value = "";
  renderPassivePicker();
  passivePicker.showModal();
  byId("passive-options").scrollTop = 0;
  passiveSearch.focus();
});
passiveSearch.addEventListener("input", () => {
  renderPassivePicker();
  byId("passive-options").scrollTop = 0;
});
passiveSearch.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !event.isComposing) {
    event.preventDefault();
    passivePicker.close();
  }
});
byId("close-passive-picker").addEventListener("click", () => passivePicker.close());
passivePicker.addEventListener("close", () => {
  if (!passivePickerButton.disabled) passivePickerButton.focus();
  else byId("selected-passives").querySelector("button:last-child")?.focus();
});
byId("reset").addEventListener("click", () => {
  drafts.delete(selected.id);
  renderSelected();
  renderList(selected.id);
  updateActions();
});
exportButton.addEventListener("click", () => showReview());
byId("review-download").addEventListener("click", () => saveChanges());
byId("review-apply").addEventListener("click", () => saveChanges(true));
byId("open-backup").addEventListener("click", async () => {
  try {
    await desktop().OpenLastBackup();
  } catch (error) {
    status(error.message || String(error), true);
  }
});
window.addEventListener("beforeunload", (event) => {
  if (!desktop() && hasUnsavedChanges()) {
    event.preventDefault();
    event.returnValue = "";
  }
});

window.addEventListener("DOMContentLoaded", () => {
  byId("browse-world").hidden = !desktop();
  loadWorldChoices();
  request("/api/options").then((response) => response.json()).then((options) => {
    passives = options.passives;
    passiveNames = new Map(passives.map((item) => [item.id, item.name || item.english || item.id]));
    byId("level").max = options.maxLevel;
    configureFeatures(options);
    if (selected) renderPassives();
  }).catch((error) => status(error.message, true));
});
