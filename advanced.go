package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sort"

	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/gvas"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/oodle"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/paldata"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/palsave"
)

func (edit palPatch) applyAdvanced(pal *palsave.Pal) error {
	if edit.Souls != nil {
		if len(edit.Souls) != len(soulFields) {
			return errors.New("영혼 강화 값 네 항목이 필요합니다")
		}
		for i, field := range soulFields {
			if value := edit.Souls[i]; value != pal.RankBonus(field) {
				if err := pal.SetRankBonus(field, value); err != nil {
					return err
				}
			}
		}
	}
	work := pal.WorkSuitabilityBonuses()
	for _, id := range sortedKeys(edit.Work) {
		value := edit.Work[id]
		if _, ok := paldata.WorkSuitabilityName(id); !ok {
			return fmt.Errorf("알 수 없는 노동 적성: %s", id)
		}
		if work[paldata.QualifyWorkSuitability(id)] != value {
			if err := pal.SetWorkSuitability(id, value); err != nil {
				return err
			}
		}
	}
	if edit.Skills != nil && !slices.Equal(*edit.Skills, pal.EquipWaza()) {
		seen := make(map[string]bool)
		for _, id := range *edit.Skills {
			if seen[id] {
				return fmt.Errorf("액티브 스킬이 중복됩니다: %s", id)
			}
			if _, ok := paldata.LookupSkill(id); !ok && !slices.Contains(pal.EquipWaza(), id) {
				return fmt.Errorf("알 수 없는 액티브 스킬: %s", id)
			}
			seen[id] = true
		}
		if err := pal.SetEquipWaza(*edit.Skills); err != nil {
			return err
		}
	}
	if edit.Gender != nil && *edit.Gender != pal.Gender() {
		if err := pal.SetGender(*edit.Gender); err != nil {
			return err
		}
	}
	if edit.Alpha != nil && *edit.Alpha != pal.IsBoss() {
		if err := pal.SetAlpha(*edit.Alpha); err != nil {
			return err
		}
	}
	if edit.Awakened != nil && *edit.Awakened != pal.IsAwakened() {
		if err := pal.SetAwakened(*edit.Awakened); err != nil {
			return err
		}
	}
	if edit.Friendship != nil && *edit.Friendship != pal.Friendship() {
		return pal.SetFriendship(*edit.Friendship)
	}
	return nil
}

type playerArchive struct {
	entry            *palsave.CharEntry
	save             *palsave.PlayerSave
	filename, digest string
	raw              []byte
	format           oodle.SaveType
	dirty            bool
}

type scoreView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value int    `json:"value"`
}

type playerView struct {
	ID      string      `json:"id"`
	GuildID string      `json:"guildId,omitempty"`
	Name    string      `json:"name"`
	Digest  string      `json:"digest"`
	HasBox  bool        `json:"hasBox"`
	Level   int         `json:"level"`
	Unused  int         `json:"unused"`
	Stats   []scoreView `json:"stats"`
	Bonus   []scoreView `json:"bonus"`
	Relics  []scoreView `json:"relics"`
}

func (w *worldFile) playerViews() []playerView {
	out := make([]playerView, 0, len(w.players))
	for _, id := range sortedKeys(w.players) {
		player := w.players[id]
		pal := player.entry.Pal
		name := pal.Nickname()
		if name == "" {
			name = id
		}
		view := playerView{ID: id, Name: name, Digest: player.digest, Level: pal.Level(), Unused: pal.UnusedStatusPoint()}
		if guild, ok := w.world.GuildOf(player.entry.PlayerUID); ok {
			view.GuildID = guild.ID.String()
		}
		view.Stats = statusScores(pal.StatusPoints(palsave.StatusPointList))
		view.Bonus = statusScores(pal.StatusPoints(palsave.ExStatusPointList))
		if player.save != nil {
			_, view.HasBox = player.save.PalStorageContainer()
			have := player.save.Relics()
			for _, relic := range paldata.Relics() {
				key := paldata.QualifyRelic(relic.ID)
				view.Relics = append(view.Relics, scoreView{key, relic.NameKO, have[key]})
			}
		}
		out = append(out, view)
	}
	return out
}

func statusScores(have map[string]int) []scoreView {
	out := make([]scoreView, 0)
	for _, score := range paldata.StatusPoints() {
		out = append(out, scoreView{score.ID, score.NameKO, have[score.ID]})
	}
	for _, id := range sortedKeys(have) {
		if _, known := paldata.StatusPointName(id); !known {
			out = append(out, scoreView{id, id, have[id]})
		}
	}
	return out
}

type itemView struct {
	Slot  int32  `json:"slot"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int32  `json:"count"`
	Icon  string `json:"icon,omitempty"`
	Max   int    `json:"max,omitempty"`
}

type storageView struct {
	ID    string     `json:"id"`
	Group string     `json:"group"`
	Name  string     `json:"name"`
	Items []itemView `json:"items"`
}

func (w *worldFile) collectStorage() {
	w.storage = make(map[string]storageView)
	add := func(id gvas.GUID, group, name string) {
		if _, ok := w.world.Container(id); !ok {
			return
		}
		out := storageView{ID: id.String(), Group: group, Name: name, Items: make([]itemView, 0)}
		for _, stack := range w.world.ContainerContents(id) {
			name, max := stack.ItemID, 0
			if item, ok := paldata.LookupItem(stack.ItemID); ok {
				if item.NameKO != "" {
					name = item.NameKO
				}
				max = item.MaxStackCount
			}
			out.Items = append(out.Items, itemView{Slot: stack.Index, ID: stack.ItemID, Name: name, Count: stack.Count, Icon: itemIcon(stack.ItemID), Max: max})
		}
		sort.Slice(out.Items, func(i, j int) bool { return out.Items[i].Slot < out.Items[j].Slot })
		w.storage[out.ID] = out
	}
	for _, player := range w.players {
		if player.save == nil {
			continue
		}
		if id, ok := player.save.InventoryContainer(palsave.ContainerCommon); ok {
			name := player.entry.Pal.Nickname()
			if name == "" {
				name = player.entry.PlayerUID.String()
			}
			add(id, "플레이어 인벤토리", name)
		}
	}
	camps := make(map[gvas.GUID]string)
	for i, camp := range w.world.BaseCamps() {
		name := camp.Name
		if name == "" {
			name = fmt.Sprintf("거점 %d", i+1)
		}
		camps[camp.ID] = name
	}
	for _, storage := range w.world.CampStorages() {
		name := camps[storage.CampID]
		if name == "" {
			name = "거점 보관함"
		}
		add(storage.ContainerID, name, storage.Kind)
	}
}

func (w *worldFile) storageViews() []storageView {
	out := make([]storageView, 0, len(w.storage))
	for _, entry := range w.storage {
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Group == "플레이어 인벤토리") != (b.Group == "플레이어 인벤토리") {
			return a.Group == "플레이어 인벤토리"
		}
		if a.Group != b.Group {
			return a.Group < b.Group
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
	return out
}

type editAction struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Key    string `json:"key"`
	Digest string `json:"digest"`
	Value  int    `json:"value"`
	Slot   int32  `json:"slot"`
}

func (w *worldFile) applyAction(edit editAction) error {
	switch edit.Kind {
	case "addPal":
		return w.addPal(edit)
	case "deletePal":
		entry := w.entries[edit.Target]
		if entry == nil {
			return errors.New("삭제할 팰을 찾을 수 없습니다")
		}
		if err := w.world.DeletePal(entry.InstanceID); err != nil {
			return err
		}
		delete(w.entries, edit.Target)
		return nil
	case "itemCount", "giveItem":
		return w.editItem(edit)
	case "playerLevel", "playerUnused", "playerStat", "playerBonus", "playerRelic":
		return w.editPlayer(edit)
	default:
		return fmt.Errorf("지원하지 않는 변경입니다: %s", edit.Kind)
	}
}

func (w *worldFile) addPal(edit editAction) error {
	player := w.players[edit.Target]
	if player == nil || player.save == nil {
		return errors.New("팰을 받을 플레이어의 세이브 파일이 필요합니다")
	}
	if player.digest != edit.Digest {
		return errors.New("플레이어 세이브가 변경되었습니다. 월드를 다시 열어 주세요")
	}
	box, ok := player.save.PalStorageContainer()
	if !ok || box.IsZero() {
		return errors.New("팰박스가 없습니다")
	}
	if _, ok := paldata.LookupPal(edit.Key); !ok {
		return fmt.Errorf("알 수 없는 종족: %s", edit.Key)
	}
	_, err := w.world.AddPal(palsave.NewPalSpec{SpeciesID: edit.Key, Level: edit.Value, Rank: 1, Owner: player.entry.PlayerUID, Container: box})
	return err
}

func (w *worldFile) editPlayer(edit editAction) error {
	player := w.players[edit.Target]
	if player == nil {
		return errors.New("플레이어를 찾을 수 없습니다")
	}
	pal := player.entry.Pal
	switch edit.Kind {
	case "playerLevel":
		exp, ok := palsave.TotalPlayerExpForLevel(edit.Value)
		if !ok || edit.Value > palsave.MaxPalLevel {
			return fmt.Errorf("플레이어 레벨은 1~%d 사이여야 합니다", palsave.MaxPalLevel)
		}
		return pal.SetLevelWithExp(edit.Value, exp)
	case "playerUnused":
		return pal.SetUnusedStatusPoint(edit.Value)
	case "playerStat", "playerBonus":
		list := palsave.StatusPointList
		if edit.Kind == "playerBonus" {
			list = palsave.ExStatusPointList
		}
		if _, known := paldata.StatusPointName(edit.Key); !known && !slices.Contains(pal.StatusPointOrder(list), edit.Key) {
			return fmt.Errorf("알 수 없는 스탯: %s", edit.Key)
		}
		return pal.SetStatusPoint(list, edit.Key, edit.Value)
	case "playerRelic":
		if player.save == nil || player.digest != edit.Digest {
			return errors.New("플레이어 세이브를 확인할 수 없습니다. 월드를 다시 열어 주세요")
		}
		if _, known := paldata.RelicName(edit.Key); !known {
			return fmt.Errorf("알 수 없는 석상 강화 항목: %s", edit.Key)
		}
		if !player.dirty {
			encoded, err := player.save.Encode()
			if err != nil || !bytes.Equal(encoded, player.raw) {
				return errors.New("플레이어 세이브 인코딩 결과가 원본과 일치하지 않습니다")
			}
		}
		if err := player.save.SetRelic(edit.Key, edit.Value); err != nil {
			return err
		}
		player.dirty = true
	}
	return nil
}

func (w *worldFile) editItem(edit editAction) error {
	if _, ok := w.storage[edit.Target]; !ok {
		return errors.New("선택한 보관함을 찾을 수 없습니다")
	}
	if edit.Value < 0 || edit.Value > 99999 {
		return errors.New("수량은 0~99,999 범위여야 합니다")
	}
	id, err := gvas.ParseGUID(edit.Target)
	if err != nil {
		return err
	}
	item, known := paldata.LookupItem(edit.Key)
	if edit.Kind == "itemCount" {
		for _, stack := range w.world.ContainerContents(id) {
			if stack.Index == edit.Slot && stack.ItemID == edit.Key {
				if known && item.MaxStackCount > 0 && edit.Value > item.MaxStackCount {
					return fmt.Errorf("슬롯당 최대 수량은 %d개입니다", item.MaxStackCount)
				}
				return w.world.SetSlotCount(id, edit.Slot, int32(edit.Value))
			}
		}
		return errors.New("수량을 바꿀 아이템 슬롯을 찾을 수 없습니다")
	}
	if !known || edit.Value == 0 {
		return errors.New("아이템을 선택하고 지급 수량을 1개 이상 입력하세요")
	}
	if item.MaxStackCount != 1 {
		_, err := w.world.GiveStackableItem(id, edit.Key, int32(edit.Value), int32(item.MaxStackCount))
		return err
	}
	if edit.Value > 100 {
		return errors.New("개별 장비는 한 번에 최대 100개까지 추가할 수 있습니다")
	}
	donor := edit.Key
	if !w.world.HasDynamicItem(donor) {
		donor = ""
		for _, candidate := range paldata.ItemsOfType(item.TypeB) {
			if w.world.HasDynamicItem(candidate.ID) {
				donor = candidate.ID
				break
			}
		}
	}
	if donor == "" {
		return errors.New("이 종류의 장비를 만들려면 세이브에 같은 종류의 장비가 하나 이상 있어야 합니다")
	}
	for i := 0; i < edit.Value; i++ {
		if _, err := w.world.GiveInstancedItem(id, edit.Key, donor); err != nil {
			return err
		}
	}
	return nil
}

func compressVerified(raw []byte, format oodle.SaveType) ([]byte, error) {
	packed, err := oodle.CompressSav(raw, format)
	if err != nil {
		return nil, err
	}
	unpacked, actual, err := oodle.DecompressSav(packed)
	if err != nil || actual != format || !bytes.Equal(unpacked, raw) {
		return nil, errors.New("편집본 압축 검증에 실패했습니다")
	}
	return packed, nil
}

func (w *worldFile) preparePlayerSaves() ([]preparedSave, error) {
	var saves []preparedSave
	for _, id := range sortedKeys(w.players) {
		player := w.players[id]
		if !player.dirty {
			continue
		}
		raw, err := player.save.Encode()
		if err != nil {
			return nil, err
		}
		data, err := compressVerified(raw, player.format)
		if err != nil {
			return nil, err
		}
		saves = append(saves, preparedSave{
			path: filepath.Join(filepath.Dir(w.path), "Players", player.filename), digest: player.digest, data: data,
		})
	}
	return saves, nil
}

func (p *preparedWorld) bundle() ([]byte, error) {
	var output bytes.Buffer
	archive := zip.NewWriter(&output)
	write := func(name string, data []byte) error {
		file, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return err
		}
		_, err = file.Write(data)
		return err
	}
	if err := write("Level.sav", p.level.data); err != nil {
		return nil, err
	}
	for _, player := range p.players {
		if err := write("Players/"+filepath.Base(player.path), player.data); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
