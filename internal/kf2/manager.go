/*
 * KF2 Admin - KF2 Server Management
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

package kf2

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// Manager KF2 服务器管理器
type Manager struct {
	config    *Config
	mu        sync.RWMutex
	processes map[int]*Process
}

// Config KF2 配置
type Config struct {
	InstallPath string
	MapsPath    string
	ConfigPath  string
	Executable  string
	DefaultPort int
}

// Process 进程信息
type Process struct {
	PID       int
	Port      int
	StartTime time.Time
	Args      []string
}

// NewManager 创建新的管理器
func NewManager(config *Config) *Manager {
	return &Manager{
		config:    config,
		processes: make(map[int]*Process),
	}
}

// StartServer 启动 KF2 服务器
func (m *Manager) StartServer(params map[string]any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查是否已有服务器运行
	if len(m.processes) > 0 {
		if err := m.stopAllServers(); err != nil {
			return fmt.Errorf("failed to stop existing servers: %w", err)
		}
	}

	// 构建启动参数
	args := m.buildStartArgs(params)

	// 启动进程
	cmd := exec.Command(m.config.Executable, args...)
	cmd.Dir = m.config.InstallPath

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start KF2 server: %w", err)
	}

	// 等待进程启动并获取端口信息
	time.Sleep(2 * time.Second)

	// 查找进程和端口
	pid, port, err := m.findProcessAndPort(cmd.Process.Pid)
	if err != nil {
		cmd.Process.Kill()
		return fmt.Errorf("failed to find process info: %w", err)
	}

	m.processes[pid] = &Process{
		PID:       pid,
		Port:      port,
		StartTime: time.Now(),
		Args:      args,
	}

	return nil
}

// StopServer 停止 KF2 服务器
func (m *Manager) StopServer() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopAllServers()
}

// GetStatus 获取服务器状态
func (m *Manager) GetStatus() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()

	status := map[string]any{
		"running": len(m.processes) > 0,
		"servers": []map[string]any{},
	}

	for pid, proc := range m.processes {
		// 检查进程是否还在运行
		if !m.isProcessRunning(pid) {
			delete(m.processes, pid)
			continue
		}

		status["servers"] = append(status["servers"].([]map[string]any), map[string]any{
			"pid":        pid,
			"port":       proc.Port,
			"start_time": proc.StartTime,
			"args":       proc.Args,
		})
	}

	return status
}

// stopAllServers 停止所有服务器
func (m *Manager) stopAllServers() error {
	for pid := range m.processes {
		if err := m.killProcess(pid); err != nil {
			return err
		}
		delete(m.processes, pid)
	}
	return nil
}

// killProcess 杀死进程
func (m *Manager) killProcess(pid int) error {
	// 先尝试优雅关闭
	process, err := os.FindProcess(pid)
	if err != nil {
		return nil // 进程可能已经不存在
	}

	// 发送 TERM 信号
	if err := process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("failed to send SIGTERM to process %d: %w", pid, err)
	}

	// 等待进程退出
	done := make(chan error, 1)
	go func() {
		_, err := process.Wait()
		done <- err
	}()

	select {
	case <-done:
		return nil
	case <-time.After(10 * time.Second):
		// 强制杀死
		if err := process.Signal(syscall.SIGKILL); err != nil {
			return fmt.Errorf("failed to send SIGKILL to process %d: %w", pid, err)
		}
		return nil
	}
}

// buildStartArgs 构建启动参数
func (m *Manager) buildStartArgs(params map[string]any) []string {
	args := []string{
		"KF-BioticsLab", // 默认地图
		"?Game=KFGameContent.KFGameInfo_Survival",
		"?Difficulty=1",
		"?Length=2",
		"-Port=7777",
		"-QueryPort=27015",
		"-WebAdminPort=8080",
		"-WebAdminUser=Admin",
		"-WebAdminPass=Admin123",
		"-MaxPlayers=6",
		"-MaxMonsters=32",
	}

	// 覆盖默认参数
	if mapName, ok := params["map"].(string); ok && mapName != "" {
		args[0] = mapName
	}
	if port, ok := params["port"].(int); ok && port > 0 {
		args[4] = fmt.Sprintf("-Port=%d", port)
	}
	if maxPlayers, ok := params["max_players"].(int); ok && maxPlayers > 0 {
		args[9] = fmt.Sprintf("-MaxPlayers=%d", maxPlayers)
	}
	if maxMonsters, ok := params["max_monsters"].(int); ok && maxMonsters > 0 {
		args[10] = fmt.Sprintf("-MaxMonsters=%d", maxMonsters)
	}

	return args
}

// findProcessAndPort 查找进程和端口
func (m *Manager) findProcessAndPort(pid int) (int, int, error) {
	// 这里简化实现，实际应该解析进程参数获取端口
	return pid, 7777, nil
}

// isProcessRunning 检查进程是否在运行
func (m *Manager) isProcessRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// 发送信号 0 来检查进程是否存在
	if err := process.Signal(syscall.Signal(0)); err != nil {
		return false
	}

	return true
}
