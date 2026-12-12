"use strict";

const actions = new Map();
const catalog = { skills: [], species: [], items: [], work: [], maxLevel: 80 };
const soulLabels = ["체력", "공격", "방어", "작업 속도"];
const ivLabels = ["체력", "공격", "방어", "근접"];
let actionSequence = 0;
let presets = [];

function configureFeatures(options) {
  Object.assign(catalog, options);
  byId("pal-work-filter").replaceChildren(new Option("모든 작업 적성", ""), ...catalog.work.map((item) => new Option(item.NameKO, item.ID)));
  byId("pal-passive-filter").replaceChildren(new Option("모든 패시브", ""), ...options.passives.map((item) => new Option(item.name || item.id, item.id)));
  byId("bulk-passive").replaceChildren(...options.passives.map((item) => new Option(item.name || item.id, item.id)));
  byId("bulk-level").max = catalog.maxLevel;
  byId("add-pal-level").max = catalog.maxLevel;
  if (world) renderStorage();
  request("/api/presets").then((response) => response.json()).then((list) => {
    presets = list || [];
    renderPresetBars();
  }).catch((error) => status(`프리셋: ${error.message}`, true));
}

function showPanel(name) {
  for (const tab of document.querySelectorAll("[data-panel]")) {
    const active = tab.dataset.panel === name;
    tab.setAttribute("aria-pressed", String(active));
    byId(`panel-${tab.dataset.panel}`).hidden = !active;
    if (active) byId("view-title").textContent = tab.textContent.trim();
  }

  byId("workspace").hidden = !world && name !== "breeding";
  byId("empty-world").hidden = !byId("workspace").hidden;
  if (name === "breeding") prepareBreedingPanel();
}

function showPalTab(name) {
  for (const tab of document.querySelectorAll("[data-pal-tab]")) {
    const active = tab.dataset.palTab === name;
    tab.setAttribute("aria-pressed", String(active));
    const section = byId(`pal-${tab.dataset.palTab}`);
    section.hidden = !active;
    for (const field of section.querySelectorAll("input, select")) field.disabled = !active;
  }
}

function resetPanels(preserveView = false) {
  bulkSelected.clear();
  const activePanel = document.querySelector('[data-panel][aria-pressed="true"]').dataset.panel;
  const players = byId("player-choice");
  const previousPlayer = players.value;
  players.replaceChildren(...world.players.map((player) => new Option(player.name, player.id)));
  if (preserveView && world.players.some((player) => player.id === previousPlayer)) players.value = previousPlayer;
  players.disabled = !world.players.length;
  const storage = byId("storage-choice");
  const previousStorage = storage.value;
  storage.replaceChildren();
  let group;
  for (const [index, entry] of world.storage.entries()) {
    if (!group || group.label !== entry.group) {
      group = node("optgroup");
      group.label = entry.group;
      storage.append(group);
    }
    group.append(new Option(`${entry.name} · ${index + 1}번`, entry.id));
  }
  storage.disabled = !world.storage.length;
  if (preserveView && world.storage.some((entry) => entry.id === previousStorage)) storage.value = previousStorage;
  byId("add-pal-open").disabled = !world.players.some((player) => player.hasBox);
  showPanel(preserveView ? activePanel : "pals");
  if (!preserveView) showPalTab("growth");
  renderPlayer();
  renderStorage();
  resetBreeding(preserveView);
}

function numberField(label, value, min, max, update) {
  const container = node("label", label);
  const input = numericInput(value, min, max);
  container.append(input);
  input.addEventListener("input", () => {
    if (input.validity.valid) update(input.valueAsNumber);
  });
  return container;
}

function numericInput(value, min, max) {
  const input = node("input");
  Object.assign(input, { type: "number", value, min, max, step: 1, required: true });
  return input;
}

function addStatIcon(field, filename) {
  const container = node("div", "", "stat-control");
  const image = node("span");
  image.className = "stat-icon";
  image.dataset.icon = filename;
  image.style.maskImage = `url("stat-icons/${filename}.webp")`;
  image.setAttribute("aria-hidden", "true");
  const heading = node("span", "", "stat-icon-label");
  heading.append(image, field.firstChild);
  field.prepend(heading);
  const input = field.querySelector("input");
  const stepper = node("div", "", "stat-stepper");
  const decrease = node("button", "−");
  const increase = node("button", "+");
  const label = heading.textContent;
  decrease.type = increase.type = "button";
  decrease.setAttribute("aria-label", `${label} 감소`);
  increase.setAttribute("aria-label", `${label} 증가`);
  function refresh() {
    decrease.disabled = !input.validity.valid || input.valueAsNumber <= Number(input.min);
    increase.disabled = !input.validity.valid || input.valueAsNumber >= Number(input.max);
  }
  function step(amount) {
    input.value = Math.max(Number(input.min), Math.min(Number(input.max), input.valueAsNumber + amount));
    input.dispatchEvent(new Event("input", { bubbles: true }));
  }
  decrease.addEventListener("click", () => step(-1));
  increase.addEventListener("click", () => step(1));
  input.addEventListener("input", refresh);
  field.append(stepper);
  stepper.append(decrease, input, increase);
  container.append(field);
  refresh();
  return container;
}

function renderAdvanced(edited) {
  const gender = byId("gender");
  gender.options[0].disabled = Boolean(selected.gender);
  gender.value = edited.gender || "";
  byId("alpha").checked = edited.alpha;
  byId("awakened").checked = edited.awakened;
  byId("friendship").value = edited.friendship;
  const soulIcons = ["health", "attack", "defense", "work_speed"];
  byId("soul-fields").replaceChildren(...soulLabels.map((label, index) =>
    addStatIcon(numberField(label, edited.souls[index], 0, 20, (value) => {
      const scores = [...palData(selected).souls];
      scores[index] = value;
      stage("souls", scores);
    }), soulIcons[index])));
  byId("work-fields").replaceChildren(...catalog.work.map(({ ID, NameKO }) => {
    const original = selected.work?.[ID] || 0;
    const base = selected.baseWork?.[ID] ?? 0;
    const control = addStatIcon(numberField(NameKO, base + (edited.work?.[ID] ?? original), base, base + 10, (value) => {
      const delta = { ...drafts.get(selected.id)?.work };
      const bonus = value - base;
      if (bonus === original) delete delta[ID];
      else delta[ID] = bonus;
      stage("work", Object.keys(delta).length ? delta : selected.work);
    }), ID);
    return control;
  }));
  byId("work-rank-help").textContent = selected.baseWork == null
    ? "이 팰의 기본 적성 정보가 없어 저장된 추가 랭크만 표시합니다."
    : "기본 적성과 추가 랭크를 합산한 값입니다. 응축과 거점 효과는 반영되지 않습니다.";
  byId("skill-search").value = "";
  renderSkills();
  renderPresetBars();
  showPalTab(document.querySelector("[data-pal-tab][aria-pressed='true']").dataset.palTab);
}

function filteredCatalog(entries, query) {
  const compact = (text) => text.toLowerCase().replaceAll(" ", "");
  const key = compact(query.trim());
  return entries.filter((item) => compact(`${item.name} ${item.english} ${item.id} ${item.description}`).includes(key));
}

function renderSkills() {
  if (!selected) return;
  const chosen = palData(selected).skills;
  byId("skill-count").textContent = `${chosen.length} / 3`;
  const chips = byId("selected-skills");
  chips.replaceChildren();
  for (const id of chosen) {
    const name = optionName(catalog.skills, id);
    const chip = node("button", `${name} ×`, "chip");
    chip.type = "button";
    chip.setAttribute("aria-label", `${name} 제거`);
    chip.addEventListener("click", () => {
      stage("skills", chosen.filter((key) => key !== id));
      renderSkills();
      byId("skill-search").focus();
    });
    chips.append(chip);
  }
  if (!chosen.length) chips.append(node("span", "선택한 액티브 스킬 없음", "muted"));
  const options = byId("skill-options");
  options.replaceChildren();
  if (chosen.length >= 3) {
    options.append(node("p", "기존 스킬을 하나 제거하면 새 스킬을 넣을 수 있습니다.", "empty"));
    return;
  }
  const available = filteredCatalog(catalog.skills, byId("skill-search").value).filter((item) => !chosen.includes(item.id));
  for (const item of available.slice(0, 25)) {
    const add = node("button", item.name || item.english || item.id, "passive-option");
    add.type = "button";
    add.append(node("small", item.description));
    add.addEventListener("click", () => {
      stage("skills", [...chosen, item.id]);
      byId("skill-search").value = "";
      renderSkills();
      byId("skill-search").focus();
    });
    options.append(add);
  }
  if (!available.length) options.append(node("p", "일치하는 스킬이 없습니다.", "empty"));
}

function optionName(entries, id) {
  const match = entries.find((entry) => entry.id === id);
  return match?.name || match?.english || id;
}

function renderPresetBars() {
  for (const [kind, section] of [["passives", "passive-presets"], ["skills", "skill-presets"]]) {
    const host = byId(section);
    const previous = host.querySelector("select")?.value;
    const choice = node("select");
    choice.setAttribute("aria-label", kind === "skills" ? "액티브 스킬 프리셋" : "패시브 프리셋");
    choice.add(new Option("프리셋 선택", ""));
    for (const preset of presets.filter((item) => item.kind === kind)) choice.add(new Option(preset.name, preset.name));
    if (Array.from(choice.options).some((item) => item.value === previous)) choice.value = previous;
    const apply = node("button", "적용");
    const save = node("button", "조합 저장");
    const remove = node("button", "삭제", "danger quiet");
    for (const button of [apply, save, remove]) button.type = "button";
    const update = () => { apply.disabled = remove.disabled = !choice.value; };
    choice.addEventListener("change", update);
    update();
    apply.addEventListener("click", () => {
      const preset = presets.find((item) => item.kind === kind && item.name === choice.value);
      if (!preset || !selected) return;
      stage(kind, preset.ids);
      if (kind === "skills") renderSkills();
      else renderPassives();
    });
    save.addEventListener("click", async () => {
      if (!selected) return;
      const ids = palData(selected)[kind];
      if (!ids.length) {
        status("저장할 스킬이나 패시브를 선택해 주세요.", true);
        return;
      }
      const name = window.prompt("프리셋 이름", choice.value);
      if (!name?.trim()) return;
      if (presets.some((item) => item.kind === kind && item.name === name.trim()) && !window.confirm("같은 이름의 프리셋을 바꿀까요?")) return;
      await updatePresets({ preset: { kind, name, ids }, delete: false });
    });
    remove.addEventListener("click", async () => {
      if (!choice.value || !window.confirm(`'${choice.value}' 프리셋을 삭제할까요?`)) return;
      await updatePresets({ preset: { kind, name: choice.value }, delete: true });
    });
    host.replaceChildren(choice, apply, save, remove);
  }
  if (selected) showPalTab(document.querySelector("[data-pal-tab][aria-pressed='true']").dataset.palTab);
}

async function updatePresets(payload) {
  try {
    presets = await (await request("/api/presets", payload)).json();
    renderPresetBars();
    status(payload.delete ? "프리셋을 삭제했습니다." : "프리셋을 저장했습니다.");
  } catch (error) {
    status(error.message, true);
  }
}

function fillCatalog(select, entries, text, prompt) {
  const previous = select.value;
  select.replaceChildren(new Option(prompt, ""));
  const matches = filteredCatalog(entries, text).slice(0, 60);
  for (const item of matches) select.add(new Option(`${item.name || item.english || item.id} · ${item.id}`, item.id));
  if (matches.some((item) => item.id === previous)) select.value = previous;
  else if (text.trim() && matches.length === 1) select.value = matches[0].id;
}

function queueAction(id, payload, description, previous) {
  if (busy) return;
  if (arguments.length >= 4 && payload.value === previous) actions.delete(id);
  else actions.set(id, { payload, description });
  updateActions();
}

function isDeleting(id) {
  return actions.has(`delete:${id}`);
}

byId("bulk-toggle").addEventListener("click", () => {
  bulkMode = !bulkMode;
  if (!bulkMode) bulkSelected.clear();
  byId("bulk-toggle").textContent = bulkMode ? "선택 종료" : "여러 팰 선택";
  byId("bulk-all").hidden = !bulkMode;
  byId("bulk-edit").hidden = !bulkMode;
  byId("bulk-delete").hidden = !bulkMode;
  renderList();
});
byId("bulk-all").addEventListener("click", () => {
  const ids = window.visiblePalIDs || [];
  const allSelected = ids.every((id) => bulkSelected.has(id));
  for (const id of ids) {
    if (allSelected) bulkSelected.delete(id);
    else bulkSelected.add(id);
  }
  renderList();
});
function openBulkDialog(operation) {
  byId("bulk-count").textContent = `${bulkSelected.size}마리 선택됨`;
  byId("bulk-message").textContent = "변경 검토에서 각 팰의 변경을 확인하고 취소할 수 있습니다.";
  byId("bulk-operation").value = operation;
  byId("bulk-level-field").hidden = operation !== "level";
  byId("bulk-passive-field").hidden = operation !== "passive";
  byId("bulk-dialog").showModal();
}
byId("bulk-edit").addEventListener("click", () => openBulkDialog("level"));
byId("bulk-delete").addEventListener("click", () => openBulkDialog("delete"));
byId("bulk-operation").addEventListener("change", (event) => {
  byId("bulk-level-field").hidden = event.target.value !== "level";
  byId("bulk-passive-field").hidden = event.target.value !== "passive";
});
byId("bulk-cancel").addEventListener("click", () => byId("bulk-dialog").close());
byId("bulk-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const operation = byId("bulk-operation").value;
  const input = byId("bulk-level");
  if (operation === "level" && !input.reportValidity()) return;
  const targets = world.pals.filter((pal) => bulkSelected.has(pal.id) && !isDeleting(pal.id));
  const passive = byId("bulk-passive").value;
  const blocked = operation === "passive" ? targets.filter((pal) => !palData(pal).passives.includes(passive) && palData(pal).passives.length >= maxPassives) : [];
  if (blocked.length) {
    byId("bulk-message").textContent = `패시브 슬롯이 가득 찬 팰 ${blocked.length}마리가 있습니다. 선택을 조정해 주세요.`;
    return;
  }
  for (const pal of targets) {
    if (operation === "delete") {
      queueAction(`delete:${pal.id}`, { kind: "deletePal", target: pal.id }, `${pal.nickname || pal.name} 삭제`);
      continue;
    }
    const field = operation === "level" ? "level" : "passives";
    const value = operation === "level" ? input.valueAsNumber : [...new Set([...palData(pal).passives, passive])];
    const change = { ...drafts.get(pal.id) };
    if (JSON.stringify(value) === JSON.stringify(pal[field])) delete change[field];
    else change[field] = value;
    if (Object.keys(change).length) drafts.set(pal.id, change);
    else drafts.delete(pal.id);
  }
  bulkSelected.clear();
  if (selected) renderSelected();
  renderList();
  updateActions();
  byId("bulk-dialog").close();
  status("선택한 팰의 변경을 예약했습니다.");
});

byId("manage-backups").addEventListener("click", async () => {
  if (!world || !desktop() || busy) return;
  const list = byId("backup-list");
  list.replaceChildren(node("p", "백업을 불러오는 중입니다.", "muted"));
  byId("backup-dialog").showModal();
  try {
    const backups = await desktop().ListBackups(world.path);
    list.replaceChildren();
    if (!backups.length) list.append(node("p", "이 월드의 백업이 없습니다.", "muted"));
    for (const backup of backups) {
      const row = node("div", "", "backup-row");
      const info = node("div");
      info.append(node("strong", backup.id.replace(/^(\d{4}-\d\d-\d\d)_(\d\d)-(\d\d)-(\d\d).*/, "$1 $2:$3:$4")), node("p", backup.files.join(" · "), "muted"));
      const restore = node("button", "복원");
      restore.type = "button";
      restore.addEventListener("click", async () => {
        if (drafts.size || actions.size) { status("예약된 변경을 저장하거나 취소한 뒤 복원해 주세요.", true); return; }
        if (!window.confirm(`선택한 백업을 복원할까요?\n${backup.files.join("\n")}\n현재 파일은 새 백업으로 보관됩니다.`)) return;
        restore.disabled = true;
        busy = true;
        updateActions();
        try {
          const path = world.path;
          const result = await desktop().RestoreBackup(path, world.digest, backup.id);
          byId("backup-dialog").close();
          try {
            displayWorld(await (await request("/api/open", { path })).json());
            byId("open-backup").hidden = false;
            status(`백업을 복원했습니다. 복원 전 파일 백업 · ${result.backupPath}`, false, true);
          } catch (error) {
            world = undefined;
            selected = undefined;
            byId("workspace").hidden = true;
            byId("empty-world").hidden = false;
            status(`복원은 완료됐습니다. 월드를 다시 열어 주세요. ${error.message || error}`, true);
          }
        } catch (error) {
          status(String(error), true);
        } finally {
          busy = false;
          restore.disabled = false;
          updateActions();
        }
      });
      row.append(info, restore);
      list.append(row);
    }
  } catch (error) { list.replaceChildren(node("p", String(error))); }
});
byId("backup-close").addEventListener("click", () => byId("backup-dialog").close());

function renderPlayer() {
  const player = world?.players.find((item) => item.id === byId("player-choice").value);
  const target = byId("player-fields");
  target.replaceChildren();
  if (!player) {
    target.append(node("p", "이 월드에 편집할 플레이어가 없습니다.", "muted"));
    return;
  }
  function group(legend, fields, layout) {
    const section = node("fieldset", "", `player-group panel ${layout}`);
    const grid = node("div", "", "player-grid");
    section.append(node("legend", legend), grid);
    for (const [kind, key, label, original, min, max] of fields) {
      const id = `${kind}:${player.id}:${key}`;
      const value = actions.get(id)?.payload.value ?? original;
      const field = numberField(label, value, min, max, (updated) => {
        queueAction(id, { kind, target: player.id, key, digest: player.digest, value: updated }, `${player.name} · ${label} ${original} → ${updated}`, original);
        field.classList.toggle("changed", updated !== original);
      });
      field.className = "player-stat";
      field.classList.toggle("changed", value !== original);
      grid.append(field);
    }
    target.append(section);
  }
  group("레벨과 포인트", [["playerLevel", "", "레벨", player.level, 1, catalog.maxLevel], ["playerUnused", "", "미사용 포인트", player.unused, 0, 65535]], "player-overview");
  group("기본 스탯", player.stats.map((stat) => ["playerStat", stat.id, stat.name, stat.value, 0, 255]), "player-base");
  group("강화 스탯", player.bonus.map((stat) => ["playerBonus", stat.id, stat.name, stat.value, 0, 255]), "player-bonus");
  if (player.relics?.length) group("힘의 석상", player.relics.map((relic) => ["playerRelic", relic.id, relic.name, relic.value, 0, 999]), "player-relics");
  else target.append(node("p", "Players 세이브가 있어야 힘의 석상 수치를 편집할 수 있습니다.", "muted"));
}

function describePalChange(pal, patch) {
  const names = { level: "레벨", stars: "응축", ivs: "개체값", passives: "패시브", skills: "액티브 스킬", souls: "팰 영혼", work: "노동 적성", gender: "성별", alpha: "우두머리", awakened: "각성", friendship: "친밀도" };
  return Object.entries(patch).map(([field, value]) => {
    if (field === "work") {
      const edits = Object.entries(value).map(([key, rank]) => `${catalog.work.find((item) => item.ID === key)?.NameKO || key} ${pal.work?.[key] || 0} → ${rank}`);
      return `${names[field]} ${edits.join(", ")}`;
    }
    if (field === "ivs" || field === "souls") {
      const labels = field === "ivs" ? ivLabels : soulLabels;
      const edits = value.flatMap((amount, index) => amount === pal[field][index] ? [] : [`${labels[index]} ${pal[field][index]} → ${amount}`]);
      return `${names[field]} ${edits.join(", ")}`;
    }
    const format = (data) => {
      if (field === "passives") return data.map((id) => passiveNames.get(id) || id).join(", ") || "없음";
      if (field === "skills") return data.map((id) => optionName(catalog.skills, id)).join(", ") || "없음";
      if (field === "gender") return { Male: "수컷", Female: "암컷" }[data] || "미지정";
      if (typeof data === "boolean") return data ? "켜짐" : "꺼짐";
      return data;
    };
    return `${names[field]} ${format(pal[field])} → ${format(value)}`;
  });
}

function showReview() {
  if ((!palForm.hidden && !palForm.reportValidity()) || busy) return;
  renderReview();
  byId("review-dialog").showModal();
}

function renderReview() {
  const list = byId("review-list");
  list.replaceChildren();
  const bundled = Array.from(actions.values()).some((action) => action.payload.kind === "playerRelic");
  const native = Boolean(desktop());
  byId("review-format").textContent = native ? `적용 대상 · ${world.name} · ${world.path}. 바뀌는 파일을 먼저 백업합니다.` : (bundled ? "Level.sav와 수정된 Players 파일을 ZIP으로 저장합니다." : "수정된 Level.sav를 별도 파일로 저장합니다.");
  byId("review-apply").hidden = !native;
  byId("review-download").classList.toggle("primary", !native);
  function row(name, detail, remove) {
    const line = node("div", "", "review-row");
    const text = node("div");
    text.append(node("strong", name));
    if (detail) text.append(node("p", detail, "muted"));
    const undo = node("button", "취소");
    undo.type = "button";
    undo.addEventListener("click", () => {
      remove();
      if (selected) renderSelected();
      renderList();
      renderPlayer();
      renderStorage();
      updateActions();
      renderReview();
    });
    line.append(text, undo);
    list.append(line);
  }
  for (const [id, patch] of drafts) {
    const pal = world.pals.find((entry) => entry.id === id);
    row(pal.nickname || pal.name, describePalChange(pal, patch).join(" / "), () => drafts.delete(id));
  }
  for (const [id, action] of actions) row(action.description, "", () => actions.delete(id));
  if (!list.children.length) list.append(node("p", "저장할 변경 사항이 없습니다.", "muted"));
  byId("review-download").disabled = !drafts.size && !actions.size;
  byId("review-apply").disabled = byId("review-download").disabled;
}

for (const tab of document.querySelectorAll("[data-panel]")) {
  tab.addEventListener("click", () => {
    if (!palForm.hidden && !palForm.reportValidity()) return;
    showPanel(tab.dataset.panel);
  });
}
for (const tab of document.querySelectorAll("[data-pal-tab]")) {
  tab.addEventListener("click", () => {
    if (palForm.reportValidity()) showPalTab(tab.dataset.palTab);
  });
}
byId("gender").addEventListener("change", (event) => stage("gender", event.target.value));
for (const flag of ["alpha", "awakened"]) byId(flag).addEventListener("change", (event) => stage(flag, event.target.checked));
byId("friendship").addEventListener("input", (event) => {
  if (event.target.validity.valid) stage("friendship", event.target.valueAsNumber);
});
byId("skill-search").addEventListener("input", renderSkills);
byId("player-choice").addEventListener("change", renderPlayer);
byId("review-close").addEventListener("click", () => { if (!busy) byId("review-dialog").close(); });
byId("review-dialog").addEventListener("cancel", (event) => { if (busy) event.preventDefault(); });

byId("delete-pal").addEventListener("click", () => {
  if (!selected || !window.confirm(`${selected.nickname || selected.name}의 삭제를 예약할까요?`)) return;
  drafts.delete(selected.id);
  queueAction(`delete:${selected.id}`, { kind: "deletePal", target: selected.id }, `${selected.nickname || selected.name} 삭제`);
  renderSelected();
  renderList();
});

byId("add-pal-open").addEventListener("click", () => {
  const choice = byId("add-pal-player");
  choice.replaceChildren(...world.players.filter((player) => player.hasBox).map((player) => new Option(player.name, player.id)));
  byId("species-search").value = "";
  byId("species-choice").replaceChildren(new Option("팰 종족 선택", ""), ...catalog.species.map((item) => new Option(item.name || item.id, item.id)));
  byId("species-choice").value = "";
  showSpeciesPreview();
  renderSpeciesResults();
  byId("add-pal-level").value = 1;
  byId("add-pal-dialog").showModal();
});
byId("add-pal-cancel").addEventListener("click", () => byId("add-pal-dialog").close());
function showSpeciesPreview() {
  const item = catalog.species.find((entry) => entry.id === byId("species-choice").value);
  const preview = byId("species-preview");
  byId("add-pal-submit").disabled = !item;
  preview.hidden = !item;
  if (!item) {
    preview.replaceChildren();
    return;
  }
  const name = item.name || item.english || item.id;
  preview.replaceChildren(portrait(item.icon, name, true), node("strong", name), node("span", "선택됨", "species-selected"));
}
function renderSpeciesResults() {
  const query = byId("species-search").value;
  const selectedID = byId("species-choice").value;
  const results = filteredCatalog(catalog.species, query);
  const nameCounts = new Map();
  for (const item of catalog.species) {
    const name = item.name || item.english || item.id;
    nameCounts.set(name, (nameCounts.get(name) || 0) + 1);
  }
  const list = byId("species-results");
  const options = results.map((item) => {
    const name = item.name || item.english || item.id;
    const button = node("button", "", "species-option");
    button.type = "button";
    button.setAttribute("aria-pressed", String(item.id === selectedID));
    button.append(portrait(item.icon, name), node("span", name));
    if (nameCounts.get(name) > 1) button.append(node("small", item.id, "species-id"));
    button.addEventListener("click", () => {
      byId("species-choice").value = item.id;
      showSpeciesPreview();
      renderSpeciesResults();
    });
    return button;
  });
  list.replaceChildren(...options);
  if (!options.length) list.append(node("p", "검색 결과가 없습니다.", "empty"));
}
byId("species-search").addEventListener("input", (event) => {
  renderSpeciesResults();
});
byId("species-choice").addEventListener("change", showSpeciesPreview);
byId("add-pal-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const player = world.players.find((item) => item.id === byId("add-pal-player").value);
  const key = byId("species-choice").value;
  const value = byId("add-pal-level").valueAsNumber;
  queueAction(`add:${++actionSequence}`, { kind: "addPal", target: player.id, key, value, digest: player.digest }, `${player.name} 팰박스 · ${optionName(catalog.species, key)} Lv. ${value} 추가`);
  byId("add-pal-dialog").close();
  status("새 팰 추가를 예약했습니다.");
});
