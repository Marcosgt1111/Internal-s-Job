// Package seed cria dados fictícios de desenvolvimento. Pode rodar mais de uma vez.
package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

type department struct {
	name  string
	teams []string
}

type position struct {
	title       string
	level       store.PositionLevel
	salaryCents int64
}

type person struct {
	name, slug, team, title string
	level                   store.PositionLevel
	hired                   time.Time // zero: calculada para cair no prazo de dueInDays
	study, specialization   string
	scores                  []int16 // um por ciclo, do mais recente ao mais antigo; vazia: sem feedback
	dueInDays               int
}

type promotion struct {
	slug     string
	from, to positionKey
	date     time.Time
	reason   string
}

var departments = []department{
	{"Engenharia", []string{"Plataforma", "Dados", "Mobile"}},
	{"Operações", []string{"Suporte", "Financeiro", "Pessoas"}},
	{"Comercial", []string{"Vendas", "Contas"}},
	{"Produto", []string{"Design", "Pesquisa"}},
}

const (
	junior     = store.PositionLevelJunior
	pleno      = store.PositionLevelPleno
	senior     = store.PositionLevelSenior
	specialist = store.PositionLevelSpecialist
)

var positions = []position{
	{"Desenvolvedor", junior, 520000},
	{"Desenvolvedor", pleno, 980000},
	{"Desenvolvedor", senior, 1540000},
	{"Desenvolvedor", specialist, 2100000},
	{"Analista de Dados", pleno, 920000},
	{"Engenheiro de Dados", specialist, 2050000},
	{"Designer", senior, 1380000},
	{"Executivo de Contas", pleno, 860000},
	{"Analista de Suporte", junior, 420000},
}

var people = []person{
	{"Helena Prado", "helena", "Plataforma", "Desenvolvedor", senior, day(2019, 7, 8),
		"Arquitetura de software", "Sistemas distribuídos", []int16{5}, 96},
	{"Ana Ribeiro", "ana", "Plataforma", "Desenvolvedor", pleno, day(2023, 3, 6),
		"Engenharia de software", "Sistemas distribuídos", []int16{5, 4, 5}, 18},
	{"Diego Alves", "diego", "Plataforma", "Desenvolvedor", junior, time.Time{},
		"Ciência da computação", "Back-end", nil, 5},
	{"Bruno Costa", "bruno", "Dados", "Analista de Dados", pleno, day(2022, 10, 3),
		"Estatística", "Análise de dados", []int16{4, 3}, -14},
	{"Igor Tavares", "igor", "Dados", "Engenheiro de Dados", specialist, day(2018, 9, 10),
		"Engenharia de dados", "Pipelines de dados", []int16{5}, 121},
	{"Carla Mendes", "carla", "Design", "Designer", senior, day(2021, 1, 11),
		"Design de interação", "Design de produto", []int16{4}, -6},
	{"Elisa Rocha", "elisa", "Contas", "Executivo de Contas", pleno, day(2023, 11, 6),
		"Administração", "Gestão de contas", []int16{4}, 12},
	{"Felipe Nunes", "felipe", "Suporte", "Analista de Suporte", junior, day(2024, 2, 5),
		"Redes de computadores", "Atendimento técnico", []int16{5, 5}, 74},
}

// promotions mostra uma mudança de nível e uma de cargo.
var promotions = []promotion{
	{"ana", positionKey{"Desenvolvedor", junior}, positionKey{"Desenvolvedor", pleno}, day(2025, 1, 6),
		"Autonomia técnica comprovada nos últimos ciclos."},
	{"bruno", positionKey{"Analista de Suporte", junior}, positionKey{"Analista de Dados", pleno}, day(2024, 10, 7),
		"Migrou para a área de dados depois de automatizar os relatórios do suporte."},
}

// leaders define o líder de cada time. Times sem líder são avaliados pelo admin.
var leaders = map[string]string{
	"Plataforma": "helena",
	"Dados":      "igor",
}

// adminEmail é um administrador sem cadastro de colaborador: avalia quem não tem líder.
const (
	adminEmail = "admin@empresa.example"
	adminName  = "Marina Lopes"
)

type positionKey struct {
	title string
	level store.PositionLevel
}

// Run grava os dados fictícios em uma única transação e devolve quantas pessoas existem.
func Run(ctx context.Context, pool *pgxpool.Pool, today time.Time) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := store.New(tx)

	teams := map[string]int64{}
	for _, d := range departments {
		departmentID, err := q.UpsertDepartment(ctx, d.name)
		if err != nil {
			return 0, fmt.Errorf("departamento %s: %w", d.name, err)
		}
		for _, name := range d.teams {
			id, err := q.UpsertTeam(ctx, store.UpsertTeamParams{DepartmentID: departmentID, Name: name})
			if err != nil {
				return 0, fmt.Errorf("time %s: %w", name, err)
			}
			teams[name] = id
		}
	}

	positionIDs := map[positionKey]int64{}
	for _, p := range positions {
		id, err := q.UpsertPosition(ctx, store.UpsertPositionParams{
			Title: p.title, Level: p.level, BaseSalaryCents: p.salaryCents,
		})
		if err != nil {
			return 0, fmt.Errorf("cargo %s: %w", p.title, err)
		}
		positionIDs[positionKey{p.title, p.level}] = id
	}

	adminID, err := q.UpsertUser(ctx, store.UpsertUserParams{
		Email: adminEmail, Role: store.UserRoleAdmin, Name: adminName,
	})
	if err != nil {
		return 0, fmt.Errorf("admin: %w", err)
	}

	employees := map[string]int64{}
	users := map[string]int64{}
	for _, p := range people {
		userID, err := q.UpsertUser(ctx, store.UpsertUserParams{
			Email: p.slug + "@empresa.example", Role: store.UserRoleEmployee,
		})
		if err != nil {
			return 0, fmt.Errorf("usuário %s: %w", p.slug, err)
		}
		users[p.slug] = userID
		hired := p.hired
		if hired.IsZero() {
			hired = lastCycleStart(today, p.dueInDays)
		}
		id, err := q.UpsertEmployee(ctx, store.UpsertEmployeeParams{
			UserID:         userID,
			TeamID:         pgtype.Int8{Int64: teams[p.team], Valid: true},
			PositionID:     positionIDs[positionKey{p.title, p.level}],
			FullName:       p.name,
			HireDate:       pgDate(hired),
			StudyArea:      p.study,
			Specialization: p.specialization,
		})
		if err != nil {
			return 0, fmt.Errorf("colaborador %s: %w", p.name, err)
		}
		employees[p.slug] = id
	}

	for team, slug := range leaders {
		leader := pgtype.Int8{Int64: employees[slug], Valid: true}
		if err := q.SetTeamLeader(ctx, store.SetTeamLeaderParams{ID: teams[team], LeaderID: leader}); err != nil {
			return 0, fmt.Errorf("líder do time %s: %w", team, err)
		}
	}

	for _, p := range people {
		employeeID := employees[p.slug]
		count, err := q.CountEmployeeReviews(ctx, employeeID)
		if err != nil {
			return 0, err
		}
		if count > 0 {
			continue
		}
		// O líder do time avalia; quem lidera o próprio time, ou está num time sem líder,
		// é avaliado pelo admin.
		reviewer := adminID
		if leader, ok := leaders[p.team]; ok && leader != p.slug {
			reviewer = users[leader]
		}
		date := lastCycleStart(today, p.dueInDays)
		for _, score := range p.scores {
			err := q.CreatePastReview(ctx, store.CreatePastReviewParams{
				EmployeeID:     employeeID,
				ReviewerUserID: reviewer,
				ReviewDate:     pgDate(date),
				Score:          score,
				Deliveries:     "Entregas do ciclo registradas para demonstração.",
				Strengths:      "Autonomia e colaboração com o time.",
				Improvements:   "Comunicação com outras áreas.",
			})
			if err != nil {
				return 0, fmt.Errorf("feedback de %s: %w", p.name, err)
			}
			date = reviews.AddMonths(date, -reviews.IntervalMonths)
		}
	}

	for _, p := range promotions {
		err := q.CreatePromotionIfMissing(ctx, store.CreatePromotionIfMissingParams{
			EmployeeID:       employees[p.slug],
			OldPositionID:    positionIDs[p.from],
			NewPositionID:    positionIDs[p.to],
			EffectiveDate:    pgDate(p.date),
			Justification:    p.reason,
			PromotedByUserID: adminID,
		})
		if err != nil {
			return 0, fmt.Errorf("promoção de %s: %w", p.slug, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(people), nil
}

// lastCycleStart devolve a data que faz o próximo feedback vencer em dueInDays.
func lastCycleStart(today time.Time, dueInDays int) time.Time {
	return reviews.AddMonths(today.AddDate(0, 0, dueInDays), -reviews.IntervalMonths)
}

func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

func pgDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}
