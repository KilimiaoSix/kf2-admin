/*
 * KF2 Admin - Configuration Management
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

package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	KF2      KF2Config      `yaml:"kf2"`
	Auth     AuthConfig     `yaml:"auth"`
}

// ServerConfig HTTP 服务器配置
type ServerConfig struct {
	Port         int `yaml:"port"`
	ReadTimeout  int `yaml:"read_timeout"`
	WriteTimeout int `yaml:"write_timeout"`
	IdleTimeout  int `yaml:"idle_timeout"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Path string `yaml:"path"`
}

// KF2Config KF2 服务器配置
type KF2Config struct {
	InstallPath       string `yaml:"install_path"`
	MapsPath          string `yaml:"maps_path"`
	ConfigPath        string `yaml:"config_path"`
	Executable        string `yaml:"executable"`
	DefaultPort       int    `yaml:"default_port"`
	DefaultMap        string `yaml:"default_map"`
	DefaultMode       string `yaml:"default_mode"`
	DefaultLength     string `yaml:"default_length"`
	DefaultDifficulty string `yaml:"default_difficulty"`
	MaxPlayers        int    `yaml:"max_players"`
	MaxMonsters       int    `yaml:"max_monsters"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// Load 从文件加载配置
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// 设置默认值
	setDefaults(&config)

	return &config, nil
}

// setDefaults 设置默认配置值
func setDefaults(config *Config) {
	if config.Server.Port == 0 {
		config.Server.Port = 8080
	}
	if config.Server.ReadTimeout == 0 {
		config.Server.ReadTimeout = 30
	}
	if config.Server.WriteTimeout == 0 {
		config.Server.WriteTimeout = 30
	}
	if config.Server.IdleTimeout == 0 {
		config.Server.IdleTimeout = 60
	}

	if config.Database.Path == "" {
		config.Database.Path = "kf2-admin.db"
	}

	if config.KF2.InstallPath == "" {
		config.KF2.InstallPath = "/opt/steam/kf2"
	}
	if config.KF2.MapsPath == "" {
		config.KF2.MapsPath = "/opt/steam/kf2/KFGame/BrewedPC/Maps"
	}
	if config.KF2.ConfigPath == "" {
		config.KF2.ConfigPath = "/opt/steam/kf2/KFGame/Config/PCServer-KFGame.ini"
	}
	if config.KF2.Executable == "" {
		config.KF2.Executable = "Binaries/Win64/KFServer.exe"
	}
	if config.KF2.DefaultPort == 0 {
		config.KF2.DefaultPort = 7777
	}
	if config.KF2.DefaultMap == "" {
		config.KF2.DefaultMap = "KF-BioticsLab"
	}
	if config.KF2.DefaultMode == "" {
		config.KF2.DefaultMode = "Survival"
	}
	if config.KF2.DefaultLength == "" {
		config.KF2.DefaultLength = "Long"
	}
	if config.KF2.DefaultDifficulty == "" {
		config.KF2.DefaultDifficulty = "Normal"
	}
	if config.KF2.MaxPlayers == 0 {
		config.KF2.MaxPlayers = 6
	}
	if config.KF2.MaxMonsters == 0 {
		config.KF2.MaxMonsters = 32
	}

	if config.Auth.Username == "" {
		config.Auth.Username = "admin"
	}
	if config.Auth.Password == "" {
		config.Auth.Password = "admin123"
	}
}
