package mysql

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/go-sql-driver/mysql"
	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ repo.Agent = (*agentRepo)(nil)

type agentRepo struct {
	db  *sql.DB
	log *slog.Logger
}

func NewAgentRepo(
	db *sql.DB,
	log *slog.Logger,
) repo.Agent {
	return &agentRepo{
		db:  db,
		log: log,
	}
}

type repoAgentScanner interface {
	Scan(dest ...any) error
}

func (r *agentRepo) FindByID(ctx context.Context, agentID vo.AgentID) (*entity.Agent, error) {
	const query = `
		SELECT
			id
		FROM agents
		WHERE id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, agentID.String())

	agent, err := scanRepoAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find agent",
			slog.String("agent_id", agentID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return agent, nil
}

func (r *agentRepo) Save(ctx context.Context, agent *entity.Agent) error {
	const query = `
		INSERT INTO agents (
			id
		)
		VALUES (?)
	`

	if _, err := executor(ctx, r.db).ExecContext(ctx, query,
		agent.ID().String(),
	); err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil
		}

		r.log.ErrorContext(ctx,
			"failed to insert agent",
			slog.String("agent_id", agent.ID().String()),
			slog.Any("error", err),
		)
		return err
	}

	return nil
}

func (r *agentRepo) Delete(ctx context.Context, agentID vo.AgentID) error {
	const query = `
		DELETE FROM agents
		WHERE id = ?
	`

	if _, err := executor(ctx, r.db).ExecContext(ctx, query,
		agentID.String(),
	); err != nil {
		r.log.ErrorContext(ctx,
			"failed to delete agent",
			slog.String("agent_id", agentID.String()),
			slog.Any("error", err),
		)
		return err
	}

	return nil
}

func scanRepoAgent(scanner repoAgentScanner) (*entity.Agent, error) {
	var (
		idRaw string
	)

	if err := scanner.Scan(
		&idRaw,
	); err != nil {
		return nil, err
	}

	id := vo.NewAgentID(idRaw)

	return entity.ReconstituteAgent(
		id,
	), nil
}
