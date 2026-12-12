"use strict";

const breedingPicker = byId("breeding-picker");
const breedingSearch = byId("breeding-search");
const breedingOwner = byId("breeding-owner");
const breedingTargetButton = byId("choose-breeding-target");
const breedingCalculate = byId("calculate-breeding");
const parentQuery = byId("breed-parent-query");
const morePairs = byId("more-breeding-pairs");
const breedingSpecies = new Map();
const pairsPerPage = 100;
let breedingTarget;
let breedingSearchRun = 0;
let breedingMode = "owned";
let parentPairs = [];
let visiblePairs = pairsPerPage;
const breedingTraits = new Set();

function prepareBreedingPanel() {
  byId("breed-from-owned").disabled = !world;
  if (!world && breedingMode !== "all") setBreedingMode("all");
}

function setBreedingMode(mode) {
  if (mode === "owned" && !world) return;
  breedingMode = mode;
  const owned = mode === "owned";
  byId("breed-from-owned").setAttribute("aria-pressed", String(owned));
  byId("breed-all-pals").setAttribute("aria-pressed", String(!owned));
  byId("breeding-owner-field").hidden = !owned;
  byId("breeding-passive-goal").hidden = !owned;
  byId("breeding-form").classList.toggle("full-catalog", !owned);
  breedingCalculate.textContent = owned ? "경로 계산" : "조합 보기";
  byId("breeding-steps").setAttribute("aria-label", owned ? "교배 순서" : "부모 교배 조합");
  clearBreedingResult();
}

function resetBreeding(preserveView) {
  const previous = breedingOwner.value;
  breedingOwner.replaceChildren(...world.players.map((player) => new Option(player.name, player.id)));
  breedingOwner.add(new Option("월드 전체", ""));
  if (preserveView && Array.from(breedingOwner.options).some((option) => option.value === previous)) breedingOwner.value = previous;
  if (!preserveView) setBreedingTarget(undefined);
  else clearBreedingResult();
}

function clearBreedingResult() {
  breedingSearchRun++;
  byId("breeding-steps").replaceChildren();
  byId("breeding-summary").textContent = "";
  parentPairs = [];
  parentQuery.value = "";
  visiblePairs = pairsPerPage;
  byId("breed-parent-filter").hidden = true;
  morePairs.hidden = true;
  breedingCalculate.disabled = !breedingTarget || (breedingMode === "owned" && !world);
}

function setBreedingTarget(pal) {
  breedingTarget = pal;
  breedingTargetButton.querySelector(".pal-portrait")?.remove();
  const label = byId("breeding-target-name");
  label.textContent = pal ? pal.name : "팰 선택";
  if (pal) breedingTargetButton.prepend(portrait(pal.icon, pal.name));
  clearBreedingResult();
}

function filterBreedingSpecies() {
  const result = document.createDocumentFragment();
  const matches = filteredCatalog(Array.from(breedingSpecies.values()), breedingSearch.value);
  for (const pal of matches) {
    const option = node("button", "", "breeding-option");
    option.type = "button";
    const labels = node("span");
    labels.append(node("strong", pal.name), node("small", pal.english || pal.id, "muted"));
    option.append(portrait(pal.icon, pal.name), labels);
    option.addEventListener("click", () => {
      setBreedingTarget(pal);
      breedingPicker.close();
    });
    result.append(option);
  }
  if (!matches.length) result.append(node("p", "일치하는 팰이 없습니다.", "empty"));
  byId("breeding-options").replaceChildren(result);
  byId("breeding-options").scrollTop = 0;
}

function scopedBreedingStock() {
  const player = world.players.find((entry) => entry.id === breedingOwner.value);
  if (!player) return world.pals;
  return world.pals.filter((pal) => pal.ownerId === player.id || (
    !pal.ownerId && pal.location === "base" && player.guildId && pal.guildId === player.guildId
  ));
}

function genderLabel(gender) {
  return { Male: "수컷", Female: "암컷" }[gender] || "";
}

function breedingPalCard(species, detail, nickname) {
  const pal = breedingSpecies.get(species.toLowerCase());
  const name = pal?.name || species;
  const card = node("div", "", "breeding-pal");
  const labels = node("span");
  labels.append(node("strong", nickname || name));
  if (detail) labels.append(node("small", detail, "muted"));
  card.append(portrait(pal?.icon, name), labels);
  return card;
}

function renderBreedingRoute(result, stock) {
  const summary = byId("breeding-summary");
  const known = result.ownedTarget ? `${breedingTarget.name} ${result.ownedTarget}마리 보유 · ` : "";
  if (!result.steps.length) {
    const missing = [...breedingTraits].filter((trait) => !stock.some((pal) => palData(pal).passives.includes(trait)));
    summary.textContent = missing.length
      ? `보유 팰에서 목표 패시브를 찾지 못했습니다 · ${missing.map((trait) => passiveNames.get(trait) || trait).join(", ")}`
      : result.usable ? `${known}이 보유 범위에서는 교배 경로를 찾지 못했습니다.` : "이 범위에 성별을 확인할 수 있는 교배 후보가 없습니다.";
    return;
  }
  summary.textContent = `${known}최소 ${result.generations}세대 · 아래 순서로 ${result.steps.length}번 교배${breedingTraits.size ? " · 패시브 유전 성공 가정, 특수 제한과 확률 미반영" : ""}`;
  const owned = new Map(stock.map((pal) => [pal.id, pal]));
  const steps = document.createDocumentFragment();
  for (const step of result.steps) {
    const row = node("li", "", "breeding-step panel");
    row.append(node("span", String(step.no), "breeding-step-no"));
    for (const [index, parent] of step.parents.entries()) {
      if (index) row.append(node("span", "+", "breeding-operator"));
      const pal = owned.get(parent.ownedId);
      const traits = pal ? [...breedingTraits].filter((trait) => palData(pal).passives.includes(trait)).map((trait) => passiveNames.get(trait) || trait).join(", ") : "";
      const detail = pal ? [genderLabel(parent.gender), `Lv. ${palData(pal).level}`, locationLabel(pal), traits].filter(Boolean).join(" · ") : `${parent.step}번 새끼 · ${genderLabel(parent.gender)}`;
      row.append(breedingPalCard(parent.species, detail, pal?.nickname));
    }
    row.append(node("span", "→", "breeding-operator"));
    const child = breedingPalCard(step.child, step.gender ? `${genderLabel(step.gender)} 확보` : "목표 팰");
    child.classList.add("breeding-child");
    row.append(child);
    steps.append(row);
  }
  byId("breeding-steps").replaceChildren(steps);
}

function renderParentPairs() {
  const summary = byId("breeding-summary");
  const list = byId("breeding-steps");
  list.replaceChildren();
  if (!parentPairs.length) {
    summary.textContent = `${breedingTarget.name}의 교배 조합이 없습니다.`;
    return;
  }
  const normalize = (text) => text.toLowerCase().replaceAll(/\s+/g, "");
  const query = normalize(parentQuery.value);
  const matches = parentPairs.filter((pair) => pair.species.some((id) => {
    const pal = breedingSpecies.get(id.toLowerCase());
    return normalize(`${pal?.name || ""} ${pal?.english || ""} ${id}`).includes(query);
  }));
  summary.textContent = query ? `검색 결과 ${matches.length}개 · 전체 ${parentPairs.length}개` : `${breedingTarget.name}의 부모 조합 ${parentPairs.length}개`;
  byId("breed-parent-filter").hidden = false;
  morePairs.hidden = matches.length <= visiblePairs;
  const rows = document.createDocumentFragment();
  for (const pair of matches.slice(0, visiblePairs)) {
    const row = node("li", "", "breeding-pair panel");
    row.append(
      breedingPalCard(pair.species[0], genderLabel(pair.genders[0])),
      node("span", "+", "breeding-operator"),
      breedingPalCard(pair.species[1], genderLabel(pair.genders[1])),
    );
    if (!pair.genders[0]) row.append(node("small", "암수 한 쌍", "breeding-pair-flag muted"));
    rows.append(row);
  }
  list.append(rows);
}

async function calculateBreeding() {
  const fromOwned = breedingMode === "owned";
  if (!breedingTarget || (fromOwned && !world)) return;
  clearBreedingResult();
  const run = breedingSearchRun;
  byId("breeding-summary").textContent = fromOwned ? "교배 경로를 계산하고 있습니다…" : "부모 조합을 찾고 있습니다…";
  breedingCalculate.disabled = true;
  try {
    if (fromOwned) {
      const stock = scopedBreedingStock();
      const result = await (await request("/api/breeding", {
        target: breedingTarget.id,
        owned: stock.map((pal) => ({ id: pal.id, species: pal.species, gender: palData(pal).gender, passives: palData(pal).passives })),
        passives: [...breedingTraits],
      })).json();
      if (run === breedingSearchRun) renderBreedingRoute(result, stock);
    } else {
      const target = encodeURIComponent(breedingTarget.id);
      const result = await (await request(`/api/breeding/parents?target=${target}`)).json();
      if (run === breedingSearchRun) {
        parentPairs = result;
        renderParentPairs();
      }
    }
  } catch (error) {
    if (run === breedingSearchRun) byId("breeding-summary").textContent = error.message || String(error);
  } finally {
    if (run === breedingSearchRun) breedingCalculate.disabled = false;
  }
}

breedingTargetButton.addEventListener("click", () => {
  if (breedingPicker.open) return;
  breedingSearch.value = "";
  filterBreedingSpecies();
  breedingPicker.showModal();
  breedingSearch.focus();
});
breedingSearch.addEventListener("input", filterBreedingSpecies);
breedingSearch.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !event.isComposing) {
    event.preventDefault();
    breedingPicker.close();
  }
});
breedingPicker.addEventListener("close", () => breedingTargetButton.focus());
byId("close-breeding-picker").addEventListener("click", () => breedingPicker.close());
breedingOwner.addEventListener("change", clearBreedingResult);
function renderBreedingTraits() {
  const list = byId("breeding-passive-selected");
  list.replaceChildren(...[...breedingTraits].map((trait) => {
    const button = node("button", `${passiveNames.get(trait) || trait} ×`, "chip");
    button.type = "button";
    button.setAttribute("aria-label", `${passiveNames.get(trait) || trait} 제거`);
    button.addEventListener("click", () => { breedingTraits.delete(trait); renderBreedingTraits(); clearBreedingResult(); });
    return button;
  }));
  byId("breeding-add-passive").disabled = breedingTraits.size >= 4;
  byId("breeding-passive-count").textContent = `${breedingTraits.size} / 4`;
}
function renderBreedingPassiveOptions() {
  const matches = filteredCatalog(passives, byId("breeding-passive-search").value).filter((item) => !breedingTraits.has(item.id));
  const list = byId("breeding-passive-options");
  list.replaceChildren(...matches.map((item) => {
    const option = node("button", "", "passive-option");
    option.type = "button";
    option.append(node("strong", item.name || item.english || item.id));
    if (item.description) option.append(node("small", item.description));
    option.addEventListener("click", () => {
      if (breedingTraits.size >= 4) return;
      breedingTraits.add(item.id);
      renderBreedingTraits();
      clearBreedingResult();
      if (breedingTraits.size >= 4) byId("breeding-passive-picker").close();
      else renderBreedingPassiveOptions();
    });
    return option;
  }));
  if (!matches.length) list.append(node("p", "검색 결과가 없습니다.", "empty"));
}
byId("breeding-add-passive").addEventListener("click", () => {
  byId("breeding-passive-search").value = "";
  renderBreedingTraits();
  renderBreedingPassiveOptions();
  byId("breeding-passive-picker").showModal();
  byId("breeding-passive-search").focus();
});
byId("breeding-passive-search").addEventListener("input", renderBreedingPassiveOptions);
byId("breeding-passive-close").addEventListener("click", () => byId("breeding-passive-picker").close());
byId("breeding-passive-picker").addEventListener("close", () => {
  if (!byId("breeding-add-passive").disabled) byId("breeding-add-passive").focus();
});
byId("breed-from-owned").addEventListener("click", () => setBreedingMode("owned"));
byId("breed-all-pals").addEventListener("click", () => setBreedingMode("all"));
byId("breeding-form").addEventListener("submit", (event) => {
  event.preventDefault();
  calculateBreeding();
});
parentQuery.addEventListener("input", () => {
  visiblePairs = pairsPerPage;
  renderParentPairs();
});
morePairs.addEventListener("click", () => {
  visiblePairs += pairsPerPage;
  renderParentPairs();
});

window.addEventListener("DOMContentLoaded", async () => {
  try {
    const data = await (await request("/api/breeding/options")).json();
    for (const pal of data.species.sort((a, b) => a.name.localeCompare(b.name, "ko"))) breedingSpecies.set(pal.id.toLowerCase(), pal);
    byId("breeding-version").textContent = data.version;
    breedingTargetButton.disabled = !breedingSpecies.size;
  } catch (error) {
    byId("breeding-summary").textContent = error.message || String(error);
  }
});
