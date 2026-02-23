package pgrepo

import (
	"context"
	"fmt"

	"ChatGo/internal/entities"
	"ChatGo/pkg/client/postgresql"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
)

type repositoryPG struct {
	client postgresql.Client
	logg   *zap.SugaredLogger
}

func New(conn postgresql.Client, logger *zap.SugaredLogger) *repositoryPG {
	return &repositoryPG{
		client: conn,
		logg:   logger,
	}
}

// GetHistoryMessages returns the last 10 messages from the DB
func (pg *repositoryPG) GetHistoryMessages(ctx context.Context) ([]entities.Message, error) {
	q := `SELECT author, body FROM (
    		SELECT * FROM message
    		ORDER BY id DESC
        	LIMIT 10
    	  ) lastTen
		  ORDER BY id ASC`

	rows, err := pg.client.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("unable to query 10 messages: %w", err)
	}
	defer rows.Close()

	var msgs []entities.Message
	for rows.Next() {
		msg := entities.Message{}
		rows.Scan(&msg.UserName, &msg.Body)
		if err != nil {
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		msgs = append(msgs, msg)
	}

	return msgs, nil
}

// AddMessage adds a message to the DB
func (pg *repositoryPG) AddMessage(ctx context.Context, msg *entities.Message) error {
	q := `INSERT INTO message (author, body) 
		  VALUES ($1, $2) 
		  RETURNING id`
	if err := pg.client.QueryRow(ctx, q, msg.UserName, msg.Body).Scan(&msg.Id); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			newErr := fmt.Errorf("SQL Error: %s, Detail: %s, Where: %s, Code: %s, SQLState: %s", pgErr.Message, pgErr.Detail, pgErr.Where, pgErr.Code, pgErr.SQLState())
			pg.logg.Info(newErr)
			return newErr
		}
		return err
	}
	return nil
}
