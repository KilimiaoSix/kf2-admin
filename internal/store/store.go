/*
 * KF2 Admin - Data Storage Layer
 *
 * Copyright (C) 2024 kilimiao
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// Store 存储层接口
type Store struct {
	db *sql.DB
}

// New 创建新的存储实例
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// Preset 预设配置
type Preset struct {
	ID        int64          `json:"id"`
	Name      string         `json:"name"`
	Params    map[string]any `json:"params"`
	CreatedAt time.Time      `json:"created_at"`
}

// Task 任务
type Task struct {
	ID        int64          `json:"id"`
	Type      string         `json:"type"`
	Args      map[string]any `json:"args"`
	Status    string         `json:"status"`
	Error     *string        `json:"error,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// Audit 审计日志
type Audit struct {
	ID     int64     `json:"id"`
	Actor  string    `json:"actor"`
	Action string    `json:"action"`
	Detail *string   `json:"detail,omitempty"`
	TS     time.Time `json:"ts"`
}

// Map 地图信息
type Map struct {
	Name       string     `json:"name"`
	IsOfficial bool       `json:"is_official"`
	InCycle    bool       `json:"in_cycle"`
	FileSize   *int64     `json:"file_size,omitempty"`
	MTime      *time.Time `json:"mtime,omitempty"`
	WorkshopID *string    `json:"workshop_id,omitempty"`
}

// CreatePreset 创建预设
func (s *Store) CreatePreset(name string, params map[string]any) error {
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("failed to marshal params: %w", err)
	}

	_, err = s.db.Exec("INSERT INTO presets (name, params_json) VALUES (?, ?)", name, string(paramsJSON))
	if err != nil {
		return fmt.Errorf("failed to create preset: %w", err)
	}

	return nil
}

// GetPreset 获取预设
func (s *Store) GetPreset(name string) (*Preset, error) {
	var preset Preset
	var paramsJSON string

	err := s.db.QueryRow("SELECT id, name, params_json, created_at FROM presets WHERE name = ?", name).
		Scan(&preset.ID, &preset.Name, &paramsJSON, &preset.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get preset: %w", err)
	}

	if err := json.Unmarshal([]byte(paramsJSON), &preset.Params); err != nil {
		return nil, fmt.Errorf("failed to unmarshal params: %w", err)
	}

	return &preset, nil
}

// ListPresets 列出所有预设
func (s *Store) ListPresets() ([]*Preset, error) {
	rows, err := s.db.Query("SELECT id, name, params_json, created_at FROM presets ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("failed to query presets: %w", err)
	}
	defer rows.Close()

	var presets []*Preset
	for rows.Next() {
		var preset Preset
		var paramsJSON string

		if err := rows.Scan(&preset.ID, &preset.Name, &paramsJSON, &preset.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan preset: %w", err)
		}

		if err := json.Unmarshal([]byte(paramsJSON), &preset.Params); err != nil {
			return nil, fmt.Errorf("failed to unmarshal params: %w", err)
		}

		presets = append(presets, &preset)
	}

	return presets, nil
}

// CreateTask 创建任务
func (s *Store) CreateTask(taskType string, args map[string]any) (*Task, error) {
	argsJSON, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal args: %w", err)
	}

	result, err := s.db.Exec("INSERT INTO tasks (type, args_json) VALUES (?, ?)", taskType, string(argsJSON))
	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return &Task{
		ID:        id,
		Type:      taskType,
		Args:      args,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

// UpdateTaskStatus 更新任务状态
func (s *Store) UpdateTaskStatus(id int64, status string, errMsg *string) error {
	_, err := s.db.Exec("UPDATE tasks SET status = ?, error = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		status, errMsg, id)
	if err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}
	return nil
}

// CreateAudit 创建审计日志
func (s *Store) CreateAudit(actor, action string, detail *string) error {
	_, err := s.db.Exec("INSERT INTO audit (actor, action, detail) VALUES (?, ?, ?)", actor, action, detail)
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}
	return nil
}

// UpsertMap 插入或更新地图信息
func (s *Store) UpsertMap(m *Map) error {
	_, err := s.db.Exec(`
		INSERT INTO maps (name, is_official, in_cycle, file_size, mtime, workshop_id) 
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			is_official = excluded.is_official,
			in_cycle = excluded.in_cycle,
			file_size = excluded.file_size,
			mtime = excluded.mtime,
			workshop_id = excluded.workshop_id
	`, m.Name, m.IsOfficial, m.InCycle, m.FileSize, m.MTime, m.WorkshopID)

	if err != nil {
		return fmt.Errorf("failed to upsert map: %w", err)
	}
	return nil
}

// GetMapsInCycle 获取在循环中的地图
func (s *Store) GetMapsInCycle() ([]*Map, error) {
	rows, err := s.db.Query("SELECT name, is_official, in_cycle, file_size, mtime, workshop_id FROM maps WHERE in_cycle = 1 ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("failed to query maps in cycle: %w", err)
	}
	defer rows.Close()

	var maps []*Map
	for rows.Next() {
		var m Map
		if err := rows.Scan(&m.Name, &m.IsOfficial, &m.InCycle, &m.FileSize, &m.MTime, &m.WorkshopID); err != nil {
			return nil, fmt.Errorf("failed to scan map: %w", err)
		}
		maps = append(maps, &m)
	}

	return maps, nil
}
