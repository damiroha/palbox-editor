"use strict";

const storageSlots = byId("storage-slots");
const storageDetail = byId("storage-detail");
const storageSearch = byId("storage-search");
const openItemPicker = byId("open-item-picker");
const itemPicker = byId("item-picker");
const itemPickerSearch = byId("item-picker-search");
const itemQuantity = byId("item-picker-quantity");
const formatItemCount = new Intl.NumberFormat("ko-KR");
let storageID;
let storageSelection;
let pickerSelection;

function activeStorage() {
  return world?.storage.find((store) => store.id === byId("storage-choice").value);
}

function storageCountKey(storage, item) {
  return `count:${storage.id}:${item.slot}`;
}

function effectiveItemCount(storage, item) {
  return actions.get(storageCountKey(storage, item))?.payload.value ?? item.count;
}

function itemArt(item, label, large = false) {
  const art = portrait(item.icon, label, large);
  art.classList.add("item-art");
  return art;
}

function itemSlot(item, chosen, count) {
  const name = item.name || item.english || item.id;
  const slot = node("button", "", "item-slot");
  slot.type = "button";
  slot.title = name;
  slot.setAttribute("aria-pressed", String(chosen));
  const icon = itemArt(item, name);
  if (count !== undefined) icon.append(node("span", formatItemCount.format(count), "item-count"));
  slot.append(icon, node("span", name, "item-name"));
  return slot;
}

function renderStorage() {
  const storage = activeStorage();
  if (storage?.id !== storageID) {
    storageID = storage?.id;
    storageSelection = undefined;
    storageSearch.value = "";
    storageSlots.scrollTop = 0;
  }
  storageSearch.disabled = !storage;
  openItemPicker.disabled = !storage || !catalog.items.length;
  renderStorageSlots(storage);
}

function renderStorageSlots(storage) {
  const query = storageSearch.value.trim().toLowerCase();
  const entries = storage?.items.filter((item) => `${item.name} ${item.id}`.toLowerCase().includes(query)) || [];
  if (!entries.some((item) => item.slot === storageSelection)) storageSelection = entries[0]?.slot;

  const contents = document.createDocumentFragment();
  for (const item of entries) {
    const button = itemSlot(item, item.slot === storageSelection, effectiveItemCount(storage, item));
    button.dataset.slot = item.slot;
    setSlotQuantity(button, storage, item);
    button.addEventListener("click", () => {
      storageSlots.querySelector('[aria-pressed="true"]')?.setAttribute("aria-pressed", "false");
      button.setAttribute("aria-pressed", "true");
      storageSelection = item.slot;
      renderStorageDetail(storage, item);
      if (window.matchMedia("(max-width: 680px)").matches) storageDetail.scrollIntoView({ block: "nearest" });
    });
    contents.append(button);
  }
  if (!entries.length) {
    const message = !storage ? "보관함을 찾을 수 없습니다." : query ? "검색 결과가 없습니다." : "빈 보관함입니다.";
    contents.append(node("p", message, "item-slots-empty muted"));
  }
  storageSlots.replaceChildren(contents);
  renderStorageDetail(storage, entries.find((item) => item.slot === storageSelection));
}

function setSlotQuantity(button, storage, item) {
  if (!button) return;
  const quantity = effectiveItemCount(storage, item);
  button.querySelector(".item-count").textContent = formatItemCount.format(quantity);
  button.dataset.edited = String(quantity !== item.count);
  button.setAttribute("aria-label", `${item.name}, ${item.slot + 1}번 슬롯, ${quantity}개`);
}

function renderStorageDetail(storage, item) {
  storageDetail.replaceChildren();
  if (!item) {
    storageDetail.append(node("p", "선택한 아이템 없음", "muted"));
    return;
  }

  const heading = node("div", "", "item-detail-heading");
  const labels = node("div");
  labels.append(node("h2", item.name), node("small", `${item.slot + 1}번 슬롯`, "muted"));
  heading.append(itemArt(item, item.name, true), labels);

  const label = node("label", "수량", "item-quantity-label");
  label.htmlFor = "storage-item-quantity";
  const max = item.max || 99999;
  const input = numericInput(effectiveItemCount(storage, item), 0, max);
  input.id = label.htmlFor;
  const stepper = node("div", "", "item-stepper");
  const minus = node("button", "−");
  const plus = node("button", "+");
  const notice = node("p", "", "muted item-quantity-change");
  const undo = node("button", "되돌리기", "quiet");
  minus.setAttribute("aria-label", "수량 1 감소");
  plus.setAttribute("aria-label", "수량 1 증가");
  stepper.append(minus, input, plus);
  storageDetail.append(heading, label, stepper, notice, undo);

  function updateEditor() {
    const count = effectiveItemCount(storage, item);
    const editingCount = input.valueAsNumber;
    const changed = count !== item.count;
    minus.disabled = !Number.isFinite(editingCount) || editingCount <= 0;
    plus.disabled = !Number.isFinite(editingCount) || editingCount >= max;
    notice.hidden = undo.hidden = !changed;
    notice.textContent = changed ? `${formatItemCount.format(item.count)} → ${formatItemCount.format(count)}` : "";
  }
  function stageQuantity() {
    if (input.validity.valid) {
      const count = input.valueAsNumber;
      queueAction(storageCountKey(storage, item), { kind: "itemCount", target: storage.id, key: item.id, slot: item.slot, value: count }, `${storage.name} · ${item.name} (${item.slot + 1}번) ${item.count} → ${count}`, item.count);
      setSlotQuantity(storageSlots.querySelector(`[data-slot="${item.slot}"]`), storage, item);
    }
    updateEditor();
  }
  function stepQuantity(delta) {
    input.value = Math.max(0, Math.min(max, input.valueAsNumber + delta));
    stageQuantity();
  }
  input.addEventListener("input", stageQuantity);
  input.addEventListener("blur", () => {
    if (!input.validity.valid) input.value = effectiveItemCount(storage, item);
    updateEditor();
  });
  minus.addEventListener("click", () => stepQuantity(-1));
  plus.addEventListener("click", () => stepQuantity(1));
  undo.addEventListener("click", () => {
    input.value = item.count;
    queueAction(storageCountKey(storage, item), { value: item.count }, "", item.count);
    setSlotQuantity(storageSlots.querySelector(`[data-slot="${item.slot}"]`), storage, item);
    updateEditor();
    input.focus();
  });
  updateEditor();
}

function updatePickerSelection() {
  const name = pickerSelection?.name || pickerSelection?.english || pickerSelection?.id;
  byId("item-picker-selection").textContent = name || "아이템 선택";
  byId("item-picker-selection").title = name || "";
  itemQuantity.max = pickerSelection?.maxStack === 1 ? 100 : 99999;
  byId("queue-item").disabled = !pickerSelection || !itemQuantity.validity.valid;
}

function renderItemPicker() {
  const matches = filteredCatalog(catalog.items, itemPickerSearch.value);
  const results = byId("item-picker-results");
  if (pickerSelection && !matches.includes(pickerSelection)) pickerSelection = undefined;
  const elements = document.createDocumentFragment();
  for (const item of matches.slice(0, 84)) {
    const button = itemSlot(item, item === pickerSelection);
    button.addEventListener("click", () => {
      results.querySelector('[aria-pressed="true"]')?.setAttribute("aria-pressed", "false");
      pickerSelection = item;
      button.setAttribute("aria-pressed", "true");
      updatePickerSelection();
    });
    elements.append(button);
  }
  if (!matches.length) elements.append(node("p", "검색 결과가 없습니다.", "item-slots-empty muted"));
  else if (matches.length > 84) elements.append(node("p", "앞의 84개를 표시합니다. 검색어로 범위를 좁힐 수 있어요.", "item-slots-empty muted"));
  results.replaceChildren(elements);
  results.scrollTop = 0;
  updatePickerSelection();
}

byId("storage-choice").addEventListener("change", renderStorage);
storageSearch.addEventListener("input", () => {
  storageSlots.scrollTop = 0;
  renderStorageSlots(activeStorage());
});
openItemPicker.addEventListener("click", () => {
  if (!activeStorage() || itemPicker.open) return;
  pickerSelection = undefined;
  itemPickerSearch.value = "";
  itemQuantity.value = 1;
  renderItemPicker();
  itemPicker.showModal();
  itemPickerSearch.focus();
});
itemPickerSearch.addEventListener("input", renderItemPicker);
itemPickerSearch.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !event.isComposing) {
    event.preventDefault();
    itemPicker.close();
  }
});
itemQuantity.addEventListener("input", updatePickerSelection);
byId("close-item-picker").addEventListener("click", () => itemPicker.close());
itemPicker.addEventListener("close", () => openItemPicker.focus());
byId("item-picker-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const storage = activeStorage();
  if (!storage || !pickerSelection || !itemQuantity.validity.valid) return;
  const name = pickerSelection.name || pickerSelection.english || pickerSelection.id;
  const count = itemQuantity.valueAsNumber;
  queueAction(`give:${++actionSequence}`, { kind: "giveItem", target: storage.id, key: pickerSelection.id, value: count }, `${storage.name} · ${name} ${count}개 추가`);
  itemPicker.close();
  status(`${name} ${count}개 추가를 예약했습니다.`);
});
