/*
 * KF2 Admin - Configuration Tests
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
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// 创建临时配置文件
	configContent := `
server:
  port: 9090
  read_timeout: 60
  write_timeout: 60
  idle_timeout: 120

database:
  path: "test.db"

kf2:
  install_path: "/test/path"
  maps_path: "/test/maps"
  config_path: "/test/config.ini"
  executable: "test.exe"
  default_port: 8888
  default_map: "KF-TestMap"
  default_mode: "TestMode"
  default_length: "Short"
  default_difficulty: "Hard"
  max_players: 12
  max_monsters: 50

auth:
  username: "testuser"
  password: "testpass"
`

	tmpfile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// 测试加载配置
	config, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// 验证配置值
	if config.Server.Port != 9090 {
		t.Errorf("Expected server port 9090, got %d", config.Server.Port)
	}

	if config.Database.Path != "test.db" {
		t.Errorf("Expected database path 'test.db', got '%s'", config.Database.Path)
	}

	if config.KF2.InstallPath != "/test/path" {
		t.Errorf("Expected KF2 install path '/test/path', got '%s'", config.KF2.InstallPath)
	}

	if config.Auth.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", config.Auth.Username)
	}
}

func TestDefaultValues(t *testing.T) {
	// 创建最小配置文件
	configContent := `
server:
  port: 0
database:
  path: ""
kf2:
  install_path: ""
auth:
  username: ""
`

	tmpfile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// 测试加载配置
	config, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// 验证默认值
	if config.Server.Port != 8080 {
		t.Errorf("Expected default server port 8080, got %d", config.Server.Port)
	}

	if config.Database.Path != "kf2-admin.db" {
		t.Errorf("Expected default database path 'kf2-admin.db', got '%s'", config.Database.Path)
	}

	if config.KF2.InstallPath != "/opt/steam/kf2" {
		t.Errorf("Expected default KF2 install path '/opt/steam/kf2', got '%s'", config.KF2.InstallPath)
	}

	if config.Auth.Username != "admin" {
		t.Errorf("Expected default username 'admin', got '%s'", config.Auth.Username)
	}
}
