"use strict";

function inspectPal(pal, reference) {
  const errors = [];
  const warnings = [];
  function checkRange(label, value, min, max) {
    if (Number.isInteger(value) && value >= min && value <= max) return true;
    errors.push(`${label} ${value} · 허용 범위 ${min}~${max}`);
    return false;
  }

  function checkSlots(label, ids, limit, names) {
    if (ids.length > limit) errors.push(`${label} 슬롯 ${ids.length}개 · 최대 ${limit}개`);
    const seen = new Set();
    for (const id of ids) {
      const key = id.toLowerCase();
      if (seen.has(key)) errors.push(`${label} 중복 · ${names.get(key) || id}`);
      else if (!names.has(key)) warnings.push(`${label} 목록에 없는 ID · ${id}`);
      seen.add(key);
    }
  }

  if (!pal.knownSpecies) warnings.push(`종족을 게임 데이터에서 확인할 수 없습니다 · ${pal.species}`);
  checkRange("레벨", pal.level, 1, reference.maxLevel);
  checkRange("응축", pal.stars, 0, 4);
  pal.ivs.forEach((value, index) => checkRange(`개체값 ${ivLabels[index]}`, value, 0, 100));
  pal.souls.forEach((value, index) => checkRange(`영혼 강화 ${soulLabels[index]}`, value, 0, 20));
  checkSlots("패시브", pal.passives, maxPassives, reference.passives);
  checkSlots("장착 기술", pal.skills, 3, reference.skills);

  if (pal.baseWork == null) warnings.push("종족의 기본 노동 적성 데이터가 없어 합산 수치를 확인할 수 없습니다.");
  for (const [id, bonus] of Object.entries(pal.work || {})) {
    const name = reference.work.get(id);
    if (!checkRange(`${name || id} 추가 랭크`, bonus, 0, 10)) continue;
    if (!name) {
      warnings.push(`노동 적성 목록에 없는 ID · ${id}`);
      continue;
    }
    if (pal.baseWork == null || bonus === 0) continue;
    const base = pal.baseWork[id] ?? 0;
    if (base === 0) {
      warnings.push(`${name} · 기본 적성이 없어 응용 기술서로 올릴 수 없습니다. 기본 적성 기준 최대 0, 현재 입력 ${bonus}입니다.`);
    } else if (base + bonus > 10) {
      warnings.push(`${name} · 기본과 추가 랭크의 합은 ${base + bonus}입니다. 게임 내 노동 적성 상한은 10입니다.`);
    }
  }
  return { errors, warnings };
}

byId("inspect-pal").addEventListener("click", () => {
  if (!selected || busy || isDeleting(selected.id)) return;
  const pal = palData(selected);
  const reference = {
    maxLevel: catalog.maxLevel,
    passives: new Map([...passiveNames].map(([id, name]) => [id.toLowerCase(), name])),
    skills: new Map(catalog.skills.map(({ id, name }) => [id.toLowerCase(), name])),
    work: new Map(catalog.work.map(({ ID, NameKO }) => [ID, NameKO])),
  };
  const { errors, warnings } = inspectPal(pal, reference);
  const outcome = errors.length ? "문제가 발견됐어요" : warnings.length ? "확인이 필요한 항목이 있어요" : "검사한 항목에 문제가 없어요";
  const summary = byId("integrity-summary");
  summary.className = `integrity-status ${errors.length ? "is-error" : warnings.length ? "is-warning" : "is-ok"}`;
  summary.textContent = outcome;
  const results = byId("integrity-results");
  results.replaceChildren();
  for (const [title, entries] of [["문제 발견", errors], ["확인 필요", warnings]]) {
    if (!entries.length) continue;
    const list = node("ul");
    list.append(...entries.map((entry) => node("li", entry)));
    results.append(node("h3", title), list);
  }
  results.scrollTop = 0;
  byId("integrity-dialog").showModal();
});
