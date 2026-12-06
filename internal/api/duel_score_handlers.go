package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	duelNameMax  = 24
	duelScoreMax = 99
)

// Код флага - двухбуквенный ISO (kz, ru) или пусто; картинка флага лежит на фронте.
var duelFlagRe = regexp.MustCompile(`^[a-z]{2}$`)

type duelPlayer struct {
	Name  string `json:"name"`
	Flag  string `json:"flag"`
	Score int    `json:"score"`
}

// duelFit - подгонка табло под игровое: размер игрового табло на кадре 1920×1080, отступ сверху и масштаб.
type duelFit struct {
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Top   float64 `json:"top"`
	Scale float64 `json:"scale"`
}

// duelState: счёт хранится у игрока, а не у стороны; swapped только меняет, кто слева.
type duelState struct {
	Players [2]duelPlayer `json:"players"`
	Swapped bool          `json:"swapped"`
	// side - ленты по бокам игрового табло, below - лента под ним.
	Layout string  `json:"layout"`
	Fit    duelFit `json:"fit"`
}

// Игровое табло PUBG Mobile на кадре 1920×1080 - по скриншотам эфира.
const (
	duelGameW = 417
	duelGameH = 58
)

// clampOr возвращает def для нуля (поле не прислали), иначе значение в пределах [lo, hi].
func clampOr(v, def, lo, hi float64) float64 {
	if v == 0 {
		return def
	}
	return max(lo, min(hi, v))
}

func (d *duelState) normalize() {
	for i := range d.Players {
		p := &d.Players[i]
		p.Name = strings.TrimSpace(p.Name)
		if utf8.RuneCountInString(p.Name) > duelNameMax {
			p.Name = string([]rune(p.Name)[:duelNameMax])
		}
		p.Flag = strings.ToLower(strings.TrimSpace(p.Flag))
		if !duelFlagRe.MatchString(p.Flag) {
			p.Flag = ""
		}
		p.Score = max(0, min(duelScoreMax, p.Score))
	}
	if d.Layout != "below" {
		d.Layout = "side"
	}
	d.Fit.W = clampOr(d.Fit.W, duelGameW, 200, 1000)
	d.Fit.H = clampOr(d.Fit.H, duelGameH, 30, 150)
	d.Fit.Top = max(-100, min(400, d.Fit.Top))
	d.Fit.Scale = clampOr(d.Fit.Scale, 1, 0.5, 2)
}

func (s *Server) duelEnvelope(data []byte) []byte {
	b, _ := json.Marshal(map[string]any{"type": "duel", "duel": json.RawMessage(data)})
	return b
}

func (s *Server) handleGetDuel(w http.ResponseWriter, r *http.Request) {
	data, err := s.Store.GetDuelScore(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRaw(w, http.StatusOK, data)
}

// handlePutDuel сохраняет табло целиком и сразу рассылает его открытым оверлеям.
func (s *Server) handlePutDuel(w http.ResponseWriter, r *http.Request) {
	var d duelState
	if err := readJSON(r, &d); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	d.normalize()
	data, _ := json.Marshal(d)
	if err := s.Store.SetDuelScore(r.Context(), data); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.Hub.Broadcast(s.duelEnvelope(data))
	writeRaw(w, http.StatusOK, data)
}
