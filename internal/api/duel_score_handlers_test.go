package api

import (
	"strings"
	"testing"
)

func TestDuelStateNormalize(t *testing.T) {
	d := duelState{
		Players: [2]duelPlayer{
			{Name: "  " + strings.Repeat("я", duelNameMax+5) + "  ", Flag: " KZ ", Score: -3},
			{Name: "Zolotoy", Flag: "россия", Score: 500},
		},
		Swapped: true,
	}
	d.normalize()
	if got := len([]rune(d.Players[0].Name)); got != duelNameMax {
		t.Errorf("ник не обрезан: %d", got)
	}
	if d.Players[0].Flag != "kz" || d.Players[0].Score != 0 {
		t.Errorf("игрок 1: %+v", d.Players[0])
	}
	if d.Players[1].Flag != "" || d.Players[1].Score != duelScoreMax {
		t.Errorf("игрок 2: %+v", d.Players[1])
	}
	if !d.Swapped {
		t.Error("стороны не должны сбрасываться")
	}
	if d.Layout != "side" || d.Fit.W != duelGameW || d.Fit.H != duelGameH || d.Fit.Scale != 1 {
		t.Errorf("значения по умолчанию: %+v %+v", d.Layout, d.Fit)
	}
	b := duelState{Layout: "below", Fit: duelFit{W: 5000, Scale: 0.1, Top: 90}}
	b.normalize()
	if b.Layout != "below" || b.Fit.W != 1000 || b.Fit.Scale != 0.5 || b.Fit.Top != 90 {
		t.Errorf("подгонка: %+v %+v", b.Layout, b.Fit)
	}
}
