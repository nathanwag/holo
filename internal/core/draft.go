package core

import (
	"errors"
	"strings"
)

// Draft: o hábito como o jogador escreveu, antes de virar Habit.
type Draft struct {
	Name     string   `json:"name"`
	Effort   int      `json:"effort"`
	Schedule Schedule `json:"schedule"`
	Archived bool     `json:"archived"`
}

// Clean devolve o rascunho normalizado, ou o motivo de ele ser inválido.
func (d Draft) Clean() (Draft, error) {
	d.Name = strings.TrimSpace(d.Name)
	s := d.Schedule
	switch {
	case d.Name == "":
		return d, errors.New("nome vazio")
	case d.Effort != 60 && d.Effort != 120 && d.Effort != 180:
		return d, errors.New("esforço deve ser 60, 120 ou 180")
	case s.Kind != Daily && s.Kind != Days && s.Kind != Weekly:
		return d, errors.New("frequência inválida")
	case s.Kind == Days && len(s.Days) == 0:
		return d, errors.New("escolha pelo menos um dia")
	case s.Kind == Weekly && (s.Times < 1 || s.Times > 7):
		return d, errors.New("vezes por semana entre 1 e 7")
	}
	for _, day := range s.Days {
		if day < 0 || day > 6 {
			return d, errors.New("dia da semana inválido")
		}
	}
	if s.Kind != Days {
		s.Days = nil
	}
	if s.Kind != Weekly {
		s.Times = 0
	}
	d.Schedule = s
	return d, nil
}

// New: o hábito criado no dia.
func (d Draft) New(day Day) Habit {
	return Habit{Name: d.Name, Effort: d.Effort, CreatedDay: day, Versions: []Version{{From: day, Schedule: d.Schedule}}}
}

// Apply: h com o rascunho valendo a partir de day (o passado fica como era).
func (d Draft) Apply(h Habit, day Day) Habit {
	h.Name, h.Effort = d.Name, d.Effort
	h.Versions = Revise(h.Versions, d.Schedule, d.Archived, day)
	return h
}
