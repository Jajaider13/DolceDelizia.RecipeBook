package costing

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

const configKVKey = "costos_config"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetConfig(ctx context.Context) (Config, error) {
	const query = `SELECT valor, updated_at FROM app_kv WHERE clave = ?1`
	var raw, updatedAt string
	err := r.db.QueryRowContext(ctx, query, configKVKey).Scan(&raw, &updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DefaultZeroConfig(), nil
		}
		return Config{}, fmt.Errorf("leyendo configuración de costos: %w", err)
	}

	cfg := DefaultZeroConfig()
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return Config{}, fmt.Errorf("deserializando configuración de costos: %w", err)
	}
	if cfg.Moneda == "" {
		cfg.Moneda = "COP"
	}
	if cfg.ModoServicios == "" {
		cfg.ModoServicios = ModoServiciosPorcentaje
	}
	if cfg.UpdatedAt == "" {
		cfg.UpdatedAt = updatedAt
	}
	return cfg, nil
}

func (r *Repository) SaveConfig(ctx context.Context, cfg Config) (Config, error) {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return Config{}, fmt.Errorf("serializando configuración de costos: %w", err)
	}

	const query = `
		INSERT INTO app_kv (clave, valor, updated_at)
		VALUES (?1, ?2, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
		ON CONFLICT(clave) DO UPDATE SET
			valor = excluded.valor,
			updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		RETURNING updated_at`

	var updatedAt string
	if err := r.db.QueryRowContext(ctx, query, configKVKey, string(raw)).Scan(&updatedAt); err != nil {
		return Config{}, fmt.Errorf("guardando configuración de costos: %w", err)
	}
	cfg.UpdatedAt = updatedAt
	return cfg, nil
}
