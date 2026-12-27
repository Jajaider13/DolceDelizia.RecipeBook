package client

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func isValidDateType(t DateType) bool {
	switch t {
	case DateTipoCumpleanos, DateTipoAniversario, DateTipoOtro:
		return true
	default:
		return false
	}
}

func maxDaysInMonth(mes int) int {
	switch mes {
	case 2:
		return 29
	case 4, 6, 9, 11:
		return 30
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	default:
		return 0
	}
}

func isLeapYear(y int) bool {
	return (y%4 == 0 && y%100 != 0) || (y%400 == 0)
}

// NextOccurrence devuelve la próxima fecha calendario (YYYY-MM-DD en UTC) y los días restantes desde ref.
// Si la fecha es 29 de febrero y el año objetivo no es bisiesto, se mapea al 28 de febrero.
func NextOccurrence(mes, dia int, ref time.Time) (time.Time, int) {
	today := time.Date(ref.Year(), ref.Month(), ref.Day(), 0, 0, 0, 0, time.UTC)

	makeForYear := func(year int) time.Time {
		d := dia
		if mes == 2 && d == 29 && !isLeapYear(year) {
			d = 28
		}
		return time.Date(year, time.Month(mes), d, 0, 0, 0, 0, time.UTC)
	}

	candidate := makeForYear(today.Year())
	if candidate.Before(today) {
		candidate = makeForYear(today.Year() + 1)
	}
	days := int(candidate.Sub(today).Hours() / 24)
	return candidate, days
}

func validateSpecialDates(dates []SpecialDate) ([]SpecialDate, error) {
	out := make([]SpecialDate, 0, len(dates))
	for _, d := range dates {
		d.Etiqueta = strings.TrimSpace(d.Etiqueta)
		if d.Etiqueta == "" {
			return nil, fmt.Errorf("%w: cada fecha especial requiere una etiqueta", ErrInvalidInput)
		}
		if d.Tipo == "" {
			d.Tipo = DateTipoCumpleanos
		}
		if !isValidDateType(d.Tipo) {
			return nil, fmt.Errorf("%w: tipo de fecha inválido '%s'", ErrInvalidInput, d.Tipo)
		}
		maxDay := maxDaysInMonth(d.Mes)
		if maxDay == 0 || d.Dia < 1 || d.Dia > maxDay {
			return nil, fmt.Errorf("%w: fecha inválida (mes %d, día %d)", ErrInvalidInput, d.Mes, d.Dia)
		}
		if d.Anio != nil && (*d.Anio < 1900 || *d.Anio > 2100) {
			return nil, fmt.Errorf("%w: año inválido (%d)", ErrInvalidInput, *d.Anio)
		}
		d.Notas = strings.TrimSpace(d.Notas)
		out = append(out, d)
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*Client, error) {
	in.Nombre = strings.TrimSpace(in.Nombre)
	if in.Nombre == "" {
		return nil, fmt.Errorf("%w: el nombre del cliente es obligatorio", ErrInvalidInput)
	}
	dates, err := validateSpecialDates(in.FechasEspeciales)
	if err != nil {
		return nil, err
	}

	c := Client{
		Nombre:           in.Nombre,
		Telefono:         strings.TrimSpace(in.Telefono),
		Instagram:        strings.TrimSpace(in.Instagram),
		Direccion:        strings.TrimSpace(in.Direccion),
		Alergias:         strings.TrimSpace(in.Alergias),
		Gustos:           strings.TrimSpace(in.Gustos),
		Notas:            strings.TrimSpace(in.Notas),
		FechasEspeciales: dates,
	}
	return s.repo.Create(ctx, c)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*ClientDetail, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, params ListParams) ([]Client, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Update(ctx context.Context, id int64, in UpdateInput) (*Client, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	c := current.Client
	if in.Nombre != nil {
		clean := strings.TrimSpace(*in.Nombre)
		if clean == "" {
			return nil, fmt.Errorf("%w: el nombre del cliente no puede estar vacío", ErrInvalidInput)
		}
		c.Nombre = clean
	}
	if in.Telefono != nil {
		c.Telefono = strings.TrimSpace(*in.Telefono)
	}
	if in.Instagram != nil {
		c.Instagram = strings.TrimSpace(*in.Instagram)
	}
	if in.Direccion != nil {
		c.Direccion = strings.TrimSpace(*in.Direccion)
	}
	if in.Alergias != nil {
		c.Alergias = strings.TrimSpace(*in.Alergias)
	}
	if in.Gustos != nil {
		c.Gustos = strings.TrimSpace(*in.Gustos)
	}
	if in.Notas != nil {
		c.Notas = strings.TrimSpace(*in.Notas)
	}

	replaceDates := false
	if in.FechasEspeciales != nil {
		dates, err := validateSpecialDates(*in.FechasEspeciales)
		if err != nil {
			return nil, err
		}
		c.FechasEspeciales = dates
		replaceDates = true
	}

	return s.repo.Update(ctx, c, replaceDates)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id inválido", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) UpcomingReminders(ctx context.Context, days int, ref time.Time) ([]UpcomingReminder, error) {
	if days <= 0 {
		days = 30
	}
	if days > 365 {
		days = 365
	}
	if ref.IsZero() {
		ref = time.Now()
	}

	rows, err := s.repo.listAllSpecialDatesWithClients(ctx)
	if err != nil {
		return nil, err
	}

	reminders := make([]UpcomingReminder, 0)
	for _, row := range rows {
		nextDate, daysLeft := NextOccurrence(row.Mes, row.Dia, ref)
		if daysLeft < 0 || daysLeft > days {
			continue
		}
		var yearsTurn *int
		if row.Anio != nil && *row.Anio > 0 && nextDate.Year() >= *row.Anio {
			diff := nextDate.Year() - *row.Anio
			yearsTurn = &diff
		}
		reminders = append(reminders, UpcomingReminder{
			FechaID:         row.FechaID,
			ClienteID:       row.ClienteID,
			ClienteNombre:   row.ClienteNombre,
			ClienteTelefono: row.ClienteTelefono,
			ClienteAlergias: row.ClienteAlergias,
			ClienteGustos:   row.ClienteGustos,
			Etiqueta:        row.Etiqueta,
			Tipo:            row.Tipo,
			Mes:             row.Mes,
			Dia:             row.Dia,
			Anio:            row.Anio,
			ProximaFecha:    nextDate.Format("2006-01-02"),
			DiasRestantes:   daysLeft,
			AniosCumple:     yearsTurn,
			Notas:           row.Notas,
		})
	}

	sort.Slice(reminders, func(i, j int) bool {
		if reminders[i].DiasRestantes != reminders[j].DiasRestantes {
			return reminders[i].DiasRestantes < reminders[j].DiasRestantes
		}
		return strings.ToLower(reminders[i].ClienteNombre) < strings.ToLower(reminders[j].ClienteNombre)
	})

	return reminders, nil
}
