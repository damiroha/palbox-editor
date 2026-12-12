package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/gvas"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/oodle"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/paldata"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/palsave"
)

type worldChoice struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Modified time.Time `json:"modified"`
}

func discoverWorlds() []worldChoice {
	worlds := make([]worldChoice, 0)
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return worlds
	}
	root := filepath.Join(local, "Pal", "Saved", "SaveGames")
	accounts, _ := os.ReadDir(root)
	for _, account := range accounts {
		if !account.IsDir() {
			continue
		}
		folders, _ := os.ReadDir(filepath.Join(root, account.Name()))
		for _, folder := range folders {
			if !folder.IsDir() {
				continue
			}
			path := filepath.Join(root, account.Name(), folder.Name(), "Level.sav")
			if stat, err := os.Stat(path); err == nil && stat.Mode().IsRegular() {
				worlds = append(worlds, worldChoice{path, worldName(path), stat.ModTime()})
			}
		}
	}
	sort.SliceStable(worlds, func(i, j int) bool { return worlds[i].Modified.After(worlds[j].Modified) })
	return worlds
}

func worldName(levelPath string) string {
	dir := filepath.Dir(levelPath)
	file, _, _, err := readArchive(filepath.Join(dir, "LevelMeta.sav"))
	if err == nil {
		if name := findWorldName(file.Root); name != "" {
			return name
		}
	}
	return filepath.Base(dir)
}

func findWorldName(props *gvas.Properties) string {
	if value, _ := props.Get("WorldName"); value != nil {
		if name, ok := value.(*gvas.StrProperty); ok {
			return name.Value.Value
		}
	}
	value, _ := props.Get("SaveData")
	if data, ok := value.(*gvas.StructProperty); ok {
		if structure, ok := data.Value.(*gvas.StructProperties); ok {
			return findWorldName(structure.Props)
		}
	}
	return ""
}

type worldFile struct {
	path     string
	digest   string
	format   oodle.SaveType
	raw      []byte
	file     *gvas.File
	world    *palsave.World
	entries  map[string]*palsave.CharEntry
	palViews []palView
	players  map[string]*playerArchive
	storage  map[string]storageView
}

type palView struct {
	ID         string         `json:"id"`
	Species    string         `json:"species"`
	Icon       string         `json:"icon,omitempty"`
	Name       string         `json:"name"`
	Nickname   string         `json:"nickname"`
	Owner      string         `json:"owner"`
	OwnerID    string         `json:"ownerId,omitempty"`
	GuildID    string         `json:"guildId,omitempty"`
	Location   string         `json:"location"`
	Base       string         `json:"base,omitempty"`
	Level      int            `json:"level"`
	Stars      int            `json:"stars"`
	IVs        [4]int         `json:"ivs"`
	Passives   []string       `json:"passives"`
	Skills     []string       `json:"skills"`
	Souls      [4]int         `json:"souls"`
	Work       map[string]int `json:"work"`
	BaseWork   map[string]int `json:"baseWork"`
	Gender     string         `json:"gender"`
	Alpha      bool           `json:"alpha"`
	Awakened   bool           `json:"awakened"`
	Friendship int            `json:"friendship"`

	KnownSpecies bool `json:"knownSpecies"`
}

var talentFields = [...]string{palsave.TalentHP, palsave.TalentShot, palsave.TalentDefense, palsave.TalentMelee}
var soulFields = [...]string{palsave.RankHP, palsave.RankAttack, palsave.RankDefence, palsave.RankCraftSpeed}

func readArchive(path string) (*gvas.File, oodle.SaveType, []byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, nil, err
	}
	return unpackArchive(data)
}

func unpackArchive(data []byte) (*gvas.File, oodle.SaveType, []byte, error) {
	raw, format, err := oodle.DecompressSav(data)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("세이브 압축 해제: %w", err)
	}
	file, err := gvas.Decode(raw, gvas.PalworldOptions())
	return file, format, raw, err
}

func openWorld(path string) (*worldFile, error) {
	path, err := levelSavePath(path)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	file, format, raw, err := unpackArchive(data)
	if err != nil {
		return nil, fmt.Errorf("월드 읽기: %w", err)
	}
	world, err := palsave.NewWorld(file, gvas.PalworldOptions())
	if err != nil {
		return nil, err
	}
	if err := world.Load(); err != nil {
		return nil, err
	}
	result := &worldFile{path: path, digest: fmt.Sprintf("%x", sha256.Sum256(data)), format: format, raw: raw, file: file, world: world}
	result.collectPals()
	result.collectStorage()
	return result, nil
}

func levelSavePath(path string) (string, error) {
	path = strings.Trim(strings.TrimSpace(path), `"`)
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Base(path), "Level.sav") {
		return "", errors.New("Level.sav의 전체 경로를 입력하세요")
	}
	return filepath.Clean(path), nil
}

type storagePlace struct {
	kind  string
	name  string
	guild gvas.GUID
}

func (w *worldFile) collectPals() {
	w.entries = make(map[string]*palsave.CharEntry)
	w.palViews = make([]palView, 0)
	w.players = make(map[string]*playerArchive)
	places := make(map[gvas.GUID]storagePlace)
	owners := make(map[gvas.GUID]string)
	playerDir := filepath.Join(filepath.Dir(w.path), "Players")
	for _, player := range w.world.Players() {
		uid := player.PlayerUID
		archive := &playerArchive{entry: player}
		w.players[uid.String()] = archive
		owners[uid] = player.Pal.Nickname()
		filename := strings.ReplaceAll(uid.String(), "-", "") + ".sav"
		data, err := os.ReadFile(filepath.Join(playerDir, filename))
		if err != nil {
			continue
		}
		file, format, raw, err := unpackArchive(data)
		if err != nil {
			continue
		}
		save, err := palsave.NewPlayerSave(file)
		if err != nil {
			continue
		}
		archive.save, archive.filename, archive.format, archive.raw = save, filename, format, raw
		archive.digest = fmt.Sprintf("%x", sha256.Sum256(data))
		if id, ok := save.PalStorageContainer(); ok && !id.IsZero() {
			places[id] = storagePlace{kind: "box"}
		}
		if id, ok := save.PartyContainer(); ok && !id.IsZero() {
			places[id] = storagePlace{kind: "party"}
		}
	}
	for _, camp := range w.world.BaseCamps() {
		if !camp.ContainerID.IsZero() {
			places[camp.ContainerID] = storagePlace{kind: "base", name: camp.Name, guild: camp.GuildID}
		}
	}
	for _, entry := range w.world.Chars() {
		pal := entry.Pal
		if pal.IsPlayer() || pal.Species() == "" || entry.InstanceID.IsZero() {
			continue
		}
		owner, hasOwner := pal.OwnerPlayerUID()
		container, _ := pal.ContainerID()
		place := places[container]
		if (!hasOwner || owner.IsZero()) && place.kind == "" {
			continue
		}
		ownerName := owners[owner]
		if ownerName == "" && !owner.IsZero() {
			ownerName = owner.String()
		}
		if place.kind == "" {
			place.kind = "unknown"
		}
		name, ok := paldata.PalName(pal.Species())
		if !ok {
			name = pal.Species()
		}
		view := palView{ID: entry.InstanceID.String(), Species: pal.Species(), Name: name, Nickname: pal.Nickname(), Owner: ownerName, Location: place.kind, Base: place.name, Level: pal.Level(), Stars: pal.Rank() - 1, Passives: append([]string{}, pal.Passives()...)}
		view.Icon = palIcon(view.Species)
		_, view.KnownSpecies = paldata.LookupPal(view.Species)
		if !owner.IsZero() {
			view.OwnerID = owner.String()
		}
		if !place.guild.IsZero() {
			view.GuildID = place.guild.String()
		}
		for i, field := range talentFields {
			view.IVs[i] = pal.Talent(field)
		}
		for i, field := range soulFields {
			view.Souls[i] = pal.RankBonus(field)
		}
		view.Skills = append([]string{}, pal.EquipWaza()...)
		view.Work = make(map[string]int)
		view.BaseWork, _ = paldata.BaseWorkSuitability(view.Species)
		for id, rank := range pal.WorkSuitabilityBonuses() {
			view.Work[paldata.TrimWorkSuitabilityPrefix(id)] = rank
		}
		view.Gender, view.Alpha = pal.Gender(), pal.IsBoss()
		view.Awakened, view.Friendship = pal.IsAwakened(), pal.Friendship()
		w.entries[view.ID] = entry
		w.palViews = append(w.palViews, view)
	}
	sort.Slice(w.palViews, func(i, j int) bool {
		a, b := w.palViews[i], w.palViews[j]
		if a.Name == b.Name {
			return a.Level > b.Level
		}
		return a.Name < b.Name
	})
}

func (w *worldFile) view() map[string]any {
	return map[string]any{"path": w.path, "name": worldName(w.path), "digest": w.digest, "format": w.format.String(), "pals": w.palViews, "players": w.playerViews(), "storage": w.storageViews()}
}

type palPatch struct {
	Level      *int           `json:"level,omitempty"`
	Stars      *int           `json:"stars,omitempty"`
	IVs        []int          `json:"ivs,omitempty"`
	Passives   *[]string      `json:"passives,omitempty"`
	Skills     *[]string      `json:"skills,omitempty"`
	Souls      []int          `json:"souls,omitempty"`
	Work       map[string]int `json:"work,omitempty"`
	Gender     *string        `json:"gender,omitempty"`
	Alpha      *bool          `json:"alpha,omitempty"`
	Awakened   *bool          `json:"awakened,omitempty"`
	Friendship *int           `json:"friendship,omitempty"`
}

type exportRequest struct {
	Path    string              `json:"path"`
	Digest  string              `json:"digest"`
	Changes map[string]palPatch `json:"changes"`
	Actions []editAction        `json:"actions"`
}

type preparedSave struct {
	path, digest string
	data         []byte
}

type preparedWorld struct {
	level        preparedSave
	levelChanged bool
	players      []preparedSave
}

func exportWorld(request exportRequest) ([]byte, error) {
	prepared, err := prepareWorld(request)
	if err != nil {
		return nil, err
	}
	if len(prepared.players) != 0 {
		return prepared.bundle()
	}
	return prepared.level.data, nil
}

func prepareWorld(request exportRequest) (*preparedWorld, error) {
	if len(request.Changes) == 0 && len(request.Actions) == 0 {
		return nil, errors.New("저장할 변경 사항이 없습니다")
	}
	world, err := openWorld(request.Path)
	if err != nil {
		return nil, err
	}
	if world.digest != request.Digest {
		return nil, errors.New("세이브가 열린 뒤에 변경되었습니다. 월드를 다시 열어 주세요")
	}
	baseline, err := world.encode()
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(baseline, world.raw) {
		return nil, errors.New("원본을 다시 인코딩한 결과가 일치하지 않아 이 세이브를 내보낼 수 없습니다")
	}
	for id, patch := range request.Changes {
		entry, ok := world.entries[id]
		if !ok {
			return nil, fmt.Errorf("편집할 팰을 찾을 수 없습니다: %s", id)
		}
		if err := patch.apply(entry.Pal); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Pal.Species(), err)
		}
	}
	for _, action := range request.Actions {
		if err := world.applyAction(action); err != nil {
			return nil, err
		}
	}
	raw, err := world.encode()
	if err != nil {
		return nil, err
	}
	players, err := world.preparePlayerSaves()
	if err != nil {
		return nil, err
	}
	levelChanged := !bytes.Equal(baseline, raw)
	if !levelChanged && len(players) == 0 {
		return nil, errors.New("원본과 동일합니다. 바뀐 값을 확인해 주세요")
	}
	packed, err := compressVerified(raw, world.format)
	if err != nil {
		return nil, err
	}
	return &preparedWorld{level: preparedSave{path: world.path, digest: world.digest, data: packed}, levelChanged: levelChanged, players: players}, nil
}

func (w *worldFile) encode() ([]byte, error) {
	if err := w.world.Flush(); err != nil {
		return nil, err
	}
	return gvas.Encode(w.file)
}

func (edit palPatch) apply(pal *palsave.Pal) error {
	if edit.Level != nil && *edit.Level != pal.Level() {
		exp, ok := palsave.TotalPalExpForLevel(*edit.Level)
		if !ok {
			return fmt.Errorf("레벨은 1~%d 사이여야 합니다", palsave.MaxPalLevel)
		}
		if err := pal.SetLevelWithExp(*edit.Level, exp); err != nil {
			return err
		}
	}
	if edit.Stars != nil && *edit.Stars != pal.Rank()-1 {
		if *edit.Stars < 0 || *edit.Stars >= palsave.MaxRank {
			return fmt.Errorf("응축은 0~%d성 사이여야 합니다", palsave.MaxRank-1)
		}
		if err := pal.SetRank(*edit.Stars + 1); err != nil {
			return err
		}
	}
	if edit.IVs != nil {
		if len(edit.IVs) != len(talentFields) {
			return errors.New("개체값은 체력, 공격, 방어, 근접 네 항목이 필요합니다")
		}
		for i, field := range talentFields {
			if value := edit.IVs[i]; value != pal.Talent(field) {
				if err := pal.SetTalent(field, value); err != nil {
					return err
				}
			}
		}
	}
	if edit.Passives != nil && !slices.Equal(*edit.Passives, pal.Passives()) {
		ids := *edit.Passives
		if len(ids) > 4 {
			return errors.New("패시브는 최대 4개까지 선택할 수 있습니다")
		}
		seen := make(map[string]bool, len(ids))
		for _, id := range ids {
			if seen[id] {
				return fmt.Errorf("패시브가 중복됩니다: %s", id)
			}
			if _, ok := paldata.LookupPassive(id); !ok && !slices.Contains(pal.Passives(), id) {
				return fmt.Errorf("알 수 없는 패시브입니다: %s", id)
			}
			seen[id] = true
		}
		if err := pal.SetPassives(ids); err != nil {
			return err
		}
	}
	return edit.applyAdvanced(pal)
}
